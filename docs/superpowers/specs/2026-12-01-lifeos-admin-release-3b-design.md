# lifeos-admin release 3b — design

Status: approved by Gautam, 1 Dec 2026. Earlier specs:
`2026-11-29-lifeos-admin-design.md` (release 1) and
`2026-11-30-lifeos-admin-release-2-design.md` (release 2).

## Intent

Gautam uses the app every day on his iPhone, as a Home Screen app. These are 7
items of feedback from that use. Most of them remove friction:

1. In Quick Find, the to-dos that he can still act on come first.
2. A reminder that was sent no longer shows its time on the to-do.
3. The Inbox row on Home shows how many to-dos wait there.
4. The app uses the Gruvbox Material dark hard palette.
5. Areas and projects get a line icon and a palette colour, not an emoji.
   "Emoji does not look good, especially the color."
6. A reminder has buttons to finish the to-do or to push it later, without
   opening the app. He acts on reminders on the phone, not the Watch.
7. A tap on the reminder body no longer opens Safari.

## Goals, non-goals, anti-goals

Goals: the 7 items above, live on the Pi, with the lifeos skill updated.

Non-goals:
- Web Push. It would open the Home Screen app on a tap, but iOS Web Push has
  no buttons. Gautam chose the buttons.
- Buttons for 15 minutes or 3 hours, in the notification or on the to-do
  card. ntfy allows at most 3 buttons. Gautam picked the 3, and he does not
  want the other durations on the card.
- Replacing or deleting a sent ntfy message after a tap. Tested on his phone
  on 30 Nov and again on 1 Dec, with the sequence ID in the path and in
  `X-Sequence-ID`, and with `PUT …/clear`. The server accepts all of them,
  but the iOS app shows each update as a new notification, ignores clear,
  and shows an empty message for a delete. Gautam: a known bug, leave it.
- A light theme.

Anti-goals:
- A button link that opens more than its one action on its one to-do.
- A second tap on a button that acts again. The test on 30 Nov showed that
  iOS keeps the buttons and sends one request for each tap (7 taps, 7 requests).
- A key in an ntfy message that opens the whole app.

## Constraints (found in recon and tests)

- **ntfy:** server v2.29.0 in container `infra-ntfy-1`, at most 3 actions per
  message. The iOS app runs `http` actions in the background: tested on
  30 Nov, Safari stayed closed and the request arrived. After the tap, iOS
  brings the ntfy app to the front. The server cannot change this.
- **Three layers enforce Access:**
  1. the Access application "LifeOS admin" at Cloudflare;
  2. `access: required: true` on the cloudflared ingress rule;
  3. `d.Check.Require` around the whole Go router (`internal/web/router.go`).

  A button request comes from the ntfy app with no Access cookie, so its
  path must pass all three.
- **Trigger `todos_clear_notified`** (migration 00002) sets `notified_at` to
  null when `remind_at` changes. Item 2 clears `remind_at` at the send, so the
  trigger must keep `notified_at` in that case.
- **Search** (`Service.Search`) returns `open` and `done` only, newest created
  first, limit 50.
- **The sidebar API already returns `inbox`** (`CountInbox`). Home shows only
  the Today count (`web/src/screens/Home.tsx:65`).
- **Emoji live in two places.** `areas.emoji` is set on 14 of 17 live areas.
  The same 14 area names start with the emoji (decision 14 of release 2: the
  emoji is typed into the name). 5 of 39 live project names start with an emoji.
- **Colours** are hard-coded: 171 hex values (50 distinct) in `web/src`, plus
  `#000000` in `web/index.html` (theme-color) and `web/public/manifest.webmanifest`.

## Approaches

Only the reminder buttons had a real choice: how a tap from the ntfy app gets
past Access.

1. **Signed link and one Access bypass path (chosen by Gautam).** Access lets
   `/hook/r` through with no login. Each button URL carries the to-do id, the
   action and an HMAC signature from a server key. The signature also names
   the one sent reminder, so a second tap does nothing. A leaked link can do
   only its one action on its one to-do, and only until that reminder is used.
2. **A Cloudflare service token in the button headers.** No bypass path, but
   every ntfy message (on the ntfy server and on the phone) holds a key that
   opens the whole app. Rejected.
3. **ntfy calls the server from the Pi.** Not possible: the iOS app sends the
   request from the phone.

For item 7 the choice was Web Push against ntfy. Gautam chose ntfy with
buttons, and no link on the body.

## Design

### 1. Quick Find order

- `Service.Search` returns `open`, `done` and `canceled` to-dos (not trashed,
  not repeat templates).
- Order:
  1. by status: open, then done, then canceled;
  2. open to-dos: `created_at desc`;
  3. done and canceled to-dos: `done_at desc nulls last`;
  4. then `id desc`.
