package reminders

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Gautam-J/lifeos-admin/internal/hook"
)

// ntfy refuses a message of more than 4096 bytes, and then the reminder would
// be retried for ever. Stay far below.
const maxBody = 1000

// truncate cuts s to at most max bytes on a rune boundary, with "…" at the
// end when it cut.
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := max - len("…")
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

type ntfy struct {
	url, token, publicURL string
	hookKey               []byte
	client                *http.Client
}

// NewNtfy returns a Sender that posts to the topic of an ntfy server. Its
// request, and so a hung server, ends after 10 s.
func NewNtfy(baseURL, topic, token, publicURL string, hookKey []byte) Sender {
	return &ntfy{
		url:       strings.TrimRight(baseURL, "/") + "/" + url.PathEscape(topic),
		token:     token,
		publicURL: strings.TrimRight(publicURL, "/"),
		hookKey:   hookKey,
		client:    &http.Client{Timeout: 10 * time.Second},
	}
}

// actions is the Actions header: a POST button for each action of hook. The
// short format splits fields on "," and actions on ";", and the URLs hold neither.
func (n *ntfy) actions(r Reminder) string {
	labels := map[string]string{"done": "Done", "hour": "In 1 hour", "tomorrow": "Tomorrow 9:00"}
	parts := make([]string, 0, len(hook.Actions))
	for _, a := range hook.Actions {
		u := hook.URL(n.publicURL, n.hookKey, r.ID, a, r.Notified.Unix())
		parts = append(parts, "http, "+labels[a]+", "+u+", method=POST, clear=true")
	}
	return strings.Join(parts, "; ")
}

func (n *ntfy) Send(ctx context.Context, r Reminder) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.url, strings.NewReader(truncate(r.Title, maxBody)))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+n.token)
	req.Header.Set("Title", "Reminder")
	req.Header.Set("Tags", "bell")
	req.Header.Set("Actions", n.actions(r))
	resp, err := n.client.Do(req)
	if err != nil {
		// The error of net/http holds the URL, which has no secret.
		return err
	}
	defer resp.Body.Close()
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("ntfy answered %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return nil
}
