package harvest

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// SelfRepo is this book's own repo; it describes the rules, so D4 heuristics do not apply.
const SelfRepo = "Book2026"

// RepoData is everything extract wrote for one repo.
type RepoData struct {
	Repo       Repo
	Commits    []Commit // newest first
	Signals    []Signal
	Milestones Milestones
	Docs       []DocInfo
}

func LoadRepoData(c Config, r Repo) (*RepoData, error) {
	dir := c.RawDir(r.Name)
	d := &RepoData{Repo: r}
	var err error
	if d.Commits, err = ReadCommits(filepath.Join(dir, "commits.jsonl")); err != nil {
		return nil, err
	}
	if err := readJSON(filepath.Join(dir, "signals.json"), &d.Signals); err != nil {
		return nil, err
	}
	if err := readJSON(filepath.Join(dir, "milestones.json"), &d.Milestones); err != nil {
		return nil, err
	}
	if err := readJSON(filepath.Join(dir, "docs.json"), &d.Docs); err != nil {
		return nil, err
	}
	return d, nil
}

// LoadAll loads every extracted repo, skipping (and logging) those without data.
func LoadAll(c Config) ([]*RepoData, error) {
	repos, err := LoadRepos(c)
	if err != nil {
		return nil, err
	}
	var out []*RepoData
	for _, r := range repos {
		d, err := LoadRepoData(c, r)
		if err != nil {
			slog.Warn("no extract data", "repo", r.Name, "err", err)
			continue
		}
		out = append(out, d)
	}
	return out, nil
}

type SweepCommit struct {
	Repo string `json:"repo"`
	SHA  string `json:"sha"`
}

type Sweep struct {
	Hour     string        `json:"hour"` // UTC, truncated
	Repos    int           `json:"repos"`
	Commits  int           `json:"commits"`
	Subjects []string      `json:"subjects"` // distinct, at most 5
	Members  []SweepCommit `json:"members"`
}

// IsOwn: commits by Ol1n or his agents (older extracts without the field count as own).
func IsOwn(cm Commit) bool { return cm.Who == "own" || cm.Who == "" }

// SweepMinRepos: commits in the same hour across this many repos are one mass edit (§1).
const SweepMinRepos = 8

// DetectSweeps groups in-window commits by UTC hour across repos.
func DetectSweeps(c Config, all []*RepoData) ([]Sweep, map[string]bool) {
	type bucket struct {
		repos   map[string]bool
		members []SweepCommit
		subj    map[string]int
	}
	hours := map[string]*bucket{}
	for _, d := range all {
		for _, cm := range d.Commits {
			t, err := time.Parse(time.RFC3339, cm.Date)
			if err != nil || !c.InRange(t) || !IsOwn(cm) {
				continue
			}
			h := t.UTC().Truncate(time.Hour).Format("2006-01-02T15Z")
			b := hours[h]
			if b == nil {
				b = &bucket{repos: map[string]bool{}, subj: map[string]int{}}
				hours[h] = b
			}
			b.repos[d.Repo.Name] = true
			b.members = append(b.members, SweepCommit{d.Repo.Name, cm.SHA})
			b.subj[cm.Subject]++
		}
	}
	var out []Sweep
	in := map[string]bool{}
	for h, b := range hours {
		if len(b.repos) < SweepMinRepos {
			continue
		}
		s := Sweep{Hour: h, Repos: len(b.repos), Commits: len(b.members), Members: b.members}
		subs := make([]string, 0, len(b.subj))
		for k := range b.subj {
			subs = append(subs, k)
		}
		sort.Slice(subs, func(i, j int) bool {
			return b.subj[subs[i]] > b.subj[subs[j]] || (b.subj[subs[i]] == b.subj[subs[j]] && subs[i] < subs[j])
		})
		if len(subs) > 5 {
			subs = subs[:5]
		}
		s.Subjects = subs
		for _, m := range b.members {
			in[m.Repo+"@"+m.SHA] = true
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Hour < out[j].Hour })
	return out, in
}

type WeekRepo struct {
	Repo    string `json:"repo"`
	Commits int    `json:"commits"`
}

