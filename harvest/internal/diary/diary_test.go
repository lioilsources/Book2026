package diary

import (
	"strings"
	"testing"
	"time"
)

func TestLevel(t *testing.T) {
	cases := []struct{ n, max, want int }{{0, 10, 0}, {1, 10, 1}, {10, 10, 4}, {5, 10, 2}, {3, 0, 0}}
	for _, c := range cases {
		if got := level(c.n, c.max); got != c.want {
			t.Errorf("level(%d,%d)=%d want %d", c.n, c.max, got, c.want)
		}
	}
}

func TestSVGCellsAndTitles(t *testing.T) {
	d := func(s string, n int) Day { t, _ := time.Parse("2006-01-02", s); return Day{t, n} }
	days := []Day{d("2025-12-24", 3), d("2025-12-26", 7), d("2026-01-02", 1)}
	svg := SVG(days)
	if got := strings.Count(svg, "<rect"); got != 10 {
		t.Fatalf("want 10 day cells, got %d", got)
	}
	if !strings.Contains(svg, "<title>2025-12-26: 7</title>") {
		t.Fatal("missing tooltip title")
	}
	if Total(days) != 11 {
		t.Fatal("total")
	}
}
