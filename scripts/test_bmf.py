import json
import runpy
import unittest
from datetime import date
from pathlib import Path


bmf = runpy.run_path(str(Path(__file__).with_name("update-bmf.py")))


class Publication(unittest.TestCase):
    def setUp(self):
        self.history = json.loads(bmf["TARGET"].read_text())
        self.period = date(2026, 11, 1)
        self.source = bmf["PORTAL"] + "?year=2026"
        self.key = "2026-11"
        self.previous = {k: v for k, v in self.history.items() if k < self.key}
        rows = ["Land;Währung;" + ";".join(bmf["MONTHS"])]
        for code in self.history[self.key]["quotes"]:
            values = [self.history[f"2026-{i:02}"]["quotes"][code] for i in range(1, 12)]
            rows.append("Land;1 Euro;" + ";".join(v.replace(".", ",") + " " + code for v in values) + ";")
        self.data = "\n".join(rows).encode()

    def test_append_and_replay(self):
        result = bmf["update"](self.previous, self.period, self.data, self.source)
        self.assertEqual(self.history[self.key]["quotes"], result[self.key]["quotes"])
        self.assertEqual(result, bmf["update"](result, self.period, self.data, self.source))

    def test_changed_history_partial_month_and_wrong_source(self):
        for data, source in [(self.data.replace(b"1,1738 USD", b"1,1739 USD"), self.source),
                             (self.data.replace(b"1,1064 USD", b""), self.source),
                             (self.data, "https://example.org/2026.csv")]:
            with self.assertRaises(ValueError):
                bmf["update"](self.previous, self.period, data, source)


if __name__ == "__main__":
    unittest.main()
