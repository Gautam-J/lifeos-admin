---
name: lifeos
description: Use when Gautam tells you what happened or what he plans (started or finished a book, film, series or game; a ride or trip; a habit done; a task to do or done; a link, quote, idea, feeling or lesson; anything about his day), or asks about his past, and you can reach his LifeOS stores - Supabase Postgres (SQL, e.g. execute_sql) and the Outline wiki (Outline MCP tools).
---

# LifeOS: one message, every place it belongs

## Core rule

Gautam says what happened or what is to happen. You log **all** of it, in **every** store it touches, in one go:

- **Supabase Postgres holds facts** you count, filter, chart or map: rows.
- **Outline holds prose** you read: pages. The **Journal** is the timeline of record.
- **Anything that happened gets a journal Log line on the day it happened**, plus a row for each fact. A row and a journal line are different records, not duplicates. Always write both.
- **Read before you write.** Find the existing row or page first. Update it; never create a second one.
- **Never lose history.** Never overwrite a date, rating or status that records an earlier event (see Re-reads).

## The loop (run it for every message)

1. **Split** the message into facts: what, when (IST date and time), status change, numbers, people, places.
2. **Route** each fact with the table below.
3. **Read**: run the lookups for every target (exact SQL in Recipes). Use the verb to pick `media.kind`.
4. **Decide what to ask** (Ask rules). Write everything certain now. Hold back only the uncertain fact.
5. **Write the rows** in Supabase, then **the journal line** in Outline. Link them both ways.
6. **Reply** with one line per write (what changed, where), then your one question, if any.

## Routing: what a message means and where it goes

| Gautam says | Supabase | Outline |
|---|---|---|
| Started reading / watching / playing / listening to X | `media`: status `in_progress`, `started_on` | Journal Log line, linked to X's Library page if one exists |
| Finished X (maybe a rating) | `media`: status `done`, `finished_on`, `my_rating` (out of 5) | Log line. Notes, learnings or quotes given → Library page (see R7) |
| Dropped or stopped X | `media`: status `dropped` | Log line |
| Wants to read / watch X | `media`: status `wishlist` (only if no row) | none |
| Did a habit (cold shower, gym, meditation …) | `habit_logs` row for that day | Log line |
| Needs to do X (by a date) | `todos`: status `open`, `due_on` | none |
| Did a task | `todos`: the open match becomes `done`, `done_at`; no match → a new `done` row | Log line. A work task also goes under `## Tasks completed` |
| Rode to / visited a place | `places`: status `visited`, `ride_on`, `km_one_way`, visit in `attrs.visits` | Log line, linked to the place's Wiki page if one exists |
| Planned a ride to a place | `places`: status `planned`, `ride_on` = the planned day | none |
| Met or talked to someone | none (names stay in the journal) | Log line with the name |
| Saved a link | `bookmarks`: status `unread` | none |
| A quote, lyric or book highlight | `quotes` (+ `media_id` when it is from a book) | none |
| Learned something | none | Day page `## Things I learned today`. A longer note → Notes page under its topic hub |
| Gratitude, good thing, bad thing, reflection | none | Day page: `## Grateful for`, `## Good things that happened today`, `## One thing that sucked`, `## Reflections` |
| An idea | none | Work ideas → **Work log**. Other ideas → **Projects**. Unclear → **Inbox** |
| A week's review | none | Journal page under the month (title `Week NN review (YYYY-MM-DD to YYYY-MM-DD)`) |
| A question about his past | read only (Read recipes) | `list_documents` search, `fetch` the day page |

## Ask rules

Ask **only** when the answer changes what you write and you cannot find it in the data. Give the options and your default, in one message. Write all the certain facts first.

**Ask when:**
1. **Two or more rows still match** after the kind (from the verb) and the exact title.
2. **A habit name matches no `habits` row**: ask whether to create the habit.
3. **The date cannot be worked out** ("a while ago"). "Today", "last night", "this morning" and "Friday" can be worked out: do it.

**Do not ask:**
- What the data already says. Look it up.
- Whether to write both the row and the journal. Always both.
- Whether a re-read gets a new row. It never does (Re-reads below).
- Vehicle, return trip or units. Rides are motorbike rides; `km_one_way` is one way, as he says.
- Whether to create a row for a companion. Companions go only in the Log line.

### Re-reads (also re-watches and replays)

A re-read is a new read of a `media` row that already has status `done` (or a `finished_on`). Gautam's rule (29 Nov 2026): **update the same row and keep the old read. Do not ask.**

