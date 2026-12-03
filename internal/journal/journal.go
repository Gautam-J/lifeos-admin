// Package journal writes Log lines to the day pages of the Journal in Outline.
package journal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

var ist = time.FixedZone("IST", 5*3600+1800)

// Client calls the Outline API.
type Client struct {
	URL   string // e.g. http://127.0.0.1:8500
	Token string
	HTTP  *http.Client
}

// node is a page of the collection tree.
type node struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Children []node `json:"children"`
}

// Line is the Log line of text at now: "* HH:mm text" in IST. The text stays
// as it is but for trailing white space; its later lines are indented so the
// entry stays one bullet.
func Line(now time.Time, text string) string {
	text = strings.TrimRight(strings.ReplaceAll(text, "\r\n", "\n"), " \t\r\n")
	return "* " + now.In(ist).Format("15:04") + " " + strings.ReplaceAll(text, "\n", "\n  ")
}

// AddLine puts line after the last line of the "## Log" section of page, or
// adds the section at the end when the page has none.
func AddLine(page, line string) string {
	lines := strings.Split(strings.TrimRight(page, "\n"), "\n")
	start := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "## Log" {
			start = i
			break
		}
	}
	if start < 0 {
		if strings.TrimSpace(page) == "" {
			return "## Log\n\n" + line + "\n"
		}
		return strings.TrimRight(page, "\n") + "\n\n## Log\n\n" + line + "\n"
	}
	end := len(lines) // the next heading, or the end of the page
	for i := start + 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "#") {
			end = i
			break
		}
	}
	last := start // the last line with text in the section
	for i := start + 1; i < end; i++ {
		if strings.TrimSpace(lines[i]) != "" {
			last = i
		}
	}
	add := []string{line}
	if last == start {
		add = []string{"", line}
	}
	if end < len(lines) && last+1 == end {
		add = append(add, "")
	}
	out := append(append(append([]string{}, lines[:last+1]...), add...), lines[last+1:]...)
	return strings.Join(out, "\n") + "\n"
}

// Log adds text to the Log of the day page of now, and makes the year, month
// and day pages that are missing. It returns the URL of the day and the line.
// shortcut: two calls within about a second can lose one (read, then write); add a lock if that happens.
func (c *Client) Log(ctx context.Context, now time.Time, text string) (string, string, error) {
	now = now.In(ist)
	line := Line(now, text)
	var cols []struct{ ID, Name string }
	if err := c.call(ctx, "collections.list", map[string]any{"limit": 100}, &cols); err != nil {
		return "", "", err
	}
	coll := ""
	for _, col := range cols {
		if col.Name == "Journal" {
			coll = col.ID
		}
	}
	if coll == "" {
		return "", "", errors.New("outline: no Journal collection")
	}
	var tree []node
	if err := c.call(ctx, "collections.documents", map[string]any{"id": coll}, &tree); err != nil {
		return "", "", err
	}
	parent := ""
	titles := []string{now.Format("2006"), now.Format("2006-01 January"), now.Format("2006-01-02 Mon")}
	for i, title := range titles {
		var found *node
		for j := range tree {
			if tree[j].Title == title {
				found = &tree[j]
			}
		}
		if found == nil {
			body := ""
			if i == len(titles)-1 {
				body = AddLine("", line)
			}
			var doc node
			in := map[string]any{"title": title, "text": body, "collectionId": coll, "publish": true}
			if parent != "" {
				in["parentDocumentId"] = parent
			}
			if err := c.call(ctx, "documents.create", in, &doc); err != nil {
				return "", "", err
			}
			if i == len(titles)-1 {
				return doc.URL, line, nil
			}
			parent, tree = doc.ID, nil
			continue
		}
		parent, tree = found.ID, found.Children
	}
	var day struct{ ID, Text, URL string }
	if err := c.call(ctx, "documents.info", map[string]any{"id": parent}, &day); err != nil {
		return "", "", err
	}
	if err := c.call(ctx, "documents.update", map[string]any{"id": parent, "text": AddLine(day.Text, line)}, nil); err != nil {
		return "", "", err
	}
	return day.URL, line, nil
}

// call posts in to an Outline API method and reads its data into out.
func (c *Client) call(ctx context.Context, method string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/api/"+method, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("outline %s: %w", method, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("outline %s: HTTP %d", method, resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(&struct{ Data any }{out})
}
