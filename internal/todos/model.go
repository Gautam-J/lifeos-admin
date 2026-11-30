// Package todos holds the to-do model and the rules that decide what each
// action does to a to-do's fields. It does not touch the database.
package todos

import "time"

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
}

// Target is where a new to-do is created: inbox, today, anytime, someday, area or project.
type Target struct {
	Kind string `json:"kind"`
	ID   int64  `json:"id,omitempty"`
}
