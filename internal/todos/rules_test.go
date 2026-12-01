package todos

import (
	"reflect"
	"time"
)

func sameInstant(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}

// sameTodo compares instants with Equal and everything else with DeepEqual.
func sameTodo(a, b Todo) bool {
	ok := sameInstant(a.RemindAt, b.RemindAt) && sameInstant(a.DoneAt, b.DoneAt) && a.CreatedAt.Equal(b.CreatedAt)
	a.RemindAt, b.RemindAt, a.DoneAt, b.DoneAt, a.CreatedAt, b.CreatedAt = nil, nil, nil, nil, time.Time{}, time.Time{}
	return ok && reflect.DeepEqual(a, b)
}