- Limit 50, applied after the order, so open to-dos fill it first.
- One plain list. No headers, lines or gaps between the status groups (Gautam).
  The rows show status as they do now: a ticked box for done, a crossed box
  for canceled.

### 2. Clear the reminder after the send

- In `reminders.Tick`, the update after a send sets `notified_at = now` and
  `remind_at = null` in one statement. A reminder that is too late
  (`maxLate`) gets the same update.
- A new migration changes `clear_notified_on_remind_change`. It clears
  `notified_at` when the new `remind_at` is not null and differs from the old
  one, or when `start_on` or `list` changes. The send can then clear
  `remind_at` and keep `notified_at`. A When change or a move to Someday in
  the app makes old button links stale (section 6).
- The same migration clears the time on reminders sent before the deploy:
  `update public.todos set remind_at = null where notified_at is not null`.
- `notified_at` stays: it is the key of the button guard (section 6).
- `recordSent` (the fallback after a failed tick) also clears `remind_at`.
- The app needs no change. A to-do with no `remind_at` shows no time.
- Repeat copies are not affected: a copy gets its own `remind_at` when the
  copy pass makes it.

### 3. Inbox count on Home

- The Inbox row shows `sidebar.inbox`, with the same style and position as
  the Today count. It is hidden when the count is 0, as Today's is.
- The app icon badge stays the Today count.

### 4. Gruvbox Material dark hard

Source: sainnhe/gruvbox-material, background `hard`, foreground `material`,
dark. Gautam sent the same palette as an image on 1 Dec.

| Token | Hex | Use |
|---|---|---|
| bg_dim | `#141617` | behind sheets (dim layer base), status bar area if needed |
| bg0 | `#1d2021` | page background; theme-color; manifest background |
| bg1 | `#282828` | cards, sheets, grouped rows |
| bg3 | `#3c3836` | pressed rows, inputs, separators on bg1 |
| bg5 | `#504945` | borders, empty checkbox ring |
| bg_visual_blue | `#2e3b3b` | selected rows (multi-select), drag target |
| bg_visual_red | `#442e2d` | destructive button background, if any |
| fg0 | `#d4be98` | main text |
| fg1 | `#ddc7a1` | titles |
| grey2 | `#a89984` | secondary text (notes preview, dates) |
| grey1 | `#928374` | tertiary text, counts, placeholders |
| grey0 | `#7c6f64` | disabled, done-row text |
| red | `#ea6962` | deadline, Upcoming icon, destructive text |
| orange | `#e78a4e` | Someday icon |
| yellow | `#d8a657` | Today star, This-week badge |
| green | `#a9b665` | done checkbox, Logbook icon |
| aqua | `#89b482` | Anytime icon, default area icon |
| blue | `#7daea3` | Inbox icon, links, primary buttons, default project icon, Repeating icon |
| purple | `#d3869b` | free for icons |

- The tokens go in `web/src/styles.css` under `@theme` as Tailwind v4 colour
  variables (`--color-bg0`, `--color-fg0`, …). Every hard-coded hex in
  `web/src` becomes a token class or `var(--color-…)`.
- Text on a filled accent button is bg0.
- Trash keeps a grey icon (grey1).
- A test fails when a hex colour literal appears in `web/src` outside
  `styles.css`, so no old colour stays behind.

### 5. Icons for areas and projects

**Data.** A new migration:
- adds `icon text` and `icon_color text` to `public.areas` and
  `public.projects`, both null by default;
- adds a check: `icon_color in ('red','orange','yellow','green','aqua','blue','purple','grey')`;
- adds a check: `icon ~ '^[a-z0-9-]{1,40}$'`;
- sets `icon` and `icon_color` from each name's leading emoji, with the map
  below (Gautam asked for this on 1 Dec), and then removes the leading emoji
  and the space after it from the names of areas and projects (14 areas and
  5 projects live). An emoji that is not in the map gets no icon;

  | Emoji | Live name | icon | icon_color |
  |---|---|---|---|
  | ⏳ | Productivity (area) | `hourglass` | yellow |
  | ♟️ | Chess (area), 1500 Elo (project) | `crown` | purple |
  | 🍿 | Entertainment | `popcorn` | red |
  | 🎸 | Guitar | `guitar` | orange |
  | 🏍️ | Bike | `motorbike` | red |
  | 🏠 | Home | `house` | aqua |
  | 👨‍💻 | Personal | `user` | blue |
  | 💪 | Health | `heart-pulse` | red |
  | 💰 | Finance | `wallet` | green |
  | 💻 | Coding | `code` | blue |
  | 💾 | Technology | `cpu` | aqua |
  | 📈 | Quant (area), NeoQuant (project) | `trending-up` | green |
  | 📚 | Academics | `book-open` | yellow |
  | 🟣 | BFHL | `circle` | purple |
  | 🎓 | 6 Months MBA (project) | `graduation-cap` | yellow |
  | 📖 | Reading Goal (project) | `book-open` | orange |
  | 🟢 | IPD Analysis (project) | `circle` | green |

  Every icon in this map must exist in `lucide-react` and be in the curated
  list. The builder swaps a missing name for the nearest one and says so;
