# Today: new to-dos marker — design (short)

Approved by Gautam, 1 Dec 2026. Reference screenshot (Things 3): `.reference/today-new/things-new-todos.png` (git-ignored).

## Intent

Today mixes two kinds of to-dos: those whose day came today (from Upcoming, repeat copies, a deadline due today) and
leftovers from earlier days that are not done. Gautam wants to see which is which at a glance.

## What Gautam decided

- A yellow dot before the title marks a **new** to-do. It shows in Today only.
- A bar under the Today title: "You have **N** new to-dos" with an **OK** button. It hides when N = 0.
- OK clears every dot and the bar.
- Opening one to-do (its card) clears only its dot.
- A to-do that Gautam sets to Today himself gets no dot.
- An uncleared dot is gone the next day: by then the to-do is a leftover.

## Rule

A to-do is **new** on day `d` (IST) when it is in Today on `d`, and all of these are true:

1. `start_on = d`, or a deadline pulls it into Today with `due_on = d` (`due_handled` distinct from `due_on`);
2. `seen_on` is null or before `d`.

`seen_on date` is a new nullable column on `todos` (migration 00014).

What sets `seen_on` to today:

- the new `seen` action (one to-do, or many through bulk; OK sends one bulk call for the new to-dos shown);
- any action that changes `start_on` or `due_on` (the person picked the day, so the person saw it);
- a new to-do created in Today.

Repeat copies, and rows that the lifeos skill inserts by SQL, start with `seen_on` null, so they get the dot on their day.

## Approaches

- **Chosen: a `seen_on` date per to-do.** Works on every device; "new" is computed from dates, so no midnight job.
- Browser-only storage: phone and desktop would disagree. Rejected.
- One "OK tapped at" time for the list: cannot clear one to-do on open. Rejected.

## Look

- Dot: 8 px circle, `--color-yellow`, before the title (before the quadrant icon); screen-reader text "New: ".
- Bar: rounded, `--color-bg-visual-yellow` (new token, Gruvbox Material hard `#473c29`), yellow text, the count in bold;
  OK button `bg-yellow`, dark text, at least 44 px tall.

## Builder's calls

- The `seen` action is a twin action (Go `Apply`, TS `applyAction`, shared fixture). It is allowed on a trashed or done
  to-do (harmless) and is not allowed on a repeat template (as other bulk actions).
- Opening a card from any screen sends `seen` when the to-do is new; the dot shows only in Today.
- OK sends ids of the new rows in the Today data, at most 500 (the bulk limit).

## Non-goals

No dot in other lists, no count on Home, no push notification.