1. Move the old read (`started_on`, `finished_on`, `my_rating`, `status`) into `attrs.reads` (R1b).
2. Write the new read in the main columns.
3. Never insert a second row for the same work.
4. **The message says "finished" and no start is on record** (a finished book finished again): do the same. The new read has `started_on` NULL and status `done`.
5. Say it in the Log line, e.g. `- 21:15 Started re-reading [Atomic Habits](/doc/...) (first read 2021).`

## Supabase: the tables (schema `public`)

Every table also has: `id` (bigint, identity), `created_at`, `updated_at` (automatic), `source` (who wrote it), `source_key`, `attrs` (jsonb, for extra fields).

- **Rows you create:** `source = 'agent'`. Leave `source_key` to its default.
- **Dates:** `YYYY-MM-DD`. **Timestamps:** with `+05:30`. The day is the **IST** day (Asia/Kolkata).
- **Do not touch** schema `archive`: it is the private raw copy of the old exports, read only.

| Table | Columns that matter | Values and notes |
|---|---|---|
| `media` | kind, title, creators[], genres[], language, status, rating, my_rating, started_on, finished_on, format, priority, url, one_liner, outline_url | kind: `book` `movie` `series` `game` `article` `podcast` `video` `tweet`. status: `wishlist` `in_progress` `done` `dropped`. `my_rating` out of 5. `outline_url` = its Library page |
| `todos` | title, notes, status, due_on, done_at, area_id → `areas`, project_id → `projects`, heading, tags[], checklist (jsonb), trashed | status: `open` `done` `canceled` (default `open`). Leave `trashed` false |
| `areas` | name, emoji | 17 life areas (names start with an emoji, e.g. `🏍️ Bike`, `💪 Health`, `🟣 BFHL`). Match by the words, not the emoji |
| `projects` | name, area_id, status, notes, started_on, completed_on, outline_url | status: `active` `done` `canceled` `someday` |
| `habits` | name (unique), active | e.g. `cold shower`, `gym`, `Workout`, `Meditate`, `Wake Up Early`, `Read Book`, `Chess`. An inactive habit can still be logged |
| `habit_logs` | habit_id → `habits`, logged_on, status | status: `done` (default) or `skipped`. **One row per habit per day** (unique). `logged_on` defaults to today, IST |
| `places` | name, kind, status, ride_on, km_one_way, rating, tags[], description, on_the_way[], lat, lon, maps_url, outline_url | status: `wishlist` `planned` `visited`. One row per place; each visit also in `attrs.visits`. The Grafana rides map needs lat and lon |
| `bookmarks` | url, title, excerpt, note, folder, tags[], status, saved_at | status: `unread` `read` `archived`. One row per URL |
| `quotes` | kind, text, author, source_title, media_id → `media`, song, language, tags[], location | kind: `quote` `lyric` `highlight` |
| `people` | name, aliases[], kind, notes, outline_url | Authors, creators and work contacts. Do not add companions from the journal |
| `courses`, `subscriptions` | (college courses; paid subscriptions) | Write only when asked |

The phone Shortcut inserts into `todos` (title only) and `habit_logs` with `source = 'shortcut'`. Treat those rows like any other.

## Outline: the wiki

| Collection | Holds | Inside |
|---|---|---|
| **Journal** | One page per day | Year `2026` → Month `2026-11 November` → Day `2026-11-28 Sat`. Weekly reviews sit under the month |
| **Notes** | Gautam's own knowledge notes | Topic hubs: AI & ML, Programming & DSA, Data & Systems, Finance & Investing, Psychology & Self-growth, Productivity & PKM, Chess, Health & Fitness, Science, Insurance, Motorcycles, Home & Life admin, College, Other |
| **Library** | One page per book, article, film … that has notes | Hubs: Books, Articles, Movies, Series, Games, Other |
| **Wiki** | Pages Claude maintains (concepts, entities, places) | Hubs: Concepts, Entities, Places, Comparisons, Queries, Quotes |
| **Projects** | Personal and side projects, their ideas | One page per project |
| **Work log** | Work at BFHL: projects, ideas, notes | One page per topic |
| **Life** | Vision, goals, plans, home, recipes | Flat |
| **Inbox** | Captures with no home yet; `Restored` hub (old lines, read only) | Flat |
| **Archive** | History only | Do not write here |

