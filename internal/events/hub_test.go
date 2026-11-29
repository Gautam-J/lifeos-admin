package events_test

import (
	"bufio"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Gautam-J/lifeos-admin/internal/events"
)

func receive(t *testing.T, ch <-chan events.Change) events.Change {
	t.Helper()
	select {
	case c := <-ch:
		return c
	case <-time.After(time.Second):
		t.Fatal("no change within 1s")
		return events.Change{}
	}
}

func TestHubDeliversToEverySubscriber(t *testing.T) {
	hub := events.NewHub(time.Hour)
	a, cancelA := hub.Subscribe()
	defer cancelA()
	b, cancelB := hub.Subscribe()
	defer cancelB()

	want := events.Change{Table: "todos", ID: 7, Op: "UPDATE"}
	hub.Publish(want)

	if got := receive(t, a); got != want {
		t.Errorf("first subscriber got %+v, want %+v", got, want)
	}
	if got := receive(t, b); got != want {
		t.Errorf("second subscriber got %+v, want %+v", got, want)
	}
}

func TestUnsubscribeStopsDelivery(t *testing.T) {
	hub := events.NewHub(time.Hour)
	ch, cancel := hub.Subscribe()
	cancel()

	hub.Publish(events.Change{Table: "todos", ID: 1, Op: "INSERT"})

	select {
	case c, ok := <-ch:
		if ok {
			t.Fatalf("received %+v after cancel", c)
		}
	case <-time.After(50 * time.Millisecond):
		t.Fatal("channel is not closed after cancel")
	}
}

func TestServeHTTPStreamsChangesAndPings(t *testing.T) {
	hub := events.NewHub(20 * time.Millisecond)
	server := httptest.NewServer(hub)
	defer server.Close()

	response, err := server.Client().Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	for name, want := range map[string]string{
		"Content-Type":      "text/event-stream",
		"Cache-Control":     "no-cache",
		"X-Accel-Buffering": "no",
	} {
		if got := response.Header.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}

	lines := make(chan string)
	go func() {
		scanner := bufio.NewScanner(response.Body)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()
	// expect reads lines until it has seen all of want, in order.
	expect := func(within time.Duration, want ...string) {
		t.Helper()
		timeout := time.After(within)
		for len(want) > 0 {
			select {
			case line, ok := <-lines:
				if !ok {
					t.Fatalf("stream ended, still waiting for %q", want)
				}
				if line == want[0] {
					want = want[1:]
				}
			case <-timeout:
				t.Fatalf("did not see %q within %s", want, within)
			}
		}
	}

	expect(100*time.Millisecond, "event: ping", "data: {}")
	hub.Publish(events.Change{Table: "todos", ID: 7, Op: "UPDATE"})
	expect(time.Second, "event: change", `data: {"table":"todos","id":7,"op":"UPDATE"}`)
}
