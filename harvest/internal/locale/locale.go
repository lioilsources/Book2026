// Package locale holds the strings of the generated book parts (Atlas, Rok v číslech)
// per book language: catalogs/<code>.json, Czech first. Plural forms follow CLDR
// cardinal rules for the languages of Prompts/10-LOKALIZACE_PLAN.md.
package locale

import (
	"embed"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed catalogs/*.json
var catalogs embed.FS

// Locale is one catalog.
type Locale struct {
	Code        string              `json:"-"`
	Plural      string              `json:"plural"`    // rule: cs, pl, uk, one_other, one01_other (fr, pt-BR), other
	Thousands   string              `json:"thousands"` // digit group separator
	Months      []string            `json:"months"`
	MonthsGen   []string            `json:"months_gen"`
	MonthsShort []string            `json:"months_short"`
	Weekdays    []string            `json:"weekdays"`
	Msg         map[string]string   `json:"msg"`
	Forms       map[string][]string `json:"forms"` // plural forms, one per category of the rule
}

// Codes lists the available catalogs, Czech first.
func Codes() []string {
	es, _ := catalogs.ReadDir("catalogs")
	var out []string
	for _, e := range es {
		c := strings.TrimSuffix(e.Name(), ".json")
		if c != "cs" {
			out = append(out, c)
		}
	}
	sort.Strings(out)
	return append([]string{"cs"}, out...)
}

// Load reads a catalog and checks it against Czech: same message keys, same
// placeholders, 12 months and 7 weekdays.
func Load(code string) (*Locale, error) {
	b, err := catalogs.ReadFile("catalogs/" + code + ".json")
	if err != nil {
		return nil, fmt.Errorf("locale %s: no catalog: %w", code, err)
	}
	return Parse(code, b)
}

// Parse reads a catalog from JSON and, unless it is Czech, checks it against the
// embedded Czech catalog. Used for catalogs a translator has just produced.
func Parse(code string, b []byte) (*Locale, error) {
	l, err := parse(code, b)
	if err != nil || code == "cs" {
		return l, err
	}
	csb, err := catalogs.ReadFile("catalogs/cs.json")
	if err != nil {
		return nil, err
	}
	cs, err := parse("cs", csb)
	if err != nil {
		return nil, err
	}
	var problems []string
	for k, v := range cs.Msg {
		tv, ok := l.Msg[k]
		if !ok {
			problems = append(problems, "missing msg "+k)
			continue
		}
		if k == "date" || k == "date_no_year" {
			// Word order differs per language: any of the date parts may appear.
			for _, ph := range phRe.FindAllString(tv, -1) {
				if !dateParts[ph] {
					problems = append(problems, fmt.Sprintf("msg %s: unknown placeholder %s", k, ph))
				}
			}
			continue
		}
		if a, b := placeholders(v), placeholders(tv); a != b {
			problems = append(problems, fmt.Sprintf("msg %s placeholders %s, want %s", k, b, a))
		}
	}
	for k := range cs.Forms {
		fs, ok := l.Forms[k]
		if !ok {
			problems = append(problems, "missing forms "+k)
			continue
		}
		if len(fs) != categories(l.Plural) {
			problems = append(problems, fmt.Sprintf("forms %s: %d forms, rule %s needs %d", k, len(fs), l.Plural, categories(l.Plural)))
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return nil, fmt.Errorf("locale %s: %s", code, strings.Join(problems, "; "))
	}
	return l, nil
}

func parse(code string, b []byte) (*Locale, error) {
	l := &Locale{Code: code}
	if err := json.Unmarshal(b, l); err != nil {
		return nil, fmt.Errorf("locale %s: %w", code, err)
	}
	if len(l.Months) != 12 || len(l.MonthsGen) != 12 || len(l.MonthsShort) != 12 || len(l.Weekdays) != 7 {
		return nil, fmt.Errorf("locale %s: need 12 months (3 lists) and 7 weekdays", code)
	}
	if categories(l.Plural) == 0 {
		return nil, fmt.Errorf("locale %s: unknown plural rule %q", code, l.Plural)
	}
	return l, nil
}

var dateParts = map[string]bool{"{day}": true, "{month}": true, "{month_gen}": true, "{month_num}": true, "{year}": true}

var phRe = regexp.MustCompile(`\{[a-z_0-9]+\}`)

func placeholders(s string) string {
	ps := phRe.FindAllString(s, -1)
	sort.Strings(ps)
	return strings.Join(ps, ",")
}

func categories(rule string) int {
	switch rule {
	case "cs", "pl", "uk":
		return 3
	case "one_other", "one01_other":
		return 2
	case "other":
		return 1
	}
	return 0
}

// category returns the index into a forms list for n.
func category(rule string, n int) int {
	n10, n100 := n%10, n%100
	switch rule {
	case "cs":
		switch {
		case n == 1:
			return 0
		case n >= 2 && n <= 4:
			return 1
		}
		return 2
	case "pl":
		switch {
		case n == 1:
			return 0
		case n10 >= 2 && n10 <= 4 && (n100 < 12 || n100 > 14):
			return 1
		}
		return 2
	case "uk":
		switch {
		case n10 == 1 && n100 != 11:
			return 0
		case n10 >= 2 && n10 <= 4 && (n100 < 12 || n100 > 14):
			return 1
		}
		return 2
	case "one_other":
		if n == 1 {
			return 0
		}
		return 1
	case "one01_other":
		if n == 0 || n == 1 {
			return 0
		}
		return 1
	}
	return 0
}

// T formats message key with named arguments: T("x", "n", 3, "repo", "A").
func (l *Locale) T(key string, kv ...any) string {
	s, ok := l.Msg[key]
	if !ok {
		return "{" + key + "}"
	}
	return fill(s, kv...)
}

// N picks the plural form of key for n and fills {n} with the grouped number.
func (l *Locale) N(key string, n int, kv ...any) string {
	fs := l.Forms[key]
	if len(fs) == 0 {
		return "{" + key + "}"
	}
	i := category(l.Plural, n)
	if i >= len(fs) {
		i = len(fs) - 1
	}
	return fill(fs[i], append([]any{"n", l.Num(n)}, kv...)...)
}

func fill(s string, kv ...any) string {
	for i := 0; i+1 < len(kv); i += 2 {
		s = strings.ReplaceAll(s, "{"+fmt.Sprint(kv[i])+"}", fmt.Sprint(kv[i+1]))
	}
	return s
}

// Num groups digits: 7 186, 7,186 or 7.186.
func (l *Locale) Num(n int) string {
	if n < 0 {
		return "-" + l.Num(-n)
	}
	s := strconv.Itoa(n)
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	return strings.Join(parts, l.Thousands)
}

// Date renders YYYY-MM-DD with the catalog's "date" pattern.
func (l *Locale) Date(d string) string {
	t, err := time.Parse("2006-01-02", d)
	if err != nil {
		return d
	}
	return l.date("date", t)
}

func (l *Locale) date(key string, t time.Time) string {
	return l.T(key, "day", t.Day(), "month", l.Months[t.Month()-1], "month_gen", l.MonthsGen[t.Month()-1],
		"month_num", int(t.Month()), "year", t.Year())
}

// Range renders a span of days; the first date drops its year when both share one.
func (l *Locale) Range(from, to string) string {
	if from == to {
		return l.Date(from)
	}
	a, err1 := time.Parse("2006-01-02", from)
	b, err2 := time.Parse("2006-01-02", to)
	if err1 != nil || err2 != nil {
		return from + " – " + to
	}
	first := l.date("date", a)
	if a.Year() == b.Year() {
		first = l.date("date_no_year", a)
	}
	return l.T("range", "from", first, "to", l.date("date", b))
}

// Period renders the months of a project: "říjen–listopad 2026".
func (l *Locale) Period(first, last string) string {
	if len(first) < 7 || len(last) < 7 {
		return ""
	}
	m := func(d string) string {
		i, _ := strconv.Atoi(d[5:7])
		if i < 1 || i > 12 {
			return d[5:7]
		}
		return l.Months[i-1]
	}
	switch {
	case first[:7] == last[:7]:
		return l.T("period_month", "month", m(first), "year", first[:4])
	case first[:4] == last[:4]:
		return l.T("period_year", "m1", m(first), "m2", m(last), "year", first[:4])
	}
	return l.T("period_cross", "m1", m(first), "y1", first[:4], "m2", m(last), "y2", last[:4])
}

// MonthOf returns the nominative month name of "YYYY-MM".
func (l *Locale) MonthOf(ym string) string {
	i, _ := strconv.Atoi(ym[5:7])
	if i < 1 || i > 12 {
		return ym
	}
	return l.Months[i-1]
}

// MonthShort returns the abbreviated month of "YYYY-MM".
func (l *Locale) MonthShort(ym string) string {
	i, _ := strconv.Atoi(ym[5:7])
	if i < 1 || i > 12 {
		return ym
	}
	return l.MonthsShort[i-1]
}
