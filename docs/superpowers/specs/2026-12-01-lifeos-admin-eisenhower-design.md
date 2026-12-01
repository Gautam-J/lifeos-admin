# LifeOS admin: Eisenhower matrix (release 4) — design

Status: approved and live, 1 Dec 2026. Rev 3 (Gautam, after first use): Sort has a Next button and no auto-advance; its buttons sit at the bottom; a to-do with a When date is out of Sort and out of Schedule.
Branch `feat/eisenhower`.

## Intent

To-dos pile up and never get done. On 1 Dec 2026 there are 815 open to-dos: 717 in
Anytime, 48 in Inbox, 50 in Someday. About 96% of them are older than 30 days, and only 2
have a deadline. Gautam already picks his daily work from Today, and that habit works.

The matrix is a **review and insight tool**, not a second Today. It makes Gautam decide
about each old to-do, shows where to-dos pile up, and shows the trend in Grafana.

Gautam's key point: it is easy to say whether a to-do is urgent and whether it is
important. It is hard to pick "Do First / Schedule / Delegate / Delete" directly. So every
input flow asks for the **two flags**, and the quadrant follows from them.

## Terms

- **Urgent flag:** Urgent, Not urgent, or not set.
- **Important flag:** Important, Not important, or not set.
- "Not set" never means "Not". Not urgent and Not important are explicit choices.
- **Sorted:** both flags are set. The quadrant then follows:

  | Urgent | Important | Quadrant |
  |---|---|---|
  | Urgent | Important | Do First |
  | Not urgent | Important | Schedule |
  | Urgent | Not important | Delegate |
  | Not urgent | Not important | Delete |

- **Half-sorted:** exactly one flag is set. It counts as Unsorted.
- **Unsorted:** at least one flag is not set.

## Goals

1. Each to-do has two flags. A sorted to-do is in one quadrant.
2. A Sort screen walks through Unsorted to-dos one at a time and asks for the two flags.
3. A Matrix screen shows a 2×2 grid of count tiles. A tap on a tile opens that quadrant's
   list. Gautam takes action from these four lists.
4. Each to-do row shows a quadrant marker before the title.
5. Three Grafana panels show the quadrant split, the done trend and the age per quadrant.

## Non-goals

- Automation of any kind. Delegate is a label only.
- Urgency from dates. Deadline, Today and When never change a flag (Gautam's pick:
  both flags manual).
- Flags on areas or projects.
- A change to Today, its order or its badge count.
- Sorting Someday to-dos: they are deferred on purpose (Gautam).

## Anti-goals (a failure even if it works)

- The app trashes, cancels or moves a to-do because it is in Delete. A Delete to-do stays
  as it is until Gautam trashes or cancels it himself.
- "Not set" is read as "Not urgent" or "Not important". A to-do lands in Delete only by
  two explicit "Not" choices.
- A UI flow asks Gautam to pick a quadrant by name.
- A flag changes with no action from Gautam.
- A flag change moves a to-do to Today or asks for a date.

## Approaches (decided)

- **Two nullable flags plus a generated quadrant (picked, rev 2).** Columns `urgent` and
  `important` (boolean, null = not set). A stored generated column `quadrant` gives
  `do_first` / `schedule` / `delegate` / `delete` when both are set, else null. The input
  is the two flags, as Gautam asked; every read (lists, counts, Grafana) uses one field.
- One `quadrant` column only (rev 1 pick). Rejected in rev 2: it cannot hold a
  half-sorted to-do, and the UI would ask for a quadrant by name.
- Two flags with the quadrant worked out in each query. Rejected: the same CASE in Go,
  TypeScript and three Grafana panels.
- A tags table: rejected, tags were dropped for good in release 1.

## Data

- Migration `00011_eisenhower.sql`:
  - `alter table public.todos add column urgent boolean, add column important boolean;`
  - `add column quadrant text generated always as (case
    when urgent is true and important is true then 'do_first'
    when urgent is false and important is true then 'schedule'
    when urgent is true and important is false then 'delegate'
    when urgent is false and important is false then 'delete' end) stored`.
    Every branch tests both flags, so a null flag always gives a null quadrant. A test
    covers all 9 combinations.
  - No default, no backfill: all existing to-dos start Unsorted. Down drops the 3 columns.
- The `touch` trigger runs as usual; a flag change updates `updated_at`.
- A repeat copy takes its template's two flags when the copy is made (`MakeCopies`). A
  later change on the template does not change copies that exist.
- A done or canceled to-do keeps its flags (Grafana counts done per quadrant).
- Trash and restore keep the flags.
- New to-dos from every source (app, iOS Shortcut, lifeos skill) have no flags unless the
  source sets them.