**Day page.** Title `YYYY-MM-DD Ddd` (e.g. `2026-11-28 Sat`). Its sections, in this order, only those that have content: `## Grateful for`, `## What would make today great?`, `## Highlight of the day`, `## Good things that happened today`, `## Things I learned today`, `## One thing that sucked`, `## Reflections`, `## Log`, `## Tasks completed`, `## tl;dr`. Old days imported from Day One, Obsidian and LifeOS keep their own layout. Add to them; do not reshape them.

**Log line.** `- HH:MM <what happened, in Gautam's words, past tense>`, with links. HH:MM is the event's IST time when known, otherwise the message time. When the day is known but the time is not (e.g. "last night"), log it on that day without a time: `- Finished [Atomic Habits](…) (4★)`.

**Other pages.** The first line is a properties line: `Created: YYYY-MM-DD · Source: Claude · Tags: a, b`. `list_templates` gives Daily journal, Weekly review, Monthly review, Book, Atomic note, Reference note, Idea, Project, Person, Place.

**Links.** In page text, link a page with its path from `fetch` or `create_document`: `[Dune](/doc/dune-AbC123)`. In Supabase `outline_url`, store the full URL: `https://outline.neoquant.trade/doc/dune-AbC123`.

**Editing.** Never use `editMode: "replace"` on a page that exists: it wipes formatting and comments. Use `"append"`, or `"patch"` with `findText`. Never change Gautam's existing lines.

## Recipes

**R1. Start, finish or drop media.** Pick `kind` from the verb: reading → `book` (or `article`), watching → `movie` or `series`, playing → `game`, listening → `podcast`.
```sql
-- Lookup: exact title first, then a prefix match, both within the kind.
select id, kind, title, status, started_on, finished_on, my_rating, outline_url, attrs
from media where kind = 'book' and (lower(title) = lower('Dune') or title ilike 'Dune:%' or title ilike 'Dune (%');
-- Start, when the row is wishlist / dropped / has no status (not done: that is a re-read):
update media set status = 'in_progress', started_on = '2026-11-28' where id = 285 returning id, status, started_on;
-- No row: create it. Fill creators only when you are sure (he said it, or it is a famous work).
insert into media (kind, title, creators, status, started_on, source)
values ('book', 'Dune', '{Frank Herbert}', 'in_progress', '2026-11-28', 'agent') returning id;
-- Finish (not a re-read):
update media set status = 'done', finished_on = '2026-11-27', my_rating = 4 where id = 364;
```
**R1b. Re-read**: keep the old read, start the new one.
```sql
update media set
  attrs = jsonb_set(attrs, '{reads}', coalesce(attrs->'reads', '[]'::jsonb) || jsonb_build_array(jsonb_build_object(
          'started_on', started_on, 'finished_on', finished_on, 'my_rating', my_rating, 'status', status))),
  status = 'in_progress', started_on = '2026-11-28', finished_on = null, my_rating = null
where id = 364;
-- "Finished it again" with no start on record: same statement, but set
--   status = 'done', started_on = null, finished_on = '<date>', my_rating = <his rating or null>.
```
**R2. Habit.**
```sql
select id, name, active from habits where lower(name) = lower('cold shower');
insert into habit_logs (habit_id, logged_on, status, source) values (2, '2026-11-28', 'done', 'agent')
on conflict (habit_id, logged_on) do nothing;
```
**R3. Todo.**
```sql
select id, name from areas;                                  -- pick the area by its words ('Bike'), else NULL
insert into todos (title, due_on, area_id, source) values ('Renew bike insurance', '2026-12-04', 13, 'agent') returning id;
-- Done: close the open match, else insert a done row.
select id, title from todos where status = 'open' and not trashed and title ilike '%bike insurance%';
update todos set status = 'done', done_at = now() where id = <id from the lookup>;
```
**R4. Ride or visit.**
```sql
select id, name, status, ride_on, km_one_way, attrs->'visits' as visits, outline_url from places where lower(name) = lower('Mulshi Dam');
-- Already 'visited' with a ride_on that is not in attrs.visits yet (migrated rows): keep that visit first.
update places set attrs = jsonb_set(attrs, '{visits}', coalesce(attrs->'visits', '[]'::jsonb) ||
          jsonb_build_array(jsonb_build_object('date', ride_on, 'km_one_way', km_one_way)))
where id = 6 and status = 'visited' and ride_on is not null
  and not coalesce(attrs->'visits', '[]'::jsonb) @> jsonb_build_array(jsonb_build_object('date', ride_on));
-- Then record the new visit.
update places set status = 'visited', ride_on = '2026-11-28', km_one_way = coalesce(km_one_way, 55),
  attrs = jsonb_set(attrs, '{visits}', coalesce(attrs->'visits', '[]'::jsonb) ||
          jsonb_build_array(jsonb_build_object('date', '2026-11-28', 'km_one_way', 55, 'with', 'Ashish')))
where id = 6;
-- New place: insert (name, status 'visited', ride_on, km_one_way, maps_url if he gave a link, source 'agent').
-- No coordinates known: leave lat/lon NULL and say the map needs them.
```
**R5. Bookmark or quote.** Look up by `url` (bookmarks) or by `lower(text)` (quotes) first. Insert only when there is no match.

