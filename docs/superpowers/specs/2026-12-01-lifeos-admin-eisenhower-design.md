# LifeOS admin: Eisenhower matrix (release 4) — design

Status: for Gautam's review, 1 Dec 2026. Branch `feat/eisenhower`.

## Intent

To-dos pile up and never get done. On 1 Dec 2026 there are 815 open to-dos: 717 in
Anytime, 48 in Inbox, 50 in Someday. About 96% of them are older than 30 days, and only 2
have a deadline. Gautam already picks his daily work from Today, and that habit works.

The matrix is a **review and insight tool**, not a second Today. It makes Gautam decide
about each old to-do (put it in a quadrant), shows where to-dos pile up, and shows the
trend in Grafana.

## Goals

1. Each to-do can have one quadrant: Do First (urgent, important), Schedule (important,
   not urgent), Delegate (urgent, not important), Delete (neither). A to-do with no
   quadrant is **Unsorted**.
2. A Sort screen walks through Unsorted to-dos one at a time, so the 815-to-do backlog can
   be sorted in a few short sessions.
3. A Matrix screen shows a 2×2 grid of count tiles. A tap on a tile opens that quadrant's
   list.
4. Each to-do row shows a quadrant marker before the title.
5. Three Grafana panels show the quadrant split, the done trend and the age per quadrant.

## Non-goals

- Automation of any kind. Delegate is a label only. Delegation is out of scope.
- Urgency from dates. The deadline, Today and When never change the quadrant (Gautam's
  pick: option 1, both flags manual).
- A quadrant on areas or projects.
- A change to Today, its order or its badge count.

## Anti-goals (a failure even if it works)

- The app trashes, cancels or moves a to-do because it is in Delete. A Delete to-do stays
  as it is until Gautam trashes or cancels it himself.
- A new to-do lands in Delete by default. Delete is always an explicit choice.
- The quadrant changes with no action from Gautam.
- A quadrant tap moves a to-do to Today or asks for a date. Gautam takes action from the
  quadrant lists himself.

## Approaches (decided)

- **A. One nullable `quadrant` column on `todos` (picked).** Values `do_first`,
  `schedule`, `delegate`, `delete`; null = Unsorted. One field for every screen, query and
  panel; no half-set state.
- B. Two nullable flags `urgent` and `important`. Matches the words, but a half-set to-do
  (urgent = true, important = null) needs a rule in every query. Rejected.
- A tags table: rejected, tags were dropped for good in release 1.

## Data

- Migration `00011_quadrant.sql`: `alter table public.todos add column quadrant text`
  with `check (quadrant in ('do_first','schedule','delegate','delete'))`. No default, no
  backfill: all existing to-dos start Unsorted. Down drops the column.
- The `touch` trigger runs as usual; a quadrant change updates `updated_at`.
- A repeat copy takes its template's quadrant when the copy is made (`MakeCopies`). A
  later change on the template does not change copies that exist.
- A done or canceled to-do keeps its quadrant (Grafana counts done per quadrant).
- Trash and restore keep the quadrant.
- New to-dos from every source (app, iOS Shortcut, lifeos skill) are Unsorted unless the
  source sets a quadrant.

## Actions

- New action in both twins (`web/src/actions.ts` and `internal/todos/rules.go`):
  `{ type: 'quadrant', value: 'do_first' | 'schedule' | 'delegate' | 'delete' | null }`.
  `null` sets the to-do back to Unsorted. Any other value is invalid (400).
- It changes `quadrant`. One extra rule (Gautam, 1 Dec): a quadrant set on an **Inbox**
  to-do also moves it to **Anytime** (`list = 'anytime'`), so sorting empties the Inbox.
  This rule is in the action itself, so it applies on the Sort screen, the to-do card and
  the bulk bar alike (Claude's call: one rule everywhere; an Inbox to-do with a quadrant
  would be odd). Clear (`null`) does not move it back to Inbox.
- It never changes When, deadline, reminder, area or project. Do First does not go to
  Today, and Schedule does not ask for a date (Gautam: he acts from the quadrant lists).
- It works on open, done and canceled to-dos and on repeat templates. It does not work on
  a trashed to-do (same rule as the other edit actions).
- Bulk: the bulk bar gets "Quadrant…", which opens the quadrant sheet and applies one value
  to all selected to-dos (the existing bulk path, one undo).

## Quadrant identity

One table, used by the marker, the picker, the tiles and the Sort buttons. Text never uses
the colour; the colour is on the icon only.

| Value | Name | Lucide icon | Colour token |
|---|---|---|---|
| `do_first` | Do First | `CircleAlert` | `--color-red` |
| `schedule` | Schedule | `CalendarClock` | `--color-yellow` |
| `delegate` | Delegate | `Forward` | `--color-aqua` |
| `delete` | Delete | `Ban` | `--color-grey1` |

