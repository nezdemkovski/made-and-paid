import argparse
import hashlib
import json
import re
import zipfile
from pathlib import Path


def digest(archive, name):
    result = hashlib.sha256()
    with archive.open(name) as stream:
        while chunk := stream.read(1024 * 1024):
            result.update(chunk)
    return result.hexdigest()


def inventory(archive):
    names = set(archive.namelist())
    if len(names) != len(archive.infolist()):
        raise ValueError("duplicate ZIP member")
    log = json.loads(archive.read("retention.json"))
    account = log["account_id"]
    decisions = log["decisions"]
    previous = 0
    for row in decisions:
        if row["id"] <= previous or row["decision"] not in ("hold", "release", "dispose"):
            raise ValueError("invalid decision history")
        previous = row["id"]
    files = {"retention.json": digest(archive, "retention.json")}
    records = originals = 0
    for name in sorted(names):
        if not name.endswith("/record.json"):
            continue
        row = json.loads(archive.read(name))
        prefix = f'{row["id"]:012d}/'
        if name != prefix + "record.json" or row["account_id"] != account:
            raise ValueError(f"wrong record or company in {name}")
        records += 1
        files[name] = digest(archive, name)
        if row["kind"] in ("received", "prepared", "rendered"):
            original = prefix + "original-" + re.sub(r"[^\w.-]+", "_", row["filename"], flags=re.ASCII)
            files[original] = digest(archive, original)
            if row["sha256"] != files[original]:
                raise ValueError(f"digest mismatch in {original}")
            originals += 1
        elif row["sha256"] is not None:
            raise ValueError(f"unexpected payload in {name}")
    if names != files.keys():
        raise ValueError(f"unexpected member {min(names - files.keys())}")
    return dict(account_id=account, decisions=len(decisions), records=records,
                originals=originals, sha256=files)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("archive", type=Path)
    parser.add_argument("--compare", type=Path)
    args = parser.parse_args()
    try:
        with zipfile.ZipFile(args.archive) as archive:
            result = inventory(archive)
        if args.compare and result != json.loads(args.compare.read_bytes()):
            raise ValueError("archive differs from trusted inventory")
    except (OSError, KeyError, TypeError, ValueError, zipfile.BadZipFile) as error:
        raise SystemExit(f"Archive check failed: {error}")
    print(json.dumps(result, indent=2, sort_keys=True))


if __name__ == "__main__":
    main()