**R6. Journal Log line.**
1. `list_collections` → the id of **Journal**. `list_collection_documents` (Journal) → the tree.
2. Find Year `2026` → Month `2026-11 November` → Day `2026-11-28 Sat`. Create any that is missing, parent first: `create_document` with `parentDocumentId`. A new day page gets only the sections you fill, e.g. `## Log\n\n- 21:15 …`.
3. The day exists: `fetch` it.
   - **It has `## Log`:** `update_document` with `editMode: "patch"`. Set `findText` to the last line under `## Log`, and `text` to that line + `\n- HH:MM …`.
   - **It has no `## Log`:** `update_document` with `editMode: "append"` and `text` `\n## Log\n\n- HH:MM …`.
4. Skip the write when the page already has the same event.

**R7. Library page** (only when Gautam gives notes, learnings or quotes, or asks):
1. `create_document` under the Library **Books** hub (or Movies …), titled with the work's title, from the **Book** template.
2. Store its full URL in `media.outline_url`. Link it from the Log line.

## Read recipes (answer questions)

```sql
select title, started_on from media where status = 'in_progress' order by started_on desc;              -- what am I reading/watching
select h.name, count(*) from habit_logs l join habits h on h.id = l.habit_id
 where l.logged_on >= date_trunc('week', now() at time zone 'Asia/Kolkata')::date group by 1;          -- habits this week
select title, due_on from todos where status = 'open' and not trashed and due_on <= current_date + 7 order by due_on;
select name, ride_on, km_one_way from places where status = 'visited' order by ride_on desc nulls last limit 5;
```
For "what did I do on …": `fetch` that day page, found by its title in the Journal tree. For "when did I …": `list_documents` with a search query.

## Never

- Invent tables, columns or status words. The tables above are all that exist.
- Delete a row or a page, or write to `archive` or the Archive collection.
- Overwrite an earlier read's dates or rating (Re-reads), or a place's earlier visit.
- Use `editMode: "replace"` on an existing page, or reword Gautam's lines.
- Store passwords or keys anywhere.

## Common mistakes

| Mistake | Do this instead |
|---|---|
| Guessing `books`, `tasks`, `rides`, `log_date`, `due_date`, status `reading`/`finished`/`todo` | `media`, `todos`, `places`, `logged_on`, `due_on`; status `in_progress` / `done` / `open` |
| Writing only the row (or only Outline) "to avoid duplicates" | The row and the journal line are different records: write both |
| `title ilike '%dune%'` (also matches the film "Dune - Part 1") | Kind from the verb, then the exact title |
| Setting `finished_on` on a book already finished in 2021 | Re-read: keep the old read in `attrs.reads`, same row, no question |
| Asking about the vehicle, a return trip, or whether to add a companion | Do not ask: the Ask rules list what to ask |
| Creating a second day page or habit log for the same day | Look it up first; `on conflict do nothing` for habits |

## Worked example

Message, at 21:15 IST on 2026-11-28: **"Started reading Dune today."**

1. **Facts:** Dune (a book, from "reading"), started, 2026-11-28.
2. **Read:** the `media` lookup with kind `book` finds id 285, "Dune", status `wishlist`. It is not finished, so this is not a re-read. The film "Dune - Part 1" is kind `movie`, so it is not matched.
3. **Write the row:** `update media set status = 'in_progress', started_on = '2026-11-28' where id = 285;`
4. **Write the journal:** Journal → `2026` → `2026-11 November` → `2026-11-28 Sat` (create it if missing). Add under `## Log`: `- 21:15 Started reading Dune` (with a link `[Dune](…)` if `media.outline_url` is set).
5. **Reply:** "Dune is now *in progress* (started 28 Nov) in your media list, and it is in today's journal Log."
