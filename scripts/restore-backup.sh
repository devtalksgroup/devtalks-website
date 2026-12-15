#!/bin/sh
# Offline restore into a NEW, empty data directory. Never overwrite running data.
set -eu
[ "$#" -eq 2 ] || { echo "usage: $0 archive.tar.gz empty-data-dir" >&2; exit 2; }
archive=$1
dest=$2
[ -f "$archive" ] || { echo "archive not found" >&2; exit 1; }
mkdir -p "$dest"
[ -z "$(ls -A "$dest")" ] || { echo "destination must be empty" >&2; exit 1; }
# Python validates every member and extracts only the known regular-file layout.
python3 - "$archive" "$dest" <<'PY'
import os, pathlib, shutil, sys, tarfile
archive, dest = sys.argv[1:]
dest = pathlib.Path(dest).resolve()
with tarfile.open(archive, "r:gz") as t:
    items = t.getmembers()
    seen = set()
    for m in items:
        p = pathlib.PurePosixPath(m.name)
        parts = p.parts
        allowed = m.name in ("community.db", "manifest.json") or (
            len(parts) == 2 and parts[0] in ("avatars", "media", "library")
            and parts[1] and parts[1] not in (".", "..")
        )
        if not allowed or p.is_absolute() or ".." in parts or not m.isfile() or m.name in seen:
            raise SystemExit("unsafe backup member: " + m.name)
        seen.add(m.name)
    if "community.db" not in seen or "manifest.json" not in seen:
        raise SystemExit("incomplete backup")
    for m in items:
        target = dest.joinpath(*pathlib.PurePosixPath(m.name).parts)
        target.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with t.extractfile(m) as source, open(target, "xb") as out:
            shutil.copyfileobj(source, out)
        os.chmod(target, 0o600)
print("Restore extracted to new directory; preserve the original APP_SECRET_KEY separately.")
PY
