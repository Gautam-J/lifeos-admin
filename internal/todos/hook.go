package todos

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// ReminderAction runs one button of a sent reminder, in one transaction.
// It returns acted=false (no error) when the guard fails. It returns
// ErrNotFound when no to-do has that id, and ErrInvalid for an unknown action.
func (s *Service) ReminderAction(ctx context.Context, id int64, action string, notified time.Time) (acted bool, err error) {
	now := s.now()
	var actions []Action
	switch action {
	case "done":
		actions = []Action{{Type: "complete"}}
	case "hour":
		at := now.In(ist).Truncate(time.Minute).Add(time.Hour)
		day, hhmm := at.Format(time.DateOnly), at.Format("15:04")
		actions = []Action{{Type: "when", Kind: "date", Date: &day}, {Type: "remind", Time: &hhmm}}
	case "tomorrow":
		day, hhmm := now.In(ist).AddDate(0, 0, 1).Format(time.DateOnly), "09:00"
		actions = []Action{{Type: "when", Kind: "date", Date: &day}, {Type: "remind", Time: &hhmm}}
	default:
		return false, invalid("reminder action %q", action)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var sentAt *time.Time
	var open bool
	err = tx.QueryRow(ctx, `select notified_at, remind_at is null and status = 'open' and not trashed and repeat_rule is null
		from public.todos where id = $1 for update`, id).Scan(&sentAt, &open)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrNotFound
	} else if err != nil {
		return false, err
	}
	// The link has whole seconds; notified_at has microseconds. One tap per send.
	if !open || sentAt == nil || sentAt.Unix() != notified.Unix() {
		return false, nil
	}
	for _, a := range actions { // when before remind: remind puts the time on start_on
		if _, err := s.act(ctx, tx, id, a, now, false); err != nil {
			return false, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}