A small `quadrants.ts` holds this table, as a literal map (the Tailwind purge lesson from
release 3b). No hex literals outside `styles.css` (the palette test).

## Row marker (Gautam's pick: A)

- The quadrant icon shows before the title, at 13 px, in the same place as the Today star
  and the repeat icon. Order: repeat icon, Today star, quadrant icon, title.
- Unsorted: no marker.
- Screen readers get the name as text: "Do First: ", like "Today: " now.
- A closed (done or canceled) row shows the marker in `grey0`, like its other text.

## To-do card

- A new "Quadrant" row on the to-do card, beside When, Deadline and Reminder. It shows the
  icon and name, or "Unsorted".
- A tap opens the quadrant sheet: four rows (icon, name, a one-line meaning such as
  "Urgent and important") and "Clear" when a quadrant is set.

## Matrix screen (Gautam's pick: option 1, count tiles)

- Route `/matrix`. Home gets a "Matrix" row below Someday, with `Grid2x2` as its icon. The
  Home count is the number of open Unsorted to-dos.
- The screen shows a 2×2 grid: Do First top left, Schedule top right, Delegate bottom left,
  Delete bottom right. Each tile shows icon, name, the count of open to-dos and "oldest N d"
  (days since `created_at` of the oldest one; hidden when the count is 0).
- Below the grid: "Unsorted N" and a Sort button (hidden when N is 0).
- Counts cover open, untrashed to-dos only, and exclude repeat templates. Repeat copies
  count.
- The screen updates live (the existing SSE refresh).

## Quadrant lists

- Route `/matrix/{quadrant}` for each of the four values. Title and icon from the identity
  table.
- Open, untrashed to-dos in that quadrant from Inbox, Anytime and Someday, grouped by area
  and project in the same way as Anytime (`groupByPlace`), in Anytime order. Repeat
  templates are not shown.
- All the usual row actions work: open the card, complete, select, bulk bar. Drag reorder
  is off on these lists (the order is Anytime's).
- The row marker is hidden on these lists, because the header names the quadrant (same
  idea as `hidePlace`).

## Sort screen

- Route `/matrix/sort`. It shows one Unsorted open to-do at a time: title, area or project
  with its icon, list, and age ("added 214 d ago").
- Order: Inbox first, then all others oldest first (`created_at`, then `id`).
- Five buttons: Do First, Schedule, Delegate, Delete, Skip. A quadrant button sets the
  quadrant (and moves an Inbox to-do to Anytime, see Actions) and shows the next to-do. Skip moves on and leaves it Unsorted; a skipped
  to-do comes back on the next visit to the screen (Skip lasts for this visit only).
- A tap on the title opens the to-do card, where Gautam can trash, cancel, complete or edit
  it. When he closes the card, a to-do that is no longer open and Unsorted drops out.
- An undo toast after each quadrant tap ("Moved to Schedule · Undo"), the same as other
  actions.
- A counter at the top: "12 sorted · 803 left".
- When nothing is left: "All sorted" and a link back to the Matrix screen.

## Grafana

Three panels on the "Supabase data" dashboard (`~/pi-infra/dashboards/supabase-data.json`),
in a new row "Eisenhower", same Postgres data source:

1. **Open to-dos by quadrant** — pie chart, five slices: the four quadrants and Unsorted.
   Open, untrashed, not a repeat template.
2. **Done per week by quadrant** — stacked bars per IST week of `done_at`, status `done`
   only, last 12 weeks, Unsorted as its own series.
3. **Median age by quadrant** — bar chart, median days since `created_at` of open to-dos,
   five bars.

Colours follow the identity table (Unsorted = `fg0`). Legend and labels use names, not
values. The dashboard JSON change is committed in the `pi-infra` repo, not here.

## lifeos skill

`~/digital-data-for-lifeos/migration/skills/lifeos/SKILL.md` learns the `quadrant` column:

- "mark X as Do First" (or urgent and important, or a quadrant name) sets it on the
  matching open to-do.
- A new to-do stays Unsorted unless Gautam names a quadrant or says urgent/important.
- TAXONOMY.md lists the column. The skill zip is rebuilt for upload.

## Constraints

- Same stack and patterns as releases 1 to 3b: Go + sqlc + goose, React 19 + TanStack
  Query, vitest, Gruvbox tokens, Lucide icons.
- The `quadrant` action is in both twins, with the same tests on each side.
- Live DB writes happen only at deploy (backup first, the usual deploy steps).
- Phone first: the matrix tiles and Sort buttons are at least 44 px high.

## Left to the builder

- Exact SQL for the Grafana panels and the sidebar count.
- Exact copy of the one-line meanings in the quadrant sheet.
- Tile layout details within the Gruvbox theme.
- Whether the Sort screen fetches one page of Unsorted to-dos or all of them (815 rows is
  fine either way).
