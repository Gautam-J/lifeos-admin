// Package events fans out row changes to the open screens of the app.
package events

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Change says that one row of a table changed.
type Change struct {
	Table string `json:"table"`
	ID    int64  `json:"id"`
	Op    string `json:"op"`
}

// Hub hands each Change to every subscriber and streams them to browsers
// as server-sent events.
type Hub struct {
	heartbeat time.Duration

	mu   sync.Mutex
	subs map[chan Change]struct{}
}

// NewHub returns a hub whose streams send a ping each heartbeat.
func NewHub(heartbeat time.Duration) *Hub {
	return &Hub{heartbeat: heartbeat, subs: map[chan Change]struct{}{}}
}

// Publish sends c to every subscriber. A subscriber that does not read
// loses the change: Publish never waits for it.
func (h *Hub) Publish(c Change) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- c:
		default:
		}
	}
}

// Subscribe returns a channel of changes and the function that ends the
// subscription and closes the channel.
func (h *Hub) Subscribe() (<-chan Change, func()) {
	ch := make(chan Change, 16)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			h.mu.Lock()
			delete(h.subs, ch)
			h.mu.Unlock()
			close(ch)
		})
	}
}

// ServeHTTP streams the changes as server-sent events. The ping is an
// event, not a comment, so that the app can count it.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming is not supported", http.StatusInternalServerError)
		return
	}
	ch, cancel := h.Subscribe()
	defer cancel()

	header := w.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache")
	header.Set("X-Accel-Buffering", "no")
	flusher.Flush()

	ticker := time.NewTicker(h.heartbeat)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			fmt.Fprint(w, "event: ping\ndata: {}\n\n")
		case c := <-ch:
			data, _ := json.Marshal(c)
			fmt.Fprintf(w, "event: change\ndata: %s\n\n", data)
		}
		flusher.Flush()
	}
}
