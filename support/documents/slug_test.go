package documents_test

import (
	"strings"
	"testing"

	"app/support/documents"
)

func TestLongCompanyNameDoesNotTruncateTheInvoiceNumber(t *testing.T) {
	t.Parallel()
	name := strings.Repeat("Ž", 41)
	want := strings.Repeat("z", 40) + "-FA-2026-17.pdf"
	if got := documents.PdfFileName("FA 2026/17", name, true); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