type WeekTech struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Repo  string `json:"repo"`
	Date  string `json:"date"`
}

type WeekSubject struct {
	Repo    string `json:"repo"`
	Date    string `json:"date"`
	SHA     string `json:"sha"`
	Subject string `json:"subject"`
}

type Week struct {
	Week         string        `json:"week"`
	From         string        `json:"from"`
	To           string        `json:"to"`
	Commits      int           `json:"commits"`       // without sweep commits
	SweepCommits int           `json:"sweep_commits"` // counted once per sweep below
	Sweeps       []string      `json:"sweeps,omitempty"`
	ActiveRepos  []WeekRepo    `json:"active_repos"`
	NewRepos     []string      `json:"new_repos,omitempty"`
	FirstTech    []WeekTech    `json:"first_tech,omitempty"`
	TopSubjects  []WeekSubject `json:"top_subjects"`
}

func isoWeek(t time.Time) (string, time.Time) {
	y, w := t.ISOWeek()
	wd := (int(t.Weekday()) + 6) % 7
	mon := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -wd)
	return fmt.Sprintf("%d-W%02d", y, w), mon
}

var trivialSubject = regexp.MustCompile(`(?i)^(merge |wip\b|update readme|initial commit$|\.$)`)

// FirstSeenGlobal returns the earliest first_seen per detector across all repos.
func FirstSeenGlobal(all []*RepoData) []WeekTech {
	best := map[string]WeekTech{}
	for _, d := range all {
		for _, s := range d.Signals {
			if s.FirstSeen == "" {
				continue
			}
			cur, ok := best[s.ID]
			if !ok || s.FirstSeen < cur.Date {
				best[s.ID] = WeekTech{ID: s.ID, Label: s.Label, Repo: d.Repo.Name, Date: s.FirstSeen}
			}
		}
	}
	out := make([]WeekTech, 0, len(best))
	for _, v := range best {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out
}

// Global runs step 4.
func Global(c Config) error {
	all, err := LoadAll(c)
	if err != nil {
		return err
	}
	sweeps, inSweep := DetectSweeps(c, all)
	if err := writeJSON(filepath.Join(c.DataDir, "sweeps.json"), sweeps); err != nil {
		return err
	}

	// timeline.csv: date,repo,commits,sweep_commits
	type key struct{ day, repo string }
	tl := map[key][2]int{}
	weeks := map[string]*Week{}
	weekRepo := map[string]map[string]int{}
	weekSubj := map[string]map[string][]WeekSubject{}
	for _, d := range all {
		for _, cm := range d.Commits {
			t, err := time.Parse(time.RFC3339, cm.Date)
			if err != nil || !c.InRange(t) || !IsOwn(cm) {
				continue
			}
			sw := inSweep[d.Repo.Name+"@"+cm.SHA]
			k := key{cm.Date[:10], d.Repo.Name}
			v := tl[k]
			if sw {
				v[1]++
			} else {
				v[0]++
			}
			tl[k] = v
			wk, mon := isoWeek(t)
			w := weeks[wk]
			if w == nil {
				w = &Week{Week: wk, From: mon.Format("2006-01-02"), To: mon.AddDate(0, 0, 6).Format("2006-01-02")}
				weeks[wk] = w
				weekRepo[wk] = map[string]int{}
				weekSubj[wk] = map[string][]WeekSubject{}
			}
			if sw {
				w.SweepCommits++
				continue
			}
			w.Commits++
			weekRepo[wk][d.Repo.Name]++
			if !trivialSubject.MatchString(cm.Subject) {
				weekSubj[wk][d.Repo.Name] = append(weekSubj[wk][d.Repo.Name],
					WeekSubject{Repo: d.Repo.Name, Date: cm.Date[:10], SHA: cm.SHA[:10], Subject: truncRunes(cm.Subject, 120)})
			}
		}
		if t, err := time.Parse(time.RFC3339, d.Milestones.FirstOwn); err == nil && c.InRange(t) {
			wk, _ := isoWeek(t)
			if w := weeks[wk]; w != nil {
				w.NewRepos = append(w.NewRepos, d.Repo.Name)
			}
		}
	}
	for _, s := range sweeps {
		t, _ := time.Parse("2006-01-02T15Z", s.Hour)
		wk, _ := isoWeek(t)
		if w := weeks[wk]; w != nil {
			w.Sweeps = append(w.Sweeps, fmt.Sprintf("%s: %d rep, „%s“", s.Hour, s.Repos, firstOr(s.Subjects)))
		}
	}
	for _, ft := range FirstSeenGlobal(all) {
		t, err := time.Parse(time.RFC3339, ft.Date)
		if err != nil || !c.InRange(t) {
			continue
		}
		wk, _ := isoWeek(t)
		if w := weeks[wk]; w != nil {
			w.FirstTech = append(w.FirstTech, ft)
		}
	}
	if err := os.RemoveAll(filepath.Join(c.DataDir, "weeks")); err != nil {
		return err
	}
	for wk, w := range weeks {
		for r, n := range weekRepo[wk] {
			w.ActiveRepos = append(w.ActiveRepos, WeekRepo{r, n})
		}
		sort.Slice(w.ActiveRepos, func(i, j int) bool {
			a, b := w.ActiveRepos[i], w.ActiveRepos[j]
			return a.Commits > b.Commits || (a.Commits == b.Commits && a.Repo < b.Repo)
		})
		// Round-robin over repos by activity, newest-first subjects, at most 15.
		subj := weekSubj[wk]
		w.TopSubjects = []WeekSubject{}
		for round := 0; len(w.TopSubjects) < 15; round++ {
			added := false
			for _, ar := range w.ActiveRepos {
				if round < len(subj[ar.Repo]) && len(w.TopSubjects) < 15 {
					w.TopSubjects = append(w.TopSubjects, subj[ar.Repo][round])
					added = true
				}
			}
			if !added {
				break
			}
		}
		sort.Strings(w.NewRepos)
		if err := writeJSON(filepath.Join(c.DataDir, "weeks", wk+".json"), w); err != nil {
			return err
		}
	}

	keys := make([]key, 0, len(tl))
	for k := range tl {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i].day < keys[j].day || (keys[i].day == keys[j].day && keys[i].repo < keys[j].repo)
	})
	var tb strings.Builder
	tb.WriteString("date,repo,commits,sweep_commits,source\n")
	for _, k := range keys {
		fmt.Fprintf(&tb, "%s,%s,%d,%d,github\n", k.day, k.repo, tl[k][0], tl[k][1])
	}
	if err := os.WriteFile(filepath.Join(c.DataDir, "timeline.csv"), []byte(tb.String()), 0o644); err != nil {
		return err
	}
	if err := writeFirstSeen(c, all); err != nil {
		return err
	}
	if err := writeD4Review(c, all); err != nil {
		return err
	}
	slog.Info("global", "repos", len(all), "weeks", len(weeks), "sweeps", len(sweeps), "timeline_rows", len(keys))
	return nil
}