- drops `areas.emoji`. Its Down adds the column back, empty (data loss,
  documented, as earlier migration Downs).

**Icon set.** Lucide (`lucide-react`, ISC licence). The picker offers a
curated list of about 120 icons that suit life areas and projects (home,
health, money, work, travel, people, learning, hobbies, tools, vehicles,
nature, food, tech and so on). The list is a TypeScript array of Lucide names
with search words. Only these icons go into the bundle (static imports). An
unknown name in the database draws the default icon.

**Colours.** The 8 names above map to the palette: 7 accents and grey (grey1).

**Defaults, when `icon` is null:**
- an area draws the current area icon in aqua;
- a project draws the current progress pie in blue. With an icon, the icon
  replaces the pie, and the project shows no progress (Gautam chose this).

**Where icons draw:** everywhere an area or project draws now. This includes
Home rows, the area and project page title, `PlaceHeader`, the place label on
list rows, the Move sheet, and the `NewPlaceSheet`.

**Picker.** A sheet in the existing style:
1. a search field;
2. a grid of the matching icons, drawn in the selected colour;
3. a row of 8 colour dots;
4. "Remove icon", only when one is set.

A tap on an icon saves at once, with the selected colour. A tap on a dot
changes the colour and saves, if an icon is set. The default colour in the
picker is aqua for an area and blue for a project.

**How to open it:**
- the area or project page menu (`PlaceMenu`) has "Icon…";
- `NewPlaceSheet` has an icon button left of the name field.

**API.** `POST /api/areas/{id}/actions` and `/api/projects/{id}/actions` take
`{"type":"icon","icon":"<name>"|null,"color":"<name>"|null}`. A null icon
clears both columns. The server checks the format only (the database checks
it too). The list of icon names stays in the web app.

**Emoji removal elsewhere:**
- `Area.emoji` leaves the Go model, `queries/sidebar.sql`, `places.go` and
  `web/src/api.ts`;
- `e2e/emoji.spec.ts` is removed;
- the "one emoji per area" logic goes.

### 6. Reminder buttons

**Message.** `ntfy.Send` posts with:
- `Title: Reminder`, and the to-do title as the body (as now);
- no `Click` header, so a tap on the body opens only the ntfy app (Gautam);
- `Actions` with 3 `http` actions, in this order. Each has `method=POST` and
  `clear=true`:
  1. `Done`
  2. `In 1 hour`
  3. `Tomorrow 9:00`

**Button URL.** For example:
`https://lifeos.neoquant.trade/hook/r/{id}/{action}?n={notified}&s={sig}`.
- `action` is `done`, `hour` or `tomorrow`.
- `notified` is the reminder's `notified_at`, in Unix seconds. Tick writes it
  in the same transaction as the send. So Tick decides `now` before the
  send, puts it in the URL, and writes the same value.
- `sig` is base64url HMAC-SHA256 over `"{id}|{action}|{notified}"`, with the
  key `LIFEOS_HOOK_KEY` (32 random bytes, hex, in `deploy/.env` and in
  Supabase Vault as `lifeos/hook_key`).
- `Reminder` gets the `notified` time, so `Send` can build the URLs.

**Handler** `POST /hook/r/{id}/{action}`:
1. It is outside `Check.Require` (a separate chi route), and it is the only
   such route.
2. It rejects a bad or missing signature with 403, using a constant-time
   compare. It reads no body.
3. It loads the to-do and acts only when all of these are true. The second
   and later taps fail this guard, because the first tap changes the to-do.
   - `notified_at` equals `n`;
   - `remind_at` is null;
   - `status = 'open'`;
   - not trashed.
4. When the guard fails, it answers 200 with no change, and logs "stale" at
   info level.
5. The actions run through the normal `Service` path, so the change goes
   through `Apply` and the event hub. An open app updates at once.
   - **`done`:** the `complete` action.
   - **`hour`:** `at` = tap time + 1 hour, cut to the minute, in IST. First,
     if the to-do's `start_on` is null or before the date of `at`, apply
     `when` with that date. Then apply `remind` with the time of `at`.
     The new `remind_at` clears `notified_at` (trigger), so the link goes stale.
   - **`tomorrow`:** `when` with tomorrow's IST date, then `remind 09:00`.
6. It logs each call: id, action, and acted or stale.

