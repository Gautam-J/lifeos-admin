// Package todos holds the to-do model and the service. The rules that decide
// what each action does live in SQL: lifeos_admin.apply (migration 00015).
package todos

import (
	"bytes"
	"encoding/json"
	"time"
)

// Todo mirrors the todos table. Dates are "YYYY-MM-DD"; instants marshal as RFC 3339.
type Todo struct {
	ID             int64      `json:"id"`
	Title          string     `json:"title"`
	Notes          string     `json:"notes"`
	List           string     `json:"list"`
	Status         string     `json:"status"`
	AreaID         *int64     `json:"area_id"`
	ProjectID      *int64     `json:"project_id"`
	StartOn        *string    `json:"start_on"`
	DueOn          *string    `json:"due_on"`
	DueHandled     *string    `json:"due_handled"` // the due_on a When was picked under (migration 00008)
	RemindAt       *time.Time `json:"remind_at"`
	DoneAt         *time.Time `json:"done_at"`
	Trashed        bool       `json:"trashed"`
	SortOrder      *float64   `json:"sort_order"`
	TodayOrder     *float64   `json:"today_order"`
	RepeatOf       *int64     `json:"repeat_of"`
	Repeat         *Repeat    `json:"repeat"` // templates only
	ChecklistTotal int        `json:"checklist_total"`
	CreatedAt      time.Time  `json:"created_at"`
	Urgent         *bool      `json:"urgent"`    // null: not set, never "not urgent" (migration 00011)
	Important      *bool      `json:"important"` // null: not set
	Quadrant       *string    `json:"quadrant"`  // generated from both flags; null: unsorted
	SeenOn         *string    `json:"seen_on"`   // the day the person last saw it; new in Today while before its day (migration 00014)
}

// Action is one tap. Which fields are used depends on Type.
type Action struct {
	Type  string  `json:"type"`
	Kind  string  `json:"kind,omitempty"`
	Date  *string `json:"date,omitempty"`
	Time  *string `json:"time,omitempty"`
	To    string  `json:"to,omitempty"`
	ID    int64   `json:"id,omitempty"`
	Value *string `json:"value,omitempty"`
	// flags: an absent key keeps that flag, null clears it.
	Urgent       *bool `json:"urgent,omitempty"`
	Important    *bool `json:"important,omitempty"`
	HasUrgent    bool  `json:"-"`
	HasImportant bool  `json:"-"`
}

func (a *Action) UnmarshalJSON(b []byte) error {
	type plain Action // without this method
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields() // as the API's decode does
	if err := d.Decode((*plain)(a)); err != nil {
		return err
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(b, &keys); err != nil {
		return err
	}
	_, a.HasUrgent = keys["urgent"]
	_, a.HasImportant = keys["important"]
	return nil
}

// MarshalJSON keeps a flag key that was sent as null: for flags, null clears
// and an absent key keeps (todo_act reads the JSON, migration 00015).
func (a Action) MarshalJSON() ([]byte, error) {
	type plain Action // without this method
	b, err := json.Marshal(plain(a))
	if err != nil || (!a.HasUrgent && !a.HasImportant) {
		return b, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	for key, v := range map[string]struct {
		has bool
		val *bool
	}{"urgent": {a.HasUrgent, a.Urgent}, "important": {a.HasImportant, a.Important}} {
		if v.has {
			m[key], _ = json.Marshal(v.val)
		}
	}
	return json.Marshal(m)
}

// Target is where a new to-do is created: inbox, today, anytime, someday, area or project.
type Target struct {
	Kind string `json:"kind"`
	ID   int64  `json:"id,omitempty"`
}
