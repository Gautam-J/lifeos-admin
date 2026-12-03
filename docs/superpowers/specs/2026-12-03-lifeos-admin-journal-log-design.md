# Journal log endpoint (short design)

Approved by Gautam 3 Dec 2026 (point 5 changed: no `## tl;dr` check).

**Why:** an iOS Shortcut asks for text and logs it to today's journal page in Outline, without Claude.

**Endpoint:** `POST /api/journal/log`, body `{"text": "..."}`, behind Access like every `/api` route (the Shortcut
uses the service token "iPhone Shortcut (LifeOS admin)"). 201 `{"url", "line"}`; blank text 400; Outline failure 502.

**Line:** `* HH:mm <text>`, the time in IST when the request arrives. The text is verbatim: only trailing white space
goes, and its second and later lines are indented 2 spaces so the entry stays one bullet.

**Page:** Journal collection → year `2006` → month `2006-01 January` → day `2006-01-02 Mon`, found by exact title in
the collection tree (`collections.documents`). A missing year or month is made with no body; a missing day is made
with `## Log` and the line. On an existing day the line goes after the last line of `## Log`, before the next heading;
with no `## Log`, the section is added at the end of the page.

**Config:** `LIFEOS_OUTLINE_URL` (default `http://127.0.0.1:8500`), `LIFEOS_OUTLINE_TOKEN` (Vault `outline/api_key`).

**Approaches:** tree lookup (chosen: exact, one call) vs title search (fuzzy, limited to 25 hits, "2026" matches
hundreds of pages). Calling the Outline API from the Shortcut directly would put the Outline key on the phone.

**Not in scope:** past days, a chosen time, tags. Two logs within about 1 s can lose one (read, then write).
