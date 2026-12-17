package stats

import (
	"fmt"
	"strings"

	"github.com/lioilsources/Book2026/harvest/internal/locale"
)

// Chart is one generated SVG: its file name under assets/stats and its markup.
type Chart struct{ Name, SVG string }

// Render returns the chapter markdown in the locale's language and the bar charts it
// links to. Chart names carry the language so editions do not overwrite each other.
func Render(s *Stats, l *locale.Locale) (string, []Chart) {
	var b strings.Builder
	p := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	commits := func(n int) string { return l.N("commits", n) }
	suffix := ""
	if l.Code != "cs" {
		suffix = "-" + l.Code
	}
	chart := func(name string) string { return name + suffix + ".svg" }

	p("# %s {#sec-rok-v-cislech .unnumbered}\n\n", l.T("stats_title"))
	p("%s\n\n", l.T("stats_intro", "from", l.Date(s.Since), "to", l.Date(s.DataUntil)))
	p("::: {.diary data=\"rok\" from=\"%s\" to=\"%s\" commits=\"%s\" full=\"true\"}\n", s.Since, s.DataUntil, l.Num(s.Commits))
	p("%s\n:::\n\n", l.T("stats_diary"))

	p("## %s {.unnumbered}\n\n", l.T("stats_glance"))
	p("- %s\n", l.T("stats_commits", "commits", commits(s.Commits)))
	p("- %s\n", l.T("stats_projects", "projects", l.N("projects", s.Repos), "new", l.Num(s.NewRepos)))
	p("- %s\n", l.T("stats_days", "days", l.N("active_days", s.ActiveDays), "total", l.Num(s.Days)))
	p("- %s\n", l.T("stats_streak", "days", l.N("days", s.Streak.Days), "range", l.Range(s.Streak.From, s.Streak.To)))
	p("- %s\n", l.T("stats_break", "days", l.N("days", s.Break.Days), "range", l.Range(s.Break.From, s.Break.To)))
	p("- %s\n", l.T("stats_busiest", "date", l.Date(s.BusiestDay.Date), "commits", commits(s.BusiestDay.Commits), "repos", s.BusiestDay.Repos))
	p("- %s\n", l.T("stats_first", "date", l.Date(s.FirstCommit.Date), "repo", s.FirstCommit.Repo))
	p("- %s\n", l.T("stats_sweeps", "n", s.Sweeps, "commits", commits(s.SweepCommits)))
	p("- %s\n", l.T("stats_lines", "added", l.Num(s.Added), "deleted", l.Num(s.Deleted)))
	if s.FirstWord.Key != "" {
		p("- %s\n", l.T("stats_word", "word", s.FirstWord.Key, "n", l.Num(s.FirstWord.N)))
	}
	p("\n")

	var charts []Chart
	p("## %s {.unnumbered}\n\n", l.T("stats_months"))
	labels, values := []string{}, []int{}
	for _, m := range s.ByMonth {
		lb := l.MonthShort(m.Key)
		if m.Key[:4] != s.DataUntil[:4] {
			lb += " " + m.Key[2:4]
		}
		labels = append(labels, lb)
		values = append(values, m.N)
	}
	charts = append(charts, Chart{chart("months"), Bars(labels, values, l.Num)})
	p("![](../assets/stats/%s){width=100%% fig-alt=%q}\n\n", chart("months"), l.T("stats_months_alt"))
	if mx := maxCount(s.ByMonth); mx.Key != "" {
		p("%s\n\n", l.T("stats_months_max", "month", l.MonthOf(mx.Key), "year", mx.Key[:4], "n", l.Num(mx.N)))
	}

	p("## %s {.unnumbered}\n\n", l.T("stats_when"))
	hours := make([]string, 24)
	for i := range hours {
		if i%3 == 0 {
			hours[i] = fmt.Sprint(i)
		}
	}
	charts = append(charts, Chart{chart("hours"), Bars(hours, s.ByHour[:], l.Num)})
	p("%s\n\n![](../assets/stats/%s){width=100%% fig-alt=%q}\n\n", l.T("stats_hours_lead"), chart("hours"), l.T("stats_hours_alt"))
	night := 0
	for h := 0; h < 6; h++ {
		night += s.ByHour[h]
	}
	p("%s\n\n", l.T("stats_night", "commits", commits(night), "pct", pct(night, s.Commits)))
	charts = append(charts, Chart{chart("weekdays"), Bars(l.Weekdays, s.ByWeekday[:], l.Num)})
	p("%s\n\n![](../assets/stats/%s){width=100%% fig-alt=%q}\n\n", l.T("stats_week_lead"), chart("weekdays"), l.T("stats_week_alt"))
	p("%s\n\n", l.T("stats_weekend", "pct", pct(s.ByWeekday[5]+s.ByWeekday[6], s.Commits)))

	p("## %s {.unnumbered}\n\n", l.T("stats_claude"))
	p("%s\n", l.T("stats_claude_how"))
	p("%s\n", l.T("stats_claude_share", "commits", commits(s.WithClaude), "pct", pct(s.WithClaude, s.Commits)))
	p("%s\n\n", l.T("stats_claude_models", "models", l.N("models", s.ClaudeModels)))
	if len(s.ClaudeFamily) > 0 {
		p("%s\n|---|---:|\n", l.T("stats_family_head"))
		for _, f := range s.ClaudeFamily {
			p("| %s | %s |\n", f.Key, l.Num(f.N))
		}
		p("\n")
	}

	p("## %s {.unnumbered}\n\n", l.T("stats_top"))
	p("%s\n|---|---:|\n", l.T("stats_top_head"))
	for _, r := range s.TopRepos {
		p("| `%s` | %s |\n", r.Key, l.Num(r.N))
	}
	p("\n%s\n", l.T("stats_top_foot"))
	return b.String(), charts
}

// Bars draws a plain vertical bar chart: grey bars with a thin outline (e-ink safe).
// The canvas width is fixed, so 7 and 24 bars print with the same font size.
func Bars(labels []string, values []int, num func(int) string) string {
	const w, pad, h, top, foot = 320.0, 12.0, 120, 14, 16
	max := 1
	for _, v := range values {
		if v > max {
			max = v
		}
	}
	slot := (w - 2*pad) / float64(len(values))
	bw := slot * 0.75
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" class="stats-bars" viewBox="0 0 %.0f %d" font-family="sans-serif" font-size="9">`, w, top+h+foot)
	for i, v := range values {
		bh := v * h / max
		x := pad + float64(i)*slot + (slot-bw)/2
		fmt.Fprintf(&b, `<rect x="%.1f" y="%d" width="%.1f" height="%d" fill="#888" stroke="#333" stroke-width="0.6"><title>%s: %d</title></rect>`,
			x, top+h-bh, bw, bh, labels[i], v)
		if v == max {
			fmt.Fprintf(&b, `<text x="%.1f" y="%d" text-anchor="middle">%s</text>`, x+bw/2, top+h-bh-3, num(v))
		}
		if labels[i] != "" {
			fmt.Fprintf(&b, `<text x="%.1f" y="%d" text-anchor="middle">%s</text>`, x+bw/2, top+h+12, labels[i])
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func pct(a, b int) int {
	if b == 0 {
		return 0
	}
	return (a*100 + b/2) / b
}

func maxCount(cs []Count) Count {
	var m Count
	for _, c := range cs {
		if c.N > m.N {
			m = c
		}
	}
	return m
}
