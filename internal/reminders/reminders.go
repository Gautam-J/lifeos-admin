// Package reminders sends the reminders that are due to ntfy, once each.
package reminders

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Reminder is a to-do whose reminder is due.
type Reminder struct {
	ID       int64
	Title    string
	RemindAt time.Time
}

// Sender delivers one reminder. It returns nil only when the server took it.
type Sender interface {
	Send(ctx context.Context, r Reminder) error
}

const (
	// A reminder later than this (the Pi was down) is marked notified, not sent.
	maxLate     = 12 * time.Hour
	batchSize   = 20
	sendTimeout = 10 * time.Second
)

// Tick sends the reminders due at now, in one transaction. The rows stay
// locked (skip locked) from the select to the commit, so a second Tick at
// the same time sees none of them and nothing is sent twice. A failed send
// leaves its row for the next tick and does not stop the others.
func Tick(ctx context.Context, pool *pgxpool.Pool, s Sender, now time.Time) (sent, skipped int, err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	// After the commit this does nothing.
	defer tx.Rollback(context.WithoutCancel(ctx))

	rows, err := tx.Query(ctx, `
		select id, title, remind_at from todos
		where remind_at <= $1 and notified_at is null and status = 'open'
		  and not trashed and repeat_rule is null
		order by remind_at limit $2
		for update skip locked`, now, batchSize)
	if err != nil {
		return 0, 0, err
	}
	due, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Reminder, error) {
		var x Reminder
		return x, r.Scan(&x.ID, &x.Title, &x.RemindAt)
	})
	if err != nil {
		return 0, 0, err
	}

	for _, r := range due {
		// On shutdown, stop sending but still commit what was sent.
		if ctx.Err() != nil {
			break
		}
		late := now.Sub(r.RemindAt)
		if late > maxLate {
			slog.Warn("reminders: too late, marked without sending", "id", r.ID, "minutes_late", int(late.Minutes()))
			skipped++
		} else {
			sendCtx, cancel := context.WithTimeout(ctx, sendTimeout)
			err := s.Send(sendCtx, r)
			cancel()
			if err != nil {
				slog.Error("reminders: send failed, will retry", "id", r.ID, "minutes_late", int(late.Minutes()), "err", err)
				continue
			}
			slog.Info("reminders: sent", "id", r.ID, "minutes_late", int(late.Minutes()))
			sent++
		}
		if _, err := tx.Exec(ctx, `update todos set notified_at = $1 where id = $2`, now, r.ID); err != nil {
			return sent, skipped, err
		}
	}

	// Not ctx: a send that happened must be recorded even on shutdown.
	commitCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sendTimeout)
	defer cancel()
	return sent, skipped, tx.Commit(commitCtx)
}

// Run calls Tick at once and then every interval, until ctx ends.
func Run(ctx context.Context, pool *pgxpool.Pool, s Sender, every time.Duration, now func() time.Time) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		if _, _, err := Tick(ctx, pool, s, now()); err != nil && ctx.Err() == nil {
			slog.Error("reminders: tick failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
