// Package hook signs the links of the buttons in a reminder notification, so
// that a tap works without a login and cannot be forged or replayed on a
// later notification.
package hook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
)

// Actions are the buttons of a notification.
var Actions = []string{"done", "hour", "tomorrow"}

// Sign returns the signature of one button of one notification. notified is
// the time the reminder was sent, so a link dies when the reminder is set again.
func Sign(key []byte, id int64, action string, notified int64) string {
	m := hmac.New(sha256.New, key)
	fmt.Fprintf(m, "%d|%s|%d", id, action, notified)
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// Valid reports whether sig is the signature of these values.
func Valid(key []byte, id int64, action string, notified int64, sig string) bool {
	return hmac.Equal([]byte(sig), []byte(Sign(key, id, action, notified)))
}

// URL returns the link of one button.
func URL(publicURL string, key []byte, id int64, action string, notified int64) string {
	return fmt.Sprintf("%s/hook/r/%d/%s?n=%d&s=%s", publicURL, id, action, notified, Sign(key, id, action, notified))
}

// ParseKey reads a key of 32 bytes from 64 hex characters.
func ParseKey(hexKey string) ([]byte, error) {
	k, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, errors.New("not hex")
	}
	if len(k) != 32 {
		return nil, fmt.Errorf("want 64 hex characters, got %d", len(hexKey))
	}
	return k, nil
}
