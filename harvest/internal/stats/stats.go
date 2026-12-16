// Package stats builds the "Rok v číslech" appendix (KNIHA_PLAN C6).
// Collect reads the local raw commit logs once and writes the committed
// aggregate data/stats.json; Render turns that file into the chapter, so the
// book builds without raw data and the model never writes a number.
package stats

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Stats is data/stats.json. Only aggregates: no subjects, no author names.
type Stats struct {
	Since        string  `json:"since"`
	Until        string  `json:"until"`
	DataUntil    string  `json:"data_until"` // last day with an own commit
	Commits      int     `json:"commits"`    // own commits outside sweeps
	Sweeps       int     `json:"sweeps"`     // sweeps counted as one event each
	SweepCommits int     `json:"sweep_commits"`
	Repos        int     `json:"repos"` // repos with an own commit in the window
	NewRepos     int     `json:"new_repos"`
	ActiveDays   int     `json:"active_days"`
	Days         int     `json:"days"` // days from Since to DataUntil
	Streak       Span    `json:"streak"`
	Break        Span    `json:"break"`
	BusiestDay   Day     `json:"busiest_day"`
	ByMonth      []Count `json:"by_month"`   // "2026-04": n
	ByWeekday    [7]int  `json:"by_weekday"` // Mon..Sun
	ByHour       [24]int `json:"by_hour"`    // Europe/Prague
	Added        int     `json:"added"`
	Deleted      int     `json:"deleted"`
	WithClaude   int     `json:"with_claude"` // commits with a Claude co-author trailer
	ClaudeModels int     `json:"claude_models"`
	ClaudeFamily []Count `json:"claude_family"` // Opus, Sonnet, Fable, Haiku
	TopRepos     []Count `json:"top_repos"`
	FirstCommit  Day     `json:"first_commit"`
	FirstWord    Count   `json:"first_word"` // most common first word of a subject
	DiaryDays    []Count `json:"-"`          // written to book/diary/rok.csv
}

// Span is a run of days.
type Span struct {
	Days int    `json:"days"`
	From string `json:"from"`
	To   string `json:"to"`
}

// Day is a date with a count and the repos touched that day.
type Day struct {
	Date    string `json:"date"`
	Commits int    `json:"commits"`
	Repos   int    `json:"repos"`
	Repo    string `json:"repo,omitempty"`
}

// Count is a labelled number.
type Count struct {
	Key string `json:"key"`
	N   int    `json:"n"`
}

type commit struct {
	SHA       string   `json:"sha"`
	Date      string   `json:"date"`
	Who       string   `json:"who"`
	Subject   string   `json:"subject"`
	Add       int      `json:"add"`
	Del       int      `json:"del"`
	Coauthors []string `json:"coauthors"`
}

// Paths of Collect's inputs.
type Paths struct{ Raw, Repos, Sweeps string }

func DefaultPaths() Paths {
	return Paths{Raw: "data/raw", Repos: "data/repos.json", Sweeps: "data/sweeps.json"}
}

