package xinvoice_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"

	"app/support/tax/countries/de/xinvoice"
)

func TestCompressedInvoiceCanBeLargerThanItsPDF(t *testing.T) {
	t.Parallel()
	pdf, err := os.ReadFile("testdata/zugferd.pdf")
	if err != nil {
		t.Fatal(err)
	}
	var plain bytes.Buffer
	if err := api.RemoveAttachments(t.Context(), bytes.NewReader(pdf), &plain, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got, ok := xinvoice.Read(plain.Bytes()); ok || got != nil {
		t.Fatalf("imported a PDF stripped of its invoice: %+v", got)
	}
	xml, err := write(t, xinvoice.FormatZUGFeRD, invoice)
	if err != nil {
		t.Fatal(err)
	}
	attach := func(name, xml string) []byte {
		t.Helper()
		var hybrid bytes.Buffer
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte(xml), 0600); err != nil {
			t.Fatal(err)
		}
		if err := api.AddAttachments(t.Context(), bytes.NewReader(plain.Bytes()), &hybrid, []string{path}, false, nil); err != nil {
			t.Fatal(err)
		}
		return hybrid.Bytes()
	}
	xml = strings.Replace(xml, "</rsm:CrossIndustryInvoice>", strings.Repeat(" ", 128<<10)+"</rsm:CrossIndustryInvoice>", 1)
	if got, ok := xinvoice.Read(attach("supporting.xml", xml)); ok || got != nil {
		t.Fatalf("imported unrelated attachment: %+v", got)
	}
	hybrid := attach("factur-x.xml", xml)
	if len(xml) <= len(hybrid) {
		t.Fatalf("expected compressed attachment, XML %d, PDF %d", len(xml), len(hybrid))
	}
	got, ok := xinvoice.Read(hybrid)
	if !ok || got.Total == nil || got.Total.String() != "2142.00" {
		t.Fatalf("lost compressed invoice: %+v", got)
	}

	oversized := attach("factur-x.xml", xml+strings.Repeat(" ", (16<<20)+1-len(xml)))
	if got, ok := xinvoice.Read(oversized); ok || got != nil {
		t.Fatalf("imported oversized XML: %+v", got)
	}
}
