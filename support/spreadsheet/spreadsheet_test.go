package spreadsheet

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestCsvIsForCzechExcel(t *testing.T) {
	got := string(CSV([][]Cell{Texts("Číslo", "Celkem"), {Text(`Faktura; "A"`), Number("1500.50")}}, DecimalComma))
	want := "\ufeffČíslo;Celkem\r\n\"Faktura; \"\"A\"\"\";1500,50\r\n"
	if got != want {
		t.Fatalf("got %q", got)
	}
}

func TestXlsxHasASheetPerTabWithNumbersAsNumbers(t *testing.T) {
	data, err := XLSX(
		Sheet{Name: "Doklady", Rows: [][]Cell{Texts("Číslo", "Částka"), {Text("A & B"), Number("12.30"), Number("0.307"), Number("123")}, {}}},
		Sheet{Name: "Přiznání k DPH: řádky a jejich velmi dlouhý název", Rows: [][]Cell{Texts("Řádek")}, Widths: []float64{8}},
	)
	if err != nil {
		t.Fatal(err)
	}
	files := unzip(t, data)
	if !strings.Contains(files["xl/workbook.xml"], `<sheet name="Doklady" sheetId="1" r:id="rId1"/><sheet name="Přiznání k DPH řádky a jejich v" sheetId="2" r:id="rId2"/>`) {
		t.Fatalf("workbook %s", files["xl/workbook.xml"])
	}
	sheet := files["xl/worksheets/sheet1.xml"]
	for _, want := range []string{
		`<c r="A2" t="inlineStr" s="0"><is><t xml:space="preserve">A &amp; B</t></is></c>`,
		`<c r="B2" s="2"><v>12.30</v></c>`,
		`<c r="C2" s="0"><v>0.307</v></c>`,
		`<c r="D2" s="0"><v>123</v></c>`,
		`<c r="B1" t="inlineStr" s="1">`,
	} {
		if !strings.Contains(sheet, want) {
			t.Fatalf("sheet lacks %s: %s", want, sheet)
		}
	}
	if !strings.Contains(files["xl/worksheets/sheet2.xml"], `<col min="1" max="1" width="8" customWidth="1"/>`) {
		t.Fatal("the second sheet has no widths")
	}
}

func TestColumnsGoPastZ(t *testing.T) {
	for i, want := range map[int]string{0: "A", 25: "Z", 26: "AA", 27: "AB", 701: "ZZ", 702: "AAA"} {
		if got := column(i); got != want {
			t.Errorf("column(%d) = %s, want %s", i, got, want)
		}
	}
}

func unzip(t *testing.T, data []byte) map[string]string {
	t.Helper()
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		out[f.Name] = string(b)
	}
	return out
}

func TestCsvRecordsAreKeyedByTheLowercasedHeader(t *testing.T) {
	keys, records, err := ReadCSV("\ufeffName;City\n\"Alfa; a.s.\";Brno\n;;\n Beta ;\n", ';')
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(keys, ",") != "name,city" || len(records) != 2 || records[0]["name"] != "Alfa; a.s." || records[1]["name"] != "Beta" || records[1]["city"] != "" {
		t.Fatalf("%v %v", keys, records)
	}
	if got := string(PlainCSV([][]string{{"name", "city"}, {"Export, s.r.o.", "Praha"}})); got != "name,city\n\"Export, s.r.o.\",Praha\n" {
		t.Fatalf("%q", got)
	}
}