// Collect aggregates own commits of the published repos in [since, until].
func Collect(p Paths, since, until time.Time) (*Stats, error) {
	loc, err := time.LoadLocation("Europe/Prague")
	if err != nil {
		return nil, err
	}
	var repos []struct {
		Name      string `json:"name"`
		CreatedAt string `json:"created_at"`
	}
	if err := readJSON(p.Repos, &repos); err != nil {
		return nil, err
	}
	var sweeps []struct {
		Members []struct{ Repo, SHA string } `json:"members"`
	}
	if err := readJSON(p.Sweeps, &sweeps); err != nil {
		return nil, err
	}
	inSweep := map[string]bool{}
	sweepCommits := 0
	for _, s := range sweeps {
		for _, m := range s.Members {
			inSweep[m.Repo+"@"+m.SHA] = true
			sweepCommits++
		}
	}
	end := until.AddDate(0, 0, 1)
	st := &Stats{Since: since.Format("2006-01-02"), Until: until.Format("2006-01-02"), Sweeps: len(sweeps), SweepCommits: sweepCommits}
	perDay := map[string]int{}
	dayRepos := map[string]map[string]bool{}
	perRepo := map[string]int{}
	month := map[string]int{}
	models := map[string]bool{}
	family := map[string]int{}
	words := map[string]int{}
	firstTS, firstDay := "", Day{}
	for _, r := range repos {
		if t, err := time.Parse(time.RFC3339, r.CreatedAt); err == nil && !t.Before(since) && t.Before(end) {
			st.NewRepos++
		}
		f, err := os.Open(filepath.Join(p.Raw, r.Name, "commits.jsonl"))
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<24)
		for sc.Scan() {
			var c commit
			if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
				f.Close()
				return nil, fmt.Errorf("%s: %w", r.Name, err)
			}
			t, err := time.Parse(time.RFC3339, c.Date)
			if err != nil || c.Who != "own" || t.Before(since) || !t.Before(end) || inSweep[r.Name+"@"+c.SHA] {
				continue
			}
			t = t.In(loc)
			d := t.Format("2006-01-02")
			st.Commits++
			perDay[d]++
			if dayRepos[d] == nil {
				dayRepos[d] = map[string]bool{}
			}
			dayRepos[d][r.Name] = true
			perRepo[r.Name]++
			month[d[:7]]++
			st.ByWeekday[(int(t.Weekday())+6)%7]++
			st.ByHour[t.Hour()]++
			st.Added += c.Add
			st.Deleted += c.Del
			claude := false
			for _, a := range c.Coauthors {
				if !strings.HasPrefix(a, "Claude") {
					continue // other co-authors are never stored, not even counted by name
				}
				claude = true
				models[a] = true
				for _, fam := range []string{"Opus", "Sonnet", "Fable", "Haiku"} {
					if strings.Contains(a, fam) {
						family[fam]++
					}
				}
			}
			if claude {
				st.WithClaude++
			}
			if w := firstWord(c.Subject); w != "" {
				words[w]++
			}
			if ts := t.UTC().Format(time.RFC3339); firstTS == "" || ts < firstTS {
				firstTS, firstDay = ts, Day{Date: d, Repo: r.Name}
			}
		}
		f.Close()
		if err := sc.Err(); err != nil {
			return nil, err
		}
	}
	if st.Commits == 0 {
		return nil, fmt.Errorf("stats: no own commits in %s", p.Raw)
	}
	st.FirstCommit = firstDay
	st.Repos = len(perRepo)
	st.ClaudeModels = len(models)
	st.TopRepos = top(perRepo, 5)
	st.ClaudeFamily = top(family, 4)
	if w := top(words, 1); len(w) == 1 {
		st.FirstWord = w[0]
	}
	for _, k := range sortedKeys(month) {
		st.ByMonth = append(st.ByMonth, Count{k, month[k]})
	}
	days := sortedKeys(perDay)
	st.DataUntil = days[len(days)-1]
	st.ActiveDays = len(days)
	st.Days = dayDiff(st.Since, st.DataUntil) + 1
	for _, d := range days {
		st.DiaryDays = append(st.DiaryDays, Count{d, perDay[d]})
		if perDay[d] > st.BusiestDay.Commits {
			st.BusiestDay = Day{Date: d, Commits: perDay[d], Repos: len(dayRepos[d])}
		}
	}
	st.Streak, st.Break = runs(days, st.Since, st.DataUntil)
	return st, nil
}

func firstWord(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, " :("); i > 0 {
		s = s[:i]
	}
	s = strings.ToLower(s)
	if s == "" || s == "merge" || strings.ContainsAny(s, "/#@") { // merges say nothing about the work
		return ""
	}
	return s
}

// runs finds the longest run of active days and the longest gap between them.
func runs(days []string, since, until string) (streak, gap Span) {
	active := map[string]bool{}
	for _, d := range days {
		active[d] = true
	}
	start, _ := time.Parse("2006-01-02", since)
	stop, _ := time.Parse("2006-01-02", until)
	var cur Span
	var curGap Span
	for t := start; !t.After(stop); t = t.AddDate(0, 0, 1) {
		d := t.Format("2006-01-02")
		if active[d] {
			if cur.Days == 0 {
				cur.From = d
			}
			cur.Days++
			cur.To = d
			if cur.Days > streak.Days {
				streak = cur
			}
			curGap = Span{}
			continue
		}
		cur = Span{}
		if curGap.Days == 0 {
			curGap.From = d
		}
		curGap.Days++
		curGap.To = d
		if curGap.Days > gap.Days {
			gap = curGap
		}
	}
	return streak, gap
}

func dayDiff(a, b string) int {
	ta, _ := time.Parse("2006-01-02", a)
	tb, _ := time.Parse("2006-01-02", b)
	return int(tb.Sub(ta).Hours() / 24)
}

func top(m map[string]int, n int) []Count {
	out := make([]Count, 0, len(m))
	for k, v := range m {
		out = append(out, Count{k, v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].N != out[j].N {
			return out[i].N > out[j].N
		}
		return out[i].Key < out[j].Key
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}

func sortedKeys(m map[string]int) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// Write saves stats.json and the year diary csv (date,count).
func (s *Stats) Write(jsonPath, diaryCSV string) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(jsonPath, append(b, '\n'), 0o644); err != nil {
		return err
	}
	var w strings.Builder
	w.WriteString("date,count\n")
	for _, d := range s.DiaryDays {
		fmt.Fprintf(&w, "%s,%d\n", d.Key, d.N)
	}
	return os.WriteFile(diaryCSV, []byte(w.String()), 0o644)
}

// Load reads stats.json for Render.
func Load(path string) (*Stats, error) {
	s := &Stats{}
	return s, readJSON(path, s)
}
