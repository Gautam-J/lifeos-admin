package events

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Listen publishes each change that the database announces on the channel
// lifeos_changes. When the connection is lost it listens again after a
// pause that doubles from 1 s to 30 s, and it returns nil when ctx ends.
func Listen(ctx context.Context, pool *pgxpool.Pool, hub *Hub) error {
	const first, last = time.Second, 30 * time.Second
	backoff := first
	listened := false
	for ctx.Err() == nil {
		listening, err := listenOnce(ctx, pool, hub, listened)
		if listening {
			backoff, listened = first, true
		}
		if ctx.Err() != nil {
			break
		}
		slog.Error("events: listen failed, retrying", "err", err, "in", backoff)
		select {
		case <-ctx.Done():
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, last)
	}
	return nil
}

// listenOnce listens on one connection until it fails or ctx ends. It
// reports whether LISTEN succeeded, so the caller can reset its backoff.
// After a re-LISTEN (resync) it publishes one RESYNC change: changes made
// while nobody listened are lost, so open screens must refetch.
func listenOnce(ctx context.Context, pool *pgxpool.Pool, hub *Hub, resync bool) (listening bool, err error) {
	pc, err := pool.Acquire(ctx)
	if err != nil {
		return false, err
	}
	// The connection leaves the pool, so a LISTEN never reaches another caller.
	conn := pc.Hijack()
	defer conn.Close(context.Background())
	if _, err := conn.Exec(ctx, "listen lifeos_changes"); err != nil {
		return false, err
	}
	if resync {
		hub.Publish(Change{Table: "*", Op: "RESYNC"})
	}
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return true, err
		}
		var c Change
		if err := json.Unmarshal([]byte(n.Payload), &c); err != nil {
			slog.Warn("events: skip malformed payload", "payload", n.Payload, "err", err)
			continue
		}
		hub.Publish(c)
	}
}
