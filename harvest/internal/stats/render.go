package stats

import (
	"fmt"
	"strings"
	"time"
)

var monthsShort = []string{"led", "úno", "bře", "dub", "kvě", "čvn", "čvc", "srp", "zář", "říj", "lis", "pro"}
var monthsGen = []string{"ledna", "února", "března", "dubna", "května", "června", "července", "srpna", "září", "října", "listopadu", "prosince"}
var weekdays = []string{"Po", "Út", "St", "Čt", "Pá", "So", "Ne"}

// Chart is one generated SVG: its file name under assets/stats and its markup.
type Chart struct{ Name, SVG string }

// Render returns the chapter markdown and the bar charts it links to.
func Render(s *Stats) (string, []Chart) {
	var b strings.Builder
	p := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	p("# Rok v číslech {#sec-rok-v-cislech .unnumbered}\n\n")
	p("Čísla v téhle kapitole nikdo nepsal ručně.\n")
	p("Spočítal je program `bookharvest` z historie projektů.\n")
	p("Počítají se jen moje commity, od %s do %s.\n", Date(s.Since), Date(s.DataUntil))
	p("Hromadná úprava mnoha projektů najednou se počítá jako jedna událost.\n\n")

	p("::: {.diary data=\"rok\" from=\"%s\" to=\"%s\" commits=\"%d\" full=\"true\"}\n", s.Since, s.DataUntil, s.Commits)
	p("Každý čtvereček je jeden den.\nČím tmavší, tím víc commitů.\n:::\n\n")

	p("## Rok jedním pohledem {.unnumbered}\n\n")
	p("- **%s** za rok.\n", Commits(s.Commits))
	p("- **%d projektů** s aspoň jedním commitem, z toho %d nových.\n", s.Repos, s.NewRepos)
	p("- **%d dní** s aspoň jedním commitem z %d.\n", s.ActiveDays, s.Days)
	p("- Nejdelší série: **%s** v kuse, %s.\n", daysWord(s.Streak.Days), Range(s.Streak.From, s.Streak.To))
	p("- Nejdelší pauza: **%s**, %s.\n", daysWord(s.Break.Days), Range(s.Break.From, s.Break.To))
	p("- Nejrušnější den: **%s**, %s v %d projektech.\n", Date(s.BusiestDay.Date), Commits(s.BusiestDay.Commits), s.BusiestDay.Repos)
	p("- První commit roku: %s, projekt `%s`.\n", Date(s.FirstCommit.Date), s.FirstCommit.Repo)
	p("- Hromadné úpravy: **%d×**, dohromady %s.\n", s.Sweeps, Commits(s.SweepCommits))
	p("- Přidaných řádků %s, smazaných %s. Patří k nim i vygenerované soubory.\n", Thousands(s.Added), Thousands(s.Deleted))
	if s.FirstWord.Key != "" {
		p("- Nejčastější první slovo commitu: *%s* (%d×).\n", s.FirstWord.Key, s.FirstWord.N)
	}
	p("\n")

	var charts []Chart
	p("## Po měsících {.unnumbered}\n\n")
	labels, values := []string{}, []int{}
	for _, m := range s.ByMonth {
		l := monthLabel(m.Key)
		if m.Key[:4] != s.DataUntil[:4] {
			l += " " + m.Key[2:4]
		}
		labels = append(labels, l)
		values = append(values, m.N)
	}
	charts = append(charts, Chart{"months.svg", Bars(labels, values)})
	p("![](../assets/stats/months.svg){width=100%% fig-alt=\"Commity po měsících\"}\n\n")
	if mx := maxCount(s.ByMonth); mx.Key != "" {
		p("Nejvíc commitů má %s %s: %s.\n\n", monthsLong(mx.Key), mx.Key[:4], Thousands(mx.N))
	}

	p("## Kdy se pracovalo {.unnumbered}\n\n")
	hours := make([]string, 24)
	for i := range hours {
		hours[i] = ""
		if i%3 == 0 {
			hours[i] = fmt.Sprint(i)
		}
	}
	charts = append(charts, Chart{"hours.svg", Bars(hours, s.ByHour[:])})
	p("Commity podle hodiny dne:\n\n![](../assets/stats/hours.svg){width=100%% fig-alt=\"Commity podle hodiny dne\"}\n\n")
	night := 0
	for h := 0; h < 6; h++ {
		night += s.ByHour[h]
	}
	p("Mezi půlnocí a šestou ráno vzniklo %s, to je %d %% všech.\n", Commits(night), pct(night, s.Commits))
	charts = append(charts, Chart{"weekdays.svg", Bars(weekdays, s.ByWeekday[:])})
	p("\n")
	p("A podle dne v týdnu:\n\n![](../assets/stats/weekdays.svg){width=100%% fig-alt=\"Commity podle dne v týdnu\"}\n\n")
	weekend := s.ByWeekday[5] + s.ByWeekday[6]
	p("O víkendu vzniklo %d %% commitů.\n\n", pct(weekend, s.Commits))

	p("## Spoluautor Claude {.unnumbered}\n\n")
	p("Když commit napíše Claude, podepíše se do něj jako spoluautor.\n")
	p("Takový podpis má **%s**, to je %d %% všech.\n", Commits(s.WithClaude), pct(s.WithClaude, s.Commits))
	p("Během roku se v podpisech vystřídalo %s.\n\n", modelsWord(s.ClaudeModels))
	if len(s.ClaudeFamily) > 0 {
		p("| Rodina modelů | Podpisů |\n|---|---:|\n")
		for _, f := range s.ClaudeFamily {
			p("| %s | %s |\n", f.Key, Thousands(f.N))
		}
		p("\n")
	}

	p("## Nejvíc commitů {.unnumbered}\n\n")
	p("| Projekt | Commitů |\n|---|---:|\n")
	for _, r := range s.TopRepos {
		p("| `%s` | %s |\n", r.Key, Thousands(r.N))
	}
	p("\nVšechny projekty najdeš v Atlasu na konci knihy.\n")
	return b.String(), charts
}

