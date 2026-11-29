#!/usr/bin/env python3
"""Write the to-dos of a Things database as CSV (uuid,start,index) to stdout.

Usage: python3 -I scripts/things_export.py <copy of main.sqlite> > things.csv

Stdlib only. The database opens read-only. Pass a copy: the export folder
itself is read-only, and SQLite may need to write next to the file.
"""
import csv
import sqlite3
import sys
from pathlib import Path


def main(path):
    # as_uri() escapes # and ?, so they cannot cut the mode off the URI.
    db = sqlite3.connect(Path(path).resolve().as_uri() + "?mode=ro", uri=True)
    rows = db.execute('select uuid, start, "index" from TMTask where type = 0 order by uuid')
    out = csv.writer(sys.stdout, lineterminator="\n")
    out.writerow(["uuid", "start", "index"])
    out.writerows(rows)


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    main(sys.argv[1])