**Cloudflare** (made with the API token in Supabase Vault, as in release 1):
- A second Access application, "LifeOS hook", for `lifeos.neoquant.trade/hook/r`.
  It has one policy: Bypass, Everyone. A more specific path wins over the root
  application.
- In `/etc/cloudflared/config.yml`, a new ingress rule goes before the
  current one: the same hostname, `path: ^/hook/r/`, with the same service and
  no `access` block.
- README: add both to "First deploy". Add a smoke check: a POST to `/hook/r/1/done`
  with a bad signature gives 403 from the app, not 302 from Access.

**Risk.** A link is a capability for one action on one to-do, until that
reminder is used or changed. Links live in the ntfy server's cache (12 h by
default) and on the phone.

### 7. lifeos skill

`~/digital-data-for-lifeos/migration/skills/lifeos/SKILL.md`:
- After a reminder is sent, `remind_at` is null and `notified_at` is set. To
  find "reminded to-dos", read `notified_at`.
- Areas have no emoji (remove `areas.emoji` from any query). Names have no
  emoji prefix. `icon` and `icon_color` exist; Claude does not set them unless
  asked.
- Rebuild the zip for upload.

Check the Grafana "open by area" panels (pi-infra) for `emoji`. Area labels
lose their emoji prefix.

## Tests (each item's proof)

- **Search:** open, done and canceled matches come back in that order, with
  the sort inside each group as above. 50 open matches hide all done ones.
- **Tick:** after a send, `remind_at` is null and `notified_at` = now. The
  too-late path does the same. The trigger still clears `notified_at` when
  `remind_at` changes to a new time.
- **Hook:**
  - a bad signature gives 403;
  - each of the 3 actions gives the expected `start_on`, `remind_at` and
    `status`, including "hour" across midnight IST;
  - a second identical call changes nothing;
  - a link from an older send changes nothing;
  - the route works with no Access header, and no other route does.
- **ntfy Send:** the request has 3 actions with correct signed URLs, and no
  `Click` header.
- **Web:**
  - Home shows the Inbox count (and hides 0);
  - the icon picker saves icon and colour, and Remove clears them;
  - a project with an icon draws no pie;
  - no hex literal stays outside `styles.css`.
- **Migration:** the emoji strip on a fixture (`🛒 Errands` → `Errands`,
  `Work` unchanged), the colour check, and the trigger change.
- **Phone check after deploy (Gautam):**
  - the 3 buttons act;
  - a second tap does nothing;
  - the colours look right;
  - pick an icon for one area and one project.

## Decisions Claude made (check these)

1. **The emoji → icon map** in section 5 (Gautam asked for a map; the
   icons and colours are Claude's picks). He can change any of them in the
   picker.
2. **Emoji leave the names** (not only the emoji column). Otherwise the emoji
   would still show inside every name.
3. **A curated list of about 120 icons, not all 1,500.** All of Lucide would
   add about 1 MB to an app that loads on a phone. The list can grow.
4. **Guard key = `notified_at`.** It needs no new table. A change to the
   reminder, the When or the list, or a finish in the app, makes old links
   stale. So "In 1 hour" cannot pull back a to-do that was moved to Someday
   or to a later day after the reminder.
9. **Reminders sent before the deploy** also lose their time (one update in
   the migration).
5. **A stale tap answers 200, not 409.** This way the ntfy app shows no error
   for a tap that does nothing on purpose.
6. **"In 1 hour" counts from the tap,** not from the reminder time.
7. **Too-late reminders** (Pi down more than 12 h) also lose `remind_at`.
8. **The colour mapping in the table above** (for example, Someday is orange
   and Repeating is blue).

## Deploy

Claude runs it, as in releases 1 to 3a, with the Cloudflare API token from
Supabase Vault:
1. Generate `LIFEOS_HOOK_KEY`. Store it in Supabase Vault (`lifeos/hook_key`) and in `deploy/.env`.
2. Create the "LifeOS hook" Access application and the cloudflared ingress
   rule. Restart cloudflared. Check that `/hook/r` reaches the app (403 for a
   bad signature) and that `/` still gives 302.
3. The usual pattern: stop the app, `pg_dump` backup, copy the old binary,
   `migrate --live`, `make install`, start, smoke checks, journal. The app
   is stopped while the migration drops `areas.emoji`, so the old binary
   never reads a missing column.
4. Rebuild the skill zip. Gautam uploads it.

Rollback: the old binary and the backup. The migration Down restores the
trigger and an empty `areas.emoji` column. It does not restore emoji names
or cleared reminder times; the backup has them.

## Left to the builder

- Exact Tailwind class names, and which grey each old grey maps to.
- The exact 120 icons and their search words.
- Sheet layout details of the picker, in the existing sheet style.
- The order of the work (suggested: 1, 3, 2, 6, 4, 5, skill).
