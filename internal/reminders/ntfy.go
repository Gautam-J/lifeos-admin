package reminders

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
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
	client                *http.Client
}

// NewNtfy returns a Sender that posts to the topic of an ntfy server. Its
// request, and so a hung server, ends after 10 s.
func NewNtfy(baseURL, topic, token, publicURL string) Sender {
	return &ntfy{
		url:       strings.TrimRight(baseURL, "/") + "/" + url.PathEscape(topic),
		token:     token,
		publicURL: strings.TrimRight(publicURL, "/"),
		client:    &http.Client{Timeout: 10 * time.Second},
	}
}

func (n *ntfy) Send(ctx context.Context, r Reminder) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.url, strings.NewReader(truncate(r.Title, maxBody)))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+n.token)
	req.Header.Set("Title", "Reminder")
	req.Header.Set("Tags", "bell")
	req.Header.Set("Click", n.publicURL+"/t/"+strconv.FormatInt(r.ID, 10))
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