func firstOr(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return truncRunes(s[0], 80)
}

func writeFirstSeen(c Config, all []*RepoData) error {
	count := map[string]int{}
	for _, d := range all {
		for _, s := range d.Signals {
			if s.AtHead {
				count[s.ID]++
			}
		}
	}
	var b strings.Builder
	b.WriteString("# Časová osa dovedností: první výskyt technologie napříč účtem\n\n")
	b.WriteString("Generuje `bookharvest global` z `signals.json`. „Před knihou“ = první výskyt před začátkem okna D2.\n\n")
	b.WriteString("| Datum | Technologie | Repo | Rep teď | Pozn. |\n|---|---|---|---|---|\n")
	for _, ft := range FirstSeenGlobal(all) {
		note := ""
		if t, err := time.Parse(time.RFC3339, ft.Date); err == nil && t.Before(c.Since) {
			note = "před knihou"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %s |\n", ft.Date[:10], ft.Label, ft.Repo, count[ft.ID], note)
	}
	return os.WriteFile(filepath.Join(c.DataDir, "first_seen.md"), []byte(b.String()), 0o644)
}

// d4Keywords flag possible client work or projects on someone else's concept (D4).
var d4Keywords = regexp.MustCompile(`(?i)\b(pro klient\S*|klientsk\S* (?:práce|zakázk\S*|projekt\S*|web\S*)|for (?:a |my |our )?clients?\b|client (?:work|project)|na zakázku|zakázk\S* pro|pro firmu|for a friend|pro kamarád\S*|fan[- ]?(?:game|made|art)|remake|clone of|klon (?:hry|appky|aplikace)|inspired by|inspirovan\S*|podle hry|port of|unofficial|neoficiáln\S*|pokémon|pokemon|super mario|zelda|minecraft|tetris|nintendo|disney|lego|marvel|star wars|harry potter|hollow knight|duolingo)`)

func writeD4Review(c Config, all []*RepoData) error {
	d4, err := LoadD4(c)
	if err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("# D4 review: klientské práce a cizí koncepty ve veřejných repech\n\n")
	b.WriteString("Heuristika nad popisem repa, README a plány (klíčová slova). Zaškrtnutá repa **smí** do knihy (rozhodnutí v `harvest/d4.yaml`);\n")
	b.WriteString("nezaškrtnutá kniha vynechá. Repa bez nálezu jsou schválená implicitně.\n\n")
	n := 0
	for _, d := range all {
		if d.Repo.Name == SelfRepo {
			continue
		}
		var hits []string
		seen := map[string]bool{}
		scan := func(src, text string) {
			for _, loc := range d4Keywords.FindAllStringIndex(text, -1) {
				kw := strings.ToLower(text[loc[0]:loc[1]])
				if seen[kw] {
					continue
				}
				seen[kw] = true
				from, to := max(0, loc[0]-60), min(len(text), loc[1]+60)
				for from > 0 && !utf8.RuneStart(text[from]) {
					from--
				}
				for to < len(text) && !utf8.RuneStart(text[to]) {
					to++
				}
				ctx := strings.Join(strings.Fields(text[from:to]), " ")
				hits = append(hits, fmt.Sprintf("`%s` v %s: „…%s…“", kw, src, truncRunes(ctx, 140)))
			}
		}
		if m := d.Milestones; m.OtherInWin > 10 && m.OtherInWin*5 > m.CommitsInWin {
			hits = append(hits, fmt.Sprintf("cizí autoři: %d commitů v okně proti %d vlastním", m.OtherInWin, m.CommitsInWin))
		}
		scan("popisu", d.Repo.Description)
		for _, doc := range d.Docs {
			up := strings.ToUpper(doc.Path)
			if !strings.HasPrefix(up, "README") && !strings.HasSuffix(up, "_PLAN.MD") {
				continue
			}
			bts, err := os.ReadFile(filepath.Join(c.RawDir(d.Repo.Name), doc.Stored))
			if err != nil {
				continue
			}
			if len(bts) > 6000 {
				bts = bts[:6000]
			}
			scan(doc.Path, string(bts))
		}
		if len(hits) == 0 {
			continue
		}
		if len(hits) > 4 {
			hits = hits[:4]
		}
		n++
		box := "[ ]"
		if d4.IsApproved(d.Repo.Name) {
			box = "[x]"
		}
		fmt.Fprintf(&b, "- %s **%s** — %s\n", box, d.Repo.Name, truncRunes(d.Repo.Description, 100))
		for _, h := range hits {
			fmt.Fprintf(&b, "  - %s\n", h)
		}
	}
	fmt.Fprintf(&b, "\nNálezů: %d z %d rep.\n", n, len(all))
	if d4.Decided != "" {
		fmt.Fprintf(&b, "\nRozhodnutí Ol1na %s (`harvest/d4.yaml`): zaškrtnutá repa schválena; %d vyřazeno (nesbírá se a scrub hlídá jejich jména).\n",
			d4.Decided, len(d4.Excluded))
	}
	return os.WriteFile(filepath.Join(c.DataDir, "d4_review.md"), []byte(b.String()), 0o644)
}