## Actions

- New action in both twins (`web/src/actions.ts` and `internal/todos/rules.go`):
  `{ type: 'flags', urgent?: boolean | null, important?: boolean | null }`.
  - A key that is absent leaves that flag as it is. `null` clears that flag. At least one
    key must be present, else invalid (400).
  - The client never sends `quadrant`; it is read-only.
- **Inbox rule (Gautam, 1 Dec):** when the result is sorted (both flags set) and the to-do
  is in Inbox, it moves to Anytime (`list = 'anytime'`). A half-sorted Inbox to-do stays in
  Inbox. Clearing a flag never moves a to-do back to Inbox. This rule is in the action,
  so it applies on the Sort screen, the to-do card and the bulk bar alike (Claude's call).
- It never changes When, deadline, reminder, area or project.
- It works on open, done and canceled to-dos and on repeat templates. It does not work on
  a trashed to-do (same rule as the other edit actions).
- Bulk: the bulk bar gets "Urgent / Important…", which opens the flags sheet. The flags
  Gautam touches in the sheet apply to all selected to-dos; flags he does not touch stay as
  they are on each to-do (the existing bulk path, one undo).

## The flag control

One control, used by the to-do card sheet, the bulk sheet and the Sort screen:

```
Urgent      [ Urgent ] [ Not urgent ]
Important   [ Important ] [ Not important ]
```

- Two rows of two buttons, each at least 44 px high. The chosen button is filled; a row
  with nothing chosen shows both buttons outlined.
- A tap on the chosen button again clears that flag (not set). Card and bulk sheets only;
  on Sort, see below.
- Below the control, a live line shows the result: the quadrant icon and name
  ("→ Schedule"), or "Unsorted" while a flag is not set. This line is output only; Gautam
  never taps a quadrant.

## Quadrant identity

One table, used by the marker, the result line and the tiles. Text never uses the colour;
the colour is on the icon only.

| Value | Name | Lucide icon | Colour token |
|---|---|---|---|
| `do_first` | Do First | `CircleAlert` | `--color-red` |
| `schedule` | Schedule | `CalendarClock` | `--color-yellow` |
| `delegate` | Delegate | `Forward` | `--color-aqua` |
| `delete` | Delete | `Ban` | `--color-grey1` |

A small `quadrants.ts` holds this table as a literal map (the Tailwind purge lesson from
release 3b). No hex literals outside `styles.css` (the palette test).

## Row marker (Gautam's pick: A)

- The quadrant icon shows before the title, at 13 px. Order: repeat icon, Today star,
  quadrant icon, title.
- Unsorted and half-sorted: no marker.
- Screen readers get the name as text: "Do First: ", like "Today: " now.
- A closed (done or canceled) row shows the marker in `grey0`, like its other text.

## To-do card

Gautam's reference: Things-style pills, screenshots in `.reference/eisenhower/` (git-ignored).

- A pill row on the card, below the notes and above the When row:
  - "Urgent" pill when `urgent` is true.
  - "Important" pill when `important` is true.
  - Order: Urgent, then Important.
- A false flag or a flag that is not set shows **nothing**. There is no "Not urgent",
  "not set" or "Not sorted" text on the card. A Delete to-do (both false) shows no pills;
  its row marker still shows Delete.
- Pill look: rounded pill, green tint background with light text, like the screenshots,
  from Gruvbox tokens (no hex outside `styles.css`). A new `--color-bg-visual-green`
  token is fine.
- A tap on a pill opens the flags sheet (the flag control and a Done button).
- When no pill shows, the card's bottom icon row (beside checklist and deadline) has a
  flags button (`Grid2x2` icon, label "Urgent / Important" for screen readers) that opens
  the same sheet. When a pill shows, this button is hidden; the pills open the sheet.

## Matrix screen (Gautam's pick: option 1, count tiles)

- Route `/matrix`. Home gets a "Matrix" row below Someday, with `Grid2x2` as its icon. The
  Home count is the Sort count (below).
- A 2×2 grid: Do First top left, Schedule top right, Delegate bottom left, Delete bottom
  right. Each tile shows icon, name, the count of open to-dos and "oldest N d" (days since
  `created_at` of the oldest one; hidden when the count is 0).
- Tile counts: open, untrashed, not a repeat template, from any list (Someday to-dos that
  Gautam has sorted do count). Repeat copies count.
- Below the grid: "Unsorted N" and a Sort button (hidden when N is 0). N is the Sort count.
- The screen updates live (the existing SSE refresh).

## Quadrant lists

- Route `/matrix/{quadrant}` for each of the four values. Title and icon from the identity
  table.
- Open, untrashed to-dos in that quadrant from Inbox, Anytime and Someday, grouped by area
  and project the same way as Anytime (`groupByPlace`), in Anytime order. Repeat
  templates are not shown.
- All the usual row actions work: open the card, complete, select, bulk bar. Drag reorder
  is off on these lists.
- The row marker is hidden on these lists, because the header names the quadrant (same
  idea as `hidePlace`).

## Sort screen

- Route `/matrix/sort`.
- **Who is in Sort (the Sort count):** open, untrashed, not a repeat template, list Inbox
  or Anytime (not Someday), and Unsorted (at least one flag not set). Repeat copies are in.
- **Order:**
  1. half-sorted to-dos first,
  2. then Inbox,
  3. then the rest.

  Within each group: oldest first (`created_at`, then `id`).
- It shows one to-do at a time: title, area or project with its icon, list, age ("added
  214 d ago"), and the flag control. A flag that is already set shows as chosen.
- As soon as both flags are set, the app saves them, shows an undo toast ("Schedule ·
  Undo"), and shows the next to-do. Gautam never presses a Save button.
- **Skip** moves on and saves nothing. A skipped to-do comes back on the next visit (Skip
  lasts for this visit only).
- On Sort, a tap on a flag button that is chosen does nothing: a set flag is not cleared
  here. To clear it, Gautam uses the to-do card.
- A tap on the title opens the to-do card, where Gautam can trash, cancel, complete, move
  or edit it. When he closes the card, a to-do that is no longer in Sort drops out.
- A counter at the top: "12 sorted · 803 left".
- When nothing is left: "All sorted" and a link back to the Matrix screen.

## Grafana

Three panels on the "Supabase data" dashboard (`~/pi-infra/dashboards/supabase-data.json`),
in a new row "Eisenhower", same Postgres data source:

1. **Open to-dos by quadrant**: pie chart, five slices: the four quadrants and Unsorted.
   Open, untrashed, not a repeat template. Unsorted here uses the Sort count rule (Someday
   left out), so the slice matches the app (Claude's call).
2. **Done per week by quadrant**: stacked bars per IST week of `done_at`, status `done`
   only, last 12 weeks, Unsorted as its own series.
3. **Median age by quadrant**: bar chart, median days since `created_at` of open to-dos,
   four quadrants plus Unsorted.

Colours follow the identity table (Unsorted = `fg0`). Legends and labels use names, not
values. The dashboard JSON change is committed in the `pi-infra` repo, not here.

## lifeos skill

`~/digital-data-for-lifeos/migration/skills/lifeos/SKILL.md` learns the two flags:

- "X is urgent", "X is not important", "X is urgent and important" set the named flags on
  the matching open to-do. The skill never sets a flag Gautam did not say.
- A new to-do has no flags unless Gautam says urgent, important or "not".
- The `quadrant` column is read-only; the skill reads it to answer "what's in Do First?".
- TAXONOMY.md lists the 3 columns. The skill zip is rebuilt for upload.

## Constraints

- Same stack and patterns as releases 1 to 3b: Go + sqlc + goose, React 19 + TanStack
  Query, vitest, Gruvbox tokens, Lucide icons.
- The `flags` action is in both twins, with the same tests on each side.
- Live DB writes happen only at deploy (backup first, the usual deploy steps).
- Phone first: tiles, flag buttons and Sort buttons are at least 44 px high.

## Left to the builder

- Exact SQL for the Grafana panels and the Sort count.
- Tile layout details within the Gruvbox theme.
- Whether the Sort screen fetches one page of Unsorted to-dos or all of them (about 770
  rows is fine either way).

## Rev 3 (Gautam, 1 Dec, after first use)

- **No auto-advance.** Each flag tap on the Sort screen saves at once (a half-sorted to-do is saved
  too). The to-do stays on screen until Gautam taps **Next**. Next on an unsorted to-do passes it for
  this visit (it replaces Skip). The undo bar is gone: Gautam changes a flag by tapping its other
  button, or clears it on the card.
- **Thumb reach.** The flag control and Next sit in a bar fixed at the bottom of the screen; the + button
  is hidden on Sort.
- **Scheduled to-dos.** A to-do with a When date (`start_on` set, Today included) is decided already:
  it is not in Sort (nor in the Unsorted count), and not in the Schedule list or tile. Do First,
  Delegate and Delete still show it. Grafana's pie and median age follow the same rule (migration 00012).
