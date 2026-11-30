#!/usr/bin/env python3
"""Write the open repeat templates of a Things database, and their open
copies, as JSON to stdout, for `lifeos-admin import-repeats`.

Usage: python3 -I scripts/things_repeats.py <copy of main.sqlite> > repeats.json

Stdlib only. The database opens read-only. Pass a copy: the export folder
itself is read-only, and SQLite may need to write next to the file.
"next" and "reminder" are Things' packed integers; the Go side unpacks them.
"""
import json
import plistlib
import sqlite3
import sys
from pathlib import Path


def main(path):
    # as_uri() escapes # and ?, so they cannot cut the mode off the URI.
    db = sqlite3.connect(Path(path).resolve().as_uri() + "?mode=ro", uri=True)
    templates = [
        {"uuid": uuid, "rule": plistlib.loads(rule), "next": nxt, "reminder": reminder, "paused": bool(paused)}
        for uuid, rule, nxt, reminder, paused in db.execute(
            "select uuid, rt1_recurrenceRule, rt1_nextInstanceStartDate, reminderTime, rt1_instanceCreationPaused"
            " from TMTask where rt1_recurrenceRule is not null and status = 0 and trashed = 0 order by uuid")
    ]
    instances = [
        {"uuid": uuid, "template": template}
        for uuid, template in db.execute(
            "select uuid, rt1_repeatingTemplate from TMTask"
            " where rt1_repeatingTemplate is not null and status = 0 and trashed = 0 order by uuid")
    ]
    json.dump({"templates": templates, "instances": instances}, sys.stdout, indent=1)
    print()


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    main(sys.argv[1])
