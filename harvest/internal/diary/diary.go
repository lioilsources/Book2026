// Package diary renders the chapter "Deník" heatmap strip (KNIHA_PLAN §4.3, §5.2).
// Input is a CSV of date,count; output is an SVG that reads in grayscale (e-ink, B/W print).
package diary

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

// Day is one cell of the strip.
type Day struct {
	Date  time.Time
	Count int
}

// ReadCSV reads "date,count" rows (header optional, ISO dates).
func ReadCSV(path string) ([]Day, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comment = '#'
	var out []Day
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if len(rec) < 2 {
			continue
		}
		d, err := time.Parse("2006-01-02", strings.TrimSpace(rec[0]))
		if err != nil {
			continue // header or junk row
		}
		n, err := strconv.Atoi(strings.TrimSpace(rec[1]))
		if err != nil {
			return nil, fmt.Errorf("%s: bad count %q: %w", path, rec[1], err)
		}
		out = append(out, Day{Date: d, Count: n})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s: no rows", path)
	}
	return out, nil
}

// Fills go from empty to dark; each step differs in luminance so grayscale keeps the levels.
var fills = []string{"#f2f2f2", "#c6dbef", "#6baed6", "#2171b5", "#08306b"}

func level(n, max int) int {
	if n <= 0 || max <= 0 {
		return 0
	}
	l := 1 + (n*4-1)/max // 1..4
	if l > 4 {
		l = 4
	}
	return l
}

// SVG lays days out GitHub-style: columns are ISO weeks (Mon first), rows are weekdays.
// Every cell carries a <title> so the web edition gets hover tooltips for free.
func SVG(days []Day) string {
	const cell, gap = 10, 2
	start := days[0].Date
	end := days[len(days)-1].Date
	counts := map[string]int{}
	max := 0
	for _, d := range days {
		if d.Date.Before(start) {
			start = d.Date
		}
		if d.Date.After(end) {
			end = d.Date
		}
		counts[d.Date.Format("2006-01-02")] += d.Count
	}
	for _, n := range counts {
		if n > max {
			max = n
		}
	}
	wd := func(t time.Time) int { return (int(t.Weekday()) + 6) % 7 } // Mon=0
	first := start.AddDate(0, 0, -wd(start))
	weeks := int(end.Sub(first).Hours()/24)/7 + 1
	w := weeks*(cell+gap) - gap
	h := 7*(cell+gap) - gap
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" class="diary-strip" viewBox="0 0 %d %d" width="%d" height="%d">`, w, h, w*2, h*2)
	for t := start; !t.After(end); t = t.AddDate(0, 0, 1) {
		key := t.Format("2006-01-02")
		n := counts[key]
		col := int(t.Sub(first).Hours()/24) / 7
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="2" fill="%s" stroke="#999" stroke-width="0.3"><title>%s: %d</title></rect>`,
			col*(cell+gap), wd(t)*(cell+gap), cell, cell, fills[level(n, max)], key, n)
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// Total sums counts, for the "počet commitů" line of the Deník block.
func Total(days []Day) int {
	t := 0
	for _, d := range days {
		t += d.Count
	}
	return t
}
