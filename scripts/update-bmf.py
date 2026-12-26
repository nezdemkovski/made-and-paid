import argparse
import csv
import hashlib
import html
import io
import json
import re
from datetime import date, timedelta
from decimal import Decimal
from pathlib import Path
from urllib.parse import urljoin, urlsplit
from urllib.request import urlopen


PORTAL = "https://www.bundesfinanzministerium.de/Datenportal/Daten/offene-daten/steuern-zoelle/umsatzsteuer-umrechnungskurse/umsatzsteuer-umrechnungskurse.html"
TARGET = Path(__file__).resolve().parents[1] / "support/tax/countries/de/bmf.json"
MONTHS = "Januar Februar März April Mai Juni Juli August September Oktober November Dezember".split()


def official(url):
    parsed = urlsplit(url)
    if parsed.scheme != "https" or parsed.netloc != urlsplit(PORTAL).netloc:
        raise ValueError("Expected an official BMF URL")
    return url


def fetch(url):
    with urlopen(official(url), timeout=30) as response:
        official(response.url)
        data = response.read(2_000_001)
    if len(data) > 2_000_000:
        raise ValueError("Unexpected file size")
    return data


def discover(year):
    page = fetch(PORTAL).decode("utf-8")
    links = {urljoin(PORTAL, html.unescape(link)) for link in re.findall(
        r'href=["\x27]([^"\x27]+\.csv(?:\?[^"\x27]*)?)["\x27]', page, re.I
    ) if str(year) in link}
    if len(links) != 1:
        raise ValueError(f"Expected one BMF CSV for {year}, found {len(links)}")
    return links.pop()


def parse(data, month):
    try:
        text = data.decode("utf-8-sig")
    except UnicodeDecodeError:
        text = data.decode("cp1252")
    result = {}
    columns = []
    for row in csv.reader(io.StringIO(text), delimiter=";"):
        if not columns:
            columns = [i for i, cell in enumerate(row) if cell.strip().startswith("Januar")]
            if columns:
                offset = columns[0]
                columns = list(range(offset, offset + month))
                if any(not row[i].strip().startswith(MONTHS[n]) for n, i in enumerate(columns)):
                    raise ValueError("Unexpected BMF month order")
            continue
        if not any(row) or len(row) <= columns[0]:
            continue
        codes = set(re.findall(r"\b[A-Z]{3}\b", " ".join(row[columns[0]:]))) or set(
            re.findall(r"\b[A-Z]{3}\b", " ".join(row[:columns[0]])))
        if not codes:
            continue
        if len(codes) != 1 or len(row) <= columns[-1]:
            raise ValueError("Inconsistent currency row")
        code = codes.pop()
        if code in result:
            raise ValueError(f"Duplicate currency {code}")
        values = []
        for i in columns:
            value = row[i].replace(code, "").strip().replace(",", ".")
            if not re.fullmatch(r"[0-9]{1,6}\.[0-9]{1,8}", value) or Decimal(value) <= 0:
                raise ValueError(f"Invalid {code} rate for {MONTHS[i - columns[0]]}")
            values.append(value)
        result[code] = values
    if len(result) < 25 or not {"USD", "GBP", "CZK", "JPY", "CHF"} <= result.keys():
        raise ValueError("Incomplete BMF publication")
    return result


def update(history, period, data, source):
    if str(period.year) not in official(source):
        raise ValueError("Wrong publication year")
    rates = parse(data, period.month)
    updated = history.copy()
    for i in range(period.month):
        key = f"{period.year}-{i+1:02}"
        quotes = {code: values[i] for code, values in rates.items()}
        if key in history:
            if history[key]["quotes"] != quotes:
                raise ValueError(f"BMF revised {key}. Review the differences before importing.")
            continue
        updated[key] = dict(source=source, sha256=hashlib.sha256(data).hexdigest(), quotes=quotes)
    return updated


if __name__ == "__main__":
    cli = argparse.ArgumentParser()
    cli.add_argument("--file", type=Path)
    cli.add_argument("--source")
    cli.add_argument("--period")
    args = cli.parse_args()
    last = date.today().replace(day=1) - timedelta(days=1)
    period = date.fromisoformat(args.period + "-01") if args.period else last
    if period > last or period.year < 2026 or (args.file and not args.source):
        cli.error("Use a closed month since January 2026 and supply --source for a local CSV")
    source = args.source or discover(period.year)
    data = args.file.read_bytes() if args.file else fetch(source)
    history = json.loads(TARGET.read_text())
    next_history = update(history, period, data, source)
    TARGET.write_text(json.dumps(next_history, sort_keys=True, indent=2) + "\n")
    print("New BMF months", sorted(next_history.keys() - history.keys()))