// Bars draws a plain vertical bar chart: grey bars with a thin outline (e-ink safe).
// The canvas width is fixed, so 7 and 24 bars print with the same font size.
func Bars(labels []string, values []int) string {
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
			fmt.Fprintf(&b, `<text x="%.1f" y="%d" text-anchor="middle">%s</text>`, x+bw/2, top+h-bh-3, Thousands(v))
		}
		if labels[i] != "" {
			fmt.Fprintf(&b, `<text x="%.1f" y="%d" text-anchor="middle">%s</text>`, x+bw/2, top+h+12, labels[i])
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// Date renders 2026-04-05 as "5. dubna 2026".
func Date(d string) string {
	t, err := time.Parse("2006-01-02", d)
	if err != nil {
		return d
	}
	return fmt.Sprintf("%d. %s %d", t.Day(), monthsGen[t.Month()-1], t.Year())
}

// Range renders a span of days, short when both ends share a year.
func Range(from, to string) string {
	if from == to {
		return Date(from)
	}
	a, b := Date(from), Date(to)
	if from[:4] == to[:4] {
		a = strings.TrimSuffix(a, " "+from[:4])
	}
	return "od " + a + " do " + b
}

// Commits renders the Czech plural: 1 commit, 2–4 commity, 5+ commitů.
func Commits(n int) string {
	switch {
	case n == 1:
		return "1 commit"
	case n >= 2 && n <= 4:
		return fmt.Sprintf("%d commity", n)
	default:
		return Thousands(n) + " commitů"
	}
}

func daysWord(n int) string {
	switch {
	case n == 1:
		return "1 den"
	case n >= 2 && n <= 4:
		return fmt.Sprintf("%d dny", n)
	default:
		return fmt.Sprintf("%d dní", n)
	}
}

func modelsWord(n int) string {
	switch {
	case n == 1:
		return "1 model"
	case n >= 2 && n <= 4:
		return fmt.Sprintf("%d různé modely", n)
	default:
		return fmt.Sprintf("%d různých modelů", n)
	}
}

// Thousands groups digits Czech style with a no-break space: 7 186.
func Thousands(n int) string {
	s := fmt.Sprint(n)
	if n < 0 {
		return "-" + Thousands(-n)
	}
	var out []string
	for len(s) > 3 {
		out = append([]string{s[len(s)-3:]}, out...)
		s = s[:len(s)-3]
	}
	out = append([]string{s}, out...)
	return strings.Join(out, " ")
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

func monthLabel(ym string) string {
	var m int
	fmt.Sscanf(ym[5:], "%d", &m)
	if m < 1 || m > 12 {
		return ym
	}
	return monthsShort[m-1]
}

var monthsNom = []string{"leden", "únor", "březen", "duben", "květen", "červen", "červenec", "srpen", "září", "říjen", "listopad", "prosinec"}

func monthsLong(ym string) string {
	var m int
	fmt.Sscanf(ym[5:], "%d", &m)
	if m < 1 || m > 12 {
		return ym
	}
	return monthsNom[m-1]
}
