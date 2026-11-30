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
	// Notified is the time Tick writes to notified_at for this send.
	Notified time.Time
}

// Sender delivers one reminder. It returns nil only when the server took it.
type Sender interface {
	Send(ctx context.Context, r Reminder) error
}

const (
	// A reminder later than this (the Pi was down) is marked notified, not sent.
	maxLate   = 12 * time.Hour
	batchSize = 20
	// One send, and one database call after a send, may take this long.
	sendTimeout = 10 * time.Second
	// A tick starts no send after this long, so a hung ntfy cannot hold the
	// row locks (and the pool connection) for batchSize * sendTimeout.
	tickWindow = 20 * time.Second
	// Rollback and the fallback update after a failed tick.
	cleanupTimeout = 5 * time.Second
)

// sendWindow is tickWindow; tests shorten it.
var sendWindow = tickWindow

// Tick sends the reminders due at now, in one transaction. The rows stay
// locked (skip locked) from the select to the commit, so a second Tick at
// the same time sees none of them and nothing is sent twice. A failed send
// leaves its row for the next tick and does not stop the others.
//
// Once ctx ends (shutdown) or the tick's send window has passed, no new send
// starts; a send that is under way, and the updates after it, are not cut by
// ctx, so a reminder that ntfy took is always recorded.
func Tick(ctx context.Context, pool *pgxpool.Pool, s Sender, now time.Time) (sent, skipped int, err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	base := context.WithoutCancel(ctx)
	deadline := time.Now().Add(sendWindow)
	var sentIDs []int64
	defer func() {
		rollbackCtx, cancel := context.WithTimeout(base, cleanupTimeout)
		defer cancel()
		tx.Rollback(rollbackCtx) // after the commit this does nothing
		if err != nil && len(sentIDs) > 0 {
			recordSent(base, pool, sentIDs, now)
		}
	}()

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
		if ctx.Err() != nil || !time.Now().Before(deadline) {
			break
		}
		r.Notified = now
		late := now.Sub(r.RemindAt)
		if late > maxLate {
			slog.Warn("reminders: too late, marked without sending", "id", r.ID, "minutes_late", int(late.Minutes()))
			skipped++
		} else {
			sendCtx, cancel := context.WithDeadline(base, minTime(time.Now().Add(sendTimeout), deadline))
			err := s.Send(sendCtx, r)
			cancel()
			if err != nil {
				slog.Error("reminders: send failed, will retry", "id", r.ID, "minutes_late", int(late.Minutes()), "err", err)
				continue
			}
			slog.Info("reminders: sent", "id", r.ID, "minutes_late", int(late.Minutes()))
			sent++
			sentIDs = append(sentIDs, r.ID)
		}
		updateCtx, cancel := context.WithTimeout(base, sendTimeout)
		_, err := tx.Exec(updateCtx, `update todos set notified_at = $1, remind_at = null where id = $2`, now, r.ID)
		cancel()
		if err != nil {
			return sent, skipped, err
		}
	}

	commitCtx, cancel := context.WithTimeout(base, sendTimeout)
	defer cancel()
	return sent, skipped, tx.Commit(commitCtx)
}

// recordSent is the last try to keep reminders that ntfy took from being sent
// again, after their transaction failed. It runs outside that transaction.
// A remind_at the user set since (later than now) is left alone.
func recordSent(base context.Context, pool *pgxpool.Pool, ids []int64, now time.Time) {
	ctx, cancel := context.WithTimeout(base, cleanupTimeout)
	defer cancel()
	tag, err := pool.Exec(ctx, `update todos set notified_at = $1, remind_at = null where id = any($2) and notified_at is null and remind_at <= $1`, now, ids)
	if err != nil {
		slog.Error("reminders: could not record sent reminders; they may be sent again", "ids", ids, "err", err)
		return
	}
	slog.Warn("reminders: recorded sent reminders after a failed tick", "ids", ids, "rows", tag.RowsAffected())
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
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
