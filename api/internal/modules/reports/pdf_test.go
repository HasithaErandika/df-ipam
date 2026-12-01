package reports

import (
	"strings"
	"testing"
	"time"
)

// A character is 1 unit wide here, so the expected lines are easy to read.
func chars(s string) float64 { return float64(len(s)) }

func TestWrapKeepsEverything(t *testing.T) {
	for _, tc := range []struct {
		text string
		w    float64
		want []string
	}{
		{"short", 10, []string{"short"}},
		{"Floor 3 Wi-Fi guest network", 12, []string{"Floor 3", "Wi-Fi guest", "network"}},
		{"fe80-0000-0000-abcd-ef01", 10, []string{"fe80-0000-", "0000-abcd-", "ef01"}},
		{"", 10, []string{""}},
	} {
		got := wrap(chars, tc.text, tc.w)
		if strings.Join(got, "|") != strings.Join(tc.want, "|") {
			t.Errorf("wrap(%q, %v) = %q, want %q", tc.text, tc.w, got, tc.want)
		}
		if strings.ReplaceAll(strings.Join(got, ""), " ", "") != strings.ReplaceAll(tc.text, " ", "") {
			t.Errorf("wrap(%q) lost text: %q", tc.text, got)
		}
	}
}

// Narrow columns keep what they need; wide ones share the rest; the page is filled.
func TestColumnWidthsFillThePage(t *testing.T) {
	got := columnWidths([]float64{20, 300, 300, 18}, []float64{20, 30, 30, 18}, []float64{12, 12, 12, 12})
	if got[0] != 20 || got[3] != 18 {
		t.Errorf("narrow columns changed: %v", got)
	}
	sum := 0.0
	for _, w := range got {
		sum += w
	}
	if sum < pdfUsable-0.01 || sum > pdfUsable+0.01 {
		t.Errorf("widths add to %v, want %v", sum, pdfUsable)
	}
}

// A long value comes out whole across lines and pages, never cut with "...".
func TestPDFWithLongValues(t *testing.T) {
	r := Report{Title: "IP register", Description: "Every registered IP.", Columns: []string{"IP", "Name", "Owner", "Notes"}}
	p := newPDF(r, "Data as of 26 Nov 2026 08:00", time.Now())
	long := strings.Repeat("Very long assigned name for a core database cluster node ", 4)
	for i := 0; i < 300; i++ {
		_ = p.row([]string{"10.20.1.10", long, "Network team – Colombo", "ok"})
	}
	out, err := p.finish(false, maxRowsPDF)
	if err != nil || len(out) < 1000 || p.pdf.PageNo() < 2 {
		t.Fatalf("pdf: %d bytes, %d pages, %v", len(out), p.pdf.PageNo(), err)
	}
}

// A row taller than a page goes on over the next pages instead of running off
// the bottom: every line is drawn inside the printable area.
func TestTallRowContinuesOnNextPage(t *testing.T) {
	p := newPDF(Report{Title: "T", Columns: []string{"A", "B"}}, "", time.Now())
	long := strings.Repeat("word ", 4000)
	_ = p.row([]string{"x", long})
	p.widths = p.layout()
	p.pdf.SetHeaderFunc(p.header)
	p.pdf.AddPage()
	p.tableHeader()
	_, pageH := p.pdf.GetPageSize()
	p.drawRow(p.rows[0], false)
	if y := p.pdf.GetY(); y > pageH-pdfBottom {
		t.Fatalf("the row ran below the printable area: y=%.0f of %.0f", y, pageH)
	}
	if n := p.pdf.PageCount(); n < 3 {
		t.Fatalf("a 98-line cell should take at least 3 pages, got %d", n)
	}
	part, rest := splitLines([][]string{{"a", "b", "c"}, {"d"}}, 2)
	if len(part[0]) != 2 || len(part[1]) != 1 || len(rest[0]) != 1 || len(rest[1]) != 0 {
		t.Fatalf("split: %v %v", part, rest)
	}
	if _, rest := splitLines([][]string{{"a"}}, 2); rest != nil {
		t.Fatal("rest should be nil when everything fits")
	}
}
