import re
import subprocess
import xml.etree.ElementTree as ET
from decimal import Decimal
from pathlib import Path


CASES = {
    "small-business": ("380", "1800.00", "0.00", "1800.00"),
    "mixed-rates": ("380", "1820.00", "343.40", "2163.40"),
    "credit": ("381", "10.00", "1.90", "11.90"),
    "debit": ("383", "10.00", "1.90", "11.90"),
    "discount": ("380", "90.00", "17.10", "107.10"),
    "foreign": ("380", "100.00", "19.00", "119.00"),
    "advance": ("386", "100.00", "19.00", "0.00"),
    "final": ("380", "200.00", "38.00", "119.00"),
    "reverse": ("380", "100.00", "0.00", "100.00"),
    "intra": ("380", "100.00", "0.00", "100.00"),
    "export": ("380", "100.00", "0.00", "100.00"),
}


def require(condition, failure):
    if not condition:
        raise ValueError(failure)


def kosit(files, rejection=None):
    run = subprocess.run([
        "java", "-jar", "kosit.jar", "-s", "rules/scenarios.xml",
        "-r", "rules", "-o", ".", *files,
    ])
    for file in files:
        root = ET.parse(f"{file.stem}-report.xml")
        scenario = root.findtext("./{*}scenarioMatched/{*}scenario/{*}name", "")
        require(scenario.startswith("EN16931 XRechnung (UBL "), f"{file}: {scenario}")
        verdict = "reject" if rejection else "accept"
        require(root.find(f"./{{*}}assessment/{{*}}{verdict}") is not None, f"{file}: expected {verdict}")
        if rejection:
            require(root.find(f".//{{*}}message[@code='{rejection}']") is not None,
                    f"{file}: expected {rejection}")
    if not rejection:
        run.check_returncode()


def mustang(file, invalid=None, expected_error=None):
    print(f"Checking {file} (expected invalid {invalid} for {expected_error})" if invalid
          else f"Validating {file}", flush=True)
    run = subprocess.run([
        "java", "-jar", "mustang.jar", "--action", "validate", "--source", file,
    ], stdout=subprocess.PIPE)
    root = ET.fromstring(run.stdout)
    for part in (["pdf", "xml"] if file.suffix == ".pdf" else ["xml"]):
        expected = "invalid" if part == invalid else "valid"
        require(root.find(f"./{part}/summary[@status='{expected}']") is not None,
                f"{file}: expected {part} {expected}\n{run.stdout.decode()}")
    if invalid:
        require(expected_error in run.stdout.decode(), f"{file}: expected {expected_error}")
        return
    run.check_returncode()
    require(root.find("./summary[@status='valid']") is not None, file)
    require(root.findtext("./xml/info/profile") == "urn:cen.eu:en16931:2017", file)
    report = root.find("./pdf//validationReport[@isCompliant='true']")
    require(report is not None and report.get("profileName", "").startswith("PDF/A-3"),
            f"{file}: veraPDF did not confirm PDF/A-3")


def printed_total_matches(text, amount, symbol):
    totals = re.findall(r"(?m)^[ \t]*([-−]?\d+(?:\.\d{3})*,\d{2})[ \t]*([$€])[ \t]*$", text)
    if len(totals) != 1:
        return False
    value, printed_symbol = totals[0]
    normalized = value.replace("−", "-").replace(".", "").replace(",", ".")
    return printed_symbol == symbol and Decimal(normalized) == amount


def printed_number(text):
    heading = text.strip().partition("\n\n")[0]
    words = re.sub(r"-\s*\n\s*", "-", heading).split()
    return words[-1] if words else None


