import csv
import io
import re
from pathlib import Path
from urllib.request import urlopen


index = "https://www.bundesbank.de/en/tasks/payment-systems/services/bank-sort-codes/download-bank-sort-codes-626218"
with urlopen(index, timeout=30) as response:
    html = response.read().decode()
link = re.search(r'href="(https://www.bundesbank.de/resource/blob/[^"]+/blz-aktuell-csv-data.csv)"', html)
with urlopen(link[1], timeout=30) as response:
    rows = csv.reader(io.StringIO(response.read().decode("latin-1")), delimiter=";")
banks = {}
for row in rows:
    if row[1] == "1" and row[10] != "D" and row[7]:
        if not re.fullmatch(r"[0-9]{8}", row[0]) or not re.fullmatch(r"[A-Z0-9]{8}([A-Z0-9]{3})?", row[7]) or row[0] in banks:
            raise ValueError(row)
        banks[row[0]] = f"{row[7]}\t{row[2]}"
if len(banks) < 2000:
    raise ValueError("Incomplete Bundesbank directory")
target = Path(__file__).resolve().parents[1] / "support/tax/countries/de/banks.tsv"
target.write_text("".join(f"{key}\t{banks[key]}\n" for key in sorted(banks)), encoding="utf-8")
print(link[1], len(banks))
