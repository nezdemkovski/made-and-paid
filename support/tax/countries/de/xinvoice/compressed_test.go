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
	var plain, hybrid bytes.Buffer
	if err := api.RemoveAttachments(t.Context(), bytes.NewReader(pdf), &plain, nil, nil); err != nil {
		t.Fatal(err)
	}
	xml, err := write(t, xinvoice.FormatZUGFeRD, invoice)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "factur-x.xml")
	xml = strings.Replace(xml, "</rsm:CrossIndustryInvoice>", strings.Repeat(" ", 128<<10)+"</rsm:CrossIndustryInvoice>", 1)
	if err := os.WriteFile(path, []byte(xml), 0600); err != nil {
		t.Fatal(err)
	}
	if err := api.AddAttachments(t.Context(), bytes.NewReader(plain.Bytes()), &hybrid, []string{path}, false, nil); err != nil {
		t.Fatal(err)
	}
	if len(xml) <= hybrid.Len() {
		t.Fatalf("expected compressed attachment, XML %d, PDF %d", len(xml), hybrid.Len())
	}
	got, ok := xinvoice.Read(hybrid.Bytes())
	if !ok || got.Total == nil || got.Total.String() != "2142.00" {
		t.Fatalf("lost compressed invoice: %+v", got)
	}
}
