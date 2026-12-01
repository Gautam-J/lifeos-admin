# Reads the password of the test server from deploy/.env, which is not in git.
-include deploy/.env
# A recipe sees only exported variables: migrate and run need these.
export LIFEOS_DATABASE_URL LIFEOS_MIGRATE_DATABASE_URL CF_ACCESS_TEAM LIFEOS_AUD LIFEOS_NTFY_TOKEN
# Tests create and drop their own databases on the server postgres-test of
# pi-infra (port 5433). Its data is in memory, not on the SD card, and it
# is not the server that holds the real data.
export LIFEOS_TEST_DATABASE_URL = postgres://test:$(TEST_PG_PASSWORD)@127.0.0.1:5433/postgres?sslmode=disable

# Narrow a test run with: make test PKG=./internal/events ARGS="-run TestName -v"
PKG ?= ./...
ARGS ?=

SQLC_VERSION = 1.31.1
SQLC = $(shell go env GOPATH)/bin/sqlc

.PHONY: tools generate web web-dist build test migrate run install e2e-server e2e skill-zip

# Installs the code generator that is not a Go module of this repo.
tools:
	curl -fsSL https://github.com/sqlc-dev/sqlc/releases/download/v$(SQLC_VERSION)/sqlc_$(SQLC_VERSION)_linux_arm64.tar.gz | tar -xz -C $(dir $(SQLC)) sqlc

# Generated code is not in git. Each target that compiles runs this first.
# It does nothing until sqlc.yaml exists.
generate:
	@if [ -f sqlc.yaml ]; then $(SQLC) generate; fi

# The Go binary embeds web/dist.
web:
	npm --prefix web ci
	npm --prefix web run build

web-dist:
	test -f web/dist/index.html || $(MAKE) web

build: web generate
	go build -o bin/lifeos-admin ./cmd/lifeos-admin

# Reads LIFEOS_MIGRATE_DATABASE_URL from the environment.
migrate: build
	bin/lifeos-admin migrate

# Reads LIFEOS_DATABASE_URL, CF_ACCESS_TEAM, LIFEOS_AUD and LIFEOS_NTFY_TOKEN from the environment.
run: build
	bin/lifeos-admin serve

# Puts the binary where the service runs it from. Run it after each build
# that you deploy.
install: build
	sudo install -m 0755 bin/lifeos-admin /usr/local/bin/lifeos-admin

test: generate web-dist
	go vet ./...
	go test $(PKG) $(ARGS)
	npm --prefix web run test -- --run

# Serves the app over a fresh, seeded test database on 127.0.0.1:8601 until
# Ctrl-C, and writes a token for it to e2e/.token (e2e/server is a test, so
# the token signer stays out of the binary). Uses the web/dist that exists.
e2e-server: generate web-dist
	go test -c -tags e2e -o bin/e2e-server ./e2e/server
	cd e2e/server && ../../bin/e2e-server -test.run TestServe -test.timeout 0 -test.v

# Runs the browser tests against e2e-server, which it starts and stops with
# SIGTERM (that removes e2e/.token and drops the test database). Run `npm ci`
# in e2e/ one time; Chromium (headless shell) comes from ~/.cache/ms-playwright.
e2e: generate web-dist
	go test -c -tags e2e -o bin/e2e-server ./e2e/server
	rm -f e2e/.token
	(cd e2e/server && exec ../../bin/e2e-server -test.run TestServe -test.timeout 30m) & \
	server=$$!; \
	trap 'kill -TERM $$server 2>/dev/null; wait $$server 2>/dev/null; rm -f $(CURDIR)/e2e/.token' EXIT; \
	for i in $$(seq 1 120); do [ -s e2e/.token ] && break; kill -0 $$server 2>/dev/null || exit 1; sleep 0.5; done; \
	[ -s e2e/.token ] || exit 1; \
	cd e2e && npx playwright test

# The lifeos skill for claude.ai (Settings → Capabilities → upload). ~/.claude/skills/lifeos links to skill/lifeos.
skill-zip:
	mkdir -p bin && rm -f bin/lifeos-skill.zip
	cd skill && zip -qr -X ../bin/lifeos-skill.zip lifeos
	unzip -l bin/lifeos-skill.zip