def compare(name, expected):
    pdf = Path(f"files/{name}.pdf")
    mustang(pdf)
    embedded = Path(f"{name}-cii.xml")
    subprocess.run(["pdfdetach", "-savefile", "factur-x.xml", "-o", embedded, pdf], check=True)
    cii = ET.parse(embedded)
    ubl = ET.parse(pdf.with_suffix(".xml"))
    document = cii.find("./{*}ExchangedDocument")
    totals = cii.find(".//{*}SpecifiedTradeSettlementHeaderMonetarySummation")
    require((
        document.findtext("{*}TypeCode"),
        totals.findtext("{*}TaxBasisTotalAmount"),
        totals.findtext("{*}TaxTotalAmount"),
        totals.findtext("{*}DuePayableAmount"),
    ) == expected, f"{name}: unexpected CII type, net, VAT or payable")
    require((
        ubl.findtext("{*}InvoiceTypeCode") or ubl.findtext("{*}CreditNoteTypeCode"),
        ubl.findtext("{*}LegalMonetaryTotal/{*}TaxExclusiveAmount"),
        ubl.findtext("{*}TaxTotal/{*}TaxAmount"),
        ubl.findtext("{*}LegalMonetaryTotal/{*}PayableAmount"),
    ) == expected, f"{name}: unexpected UBL type, net, VAT or payable")
    text = subprocess.check_output(["pdftotext", "-layout", pdf, "-"], text=True)
    compact = "".join(text.split())
    number = pdf.with_suffix(".number").read_text()
    require(number == document.findtext("{*}ID") == ubl.findtext("{*}ID") == printed_number(text),
            f"{name}: invoice number differs")
    currency, symbol = ("USD", "$") if name == "foreign" else ("EUR", "€")
    require(ubl.findtext("{*}DocumentCurrencyCode") == currency and
            cii.findtext(".//{*}InvoiceCurrencyCode") == currency,
            f"{name}: invoice currency differs")
    amount = Decimal(expected[-1])
    if expected[0] == "381":
        amount = -amount
    if name in ("advance", "final"):
        require(totals.findtext("{*}TotalPrepaidAmount") == "119.00" and
                ubl.findtext("{*}LegalMonetaryTotal/{*}PrepaidAmount") == "119.00",
                f"{name}: missing payment")
    if name == "advance":
        require("Zahlungseingang" in compact, "missing receipt date label")
        amount = Decimal("119.00")
    if name == "foreign":
        require(ubl.findtext("./{*}TaxTotal/{*}TaxAmount[@currencyID='EUR']") == "17.10"
                and "17,10€" in compact, "missing local tax")
        wrong_total = "\n".join(
            "999,00 $" if line.strip() == "119,00 $" else line for line in text.splitlines()
        )
        require(not printed_total_matches(wrong_total, amount, symbol), "conversion masks incorrect USD total")
    require(printed_total_matches(text, amount, symbol),
            f"{name}: printed amount differs from {amount} {currency}")


def controls():
    text = subprocess.check_output(["pdftotext", "-layout", "files/credit.pdf", "-"], text=True)
    number = Path("files/credit.number").read_text()
    heading, body = text.strip().split("\n\n", 1)
    wrong = f"{heading}9\n\n{body}\nRechnung {number}"
    require(printed_number(wrong) != number, "reference masks incorrect printed invoice number")
    print("Negative controls follow. Expect KoSIT rejection BR-DE-15.", flush=True)
    ubl = Path("files/mixed-rates.xml").read_bytes()
    missing = Path("missing-reference.xml")
    missing.write_bytes(re.sub(b"<cbc:BuyerReference>.*?</cbc:BuyerReference>", b"", ubl))
    kosit([missing], "BR-DE-15")
    cii = Path("mixed-rates-cii.xml").read_bytes()
    broken = Path("wrong-balance.xml")
    broken.write_bytes(cii.replace(b">2163.40</ram:DuePayableAmount>", b">9999.99</ram:DuePayableAmount>"))
    mustang(broken, "xml", "BR-CO-16")
    pdf = Path("files/mixed-rates.pdf").read_bytes()
    wrong_part = Path("wrong-part.pdf")
    wrong_part.write_bytes(pdf.replace(b"pdfaid:part>3<", b"pdfaid:part>2<"))
    mustang(wrong_part, "pdf", "Not a PDF/A-3")


if __name__ == "__main__":
    kosit([Path(f"files/{name}.xml") for name in CASES])
    for name, expected in CASES.items():
        compare(name, expected)
    controls()
    print("German invoice validation passed, including expected rejections.")
