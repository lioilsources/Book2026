// Package atlas renders the project Atlas (KNIHA_PLAN Part D) from editorial/atlas.csv,
// editorial/ATLAS_GROUPS.md and data/timeline.csv. The model never writes the Atlas:
// sentences are curated in atlas.csv, everything else is counted here.
package atlas

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Project is one row of atlas.csv plus what the data says about it.
type Project struct {
	Repo, Name, Group, Line, Stack, Slug string
	First, Last                          string // YYYY-MM-DD of first and last own commit
	Commits                              int
	Levels                               []int
	Packs                                []string // content repos shown under this project
}

// Group is one Atlas section in ATLAS_GROUPS.md order.
type Group struct {
	Title string
	Repos []string
	Packs bool // content packs: no card of their own, listed under their main project
}

// Paths of the inputs; Root-relative defaults come from DefaultPaths.
type Paths struct {
	CSV, Groups, Timeline, Repos, Chapters, Links string
}

func DefaultPaths() Paths {
	return Paths{
		CSV: "editorial/atlas.csv", Groups: "editorial/ATLAS_GROUPS.md", Timeline: "data/timeline.csv",
		Repos: "data/repos.json", Chapters: "book/chapters", Links: "play/links.csv",
	}
}

// Atlas is everything Render needs.
type Atlas struct {
	Groups   []Group
	Projects map[string]*Project
	Links    map[string]bool // refs with a play row in links.csv
}

// Load reads all inputs and checks that atlas.csv and the groups list cover the same repos.
func Load(p Paths) (*Atlas, error) {
	groups, err := readGroups(p.Groups)
	if err != nil {
		return nil, err
	}
	a := &Atlas{Groups: groups, Projects: map[string]*Project{}, Links: map[string]bool{}}
	if err := a.readCSV(p.CSV); err != nil {
		return nil, err
	}
	inGroups := map[string]bool{}
	for _, g := range groups {
		for _, r := range g.Repos {
			if inGroups[r] {
				return nil, fmt.Errorf("atlas: %s is in two groups", r)
			}
			inGroups[r] = true
			if a.Projects[r] == nil {
				return nil, fmt.Errorf("atlas: %s is in %s but has no row in atlas.csv", r, p.Groups)
			}
		}
	}
	for r := range a.Projects {
		if !inGroups[r] {
			return nil, fmt.Errorf("atlas: %s has a row in atlas.csv but no group", r)
		}
	}
	if err := a.readTimeline(p.Timeline); err != nil {
		return nil, err
	}
	if err := a.readLanguages(p.Repos); err != nil {
		return nil, err
	}
	if err := a.readLevels(p.Chapters); err != nil {
		return nil, err
	}
	if err := a.readLinks(p.Links); err != nil {
		return nil, err
	}
	a.attachPacks()
	return a, nil
}

var groupHead = regexp.MustCompile(`^## (.+)$`)

func readGroups(path string) ([]Group, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("atlas: %w", err)
	}
	var out []Group
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if m := groupHead.FindStringSubmatch(line); m != nil {
			out = append(out, Group{Title: m[1], Packs: strings.HasPrefix(m[1], "Obsahové balíčky")})
			continue
		}
		if len(out) == 0 || line == "" {
			continue
		}
		for _, r := range strings.Split(line, ",") {
			if r = strings.TrimSpace(r); r != "" {
				out[len(out)-1].Repos = append(out[len(out)-1].Repos, r)
			}
		}
	}
	return out, nil
}

func readCSVRows(path string) ([]map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("atlas: %w", err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comment = '#'
	head, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("atlas: %s: %w", path, err)
	}
	var rows []map[string]string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			return rows, nil
		}
		if err != nil {
			return nil, fmt.Errorf("atlas: %s: %w", path, err)
		}
		m := map[string]string{}
		for i, h := range head {
			if i < len(rec) {
				m[h] = rec[i]
			}
		}
		rows = append(rows, m)
	}
}

func (a *Atlas) readCSV(path string) error {
	rows, err := readCSVRows(path)
	if err != nil {
		return err
	}
	for _, m := range rows {
		p := &Project{Repo: m["repo"], Name: m["name"], Group: m["group"], Line: m["line"], Stack: m["stack"], Slug: m["slug"]}
		if p.Repo == "" || strings.TrimSpace(p.Line) == "" || p.Line == "null" {
			return fmt.Errorf("atlas: %s: row %q needs a line", path, p.Repo)
		}
		if p.Name == "" {
			p.Name = p.Repo
		}
		a.Projects[p.Repo] = p
	}
	return nil
}

func (a *Atlas) readTimeline(path string) error {
	rows, err := readCSVRows(path)
	if err != nil {
		return err
	}
	for _, m := range rows {
		p := a.Projects[m["repo"]]
		n, _ := strconv.Atoi(m["commits"])
		if p == nil || n == 0 {
			continue
		}
		d := m["date"]
		p.Commits += n
		if p.First == "" || d < p.First {
			p.First = d
		}
		if d > p.Last {
			p.Last = d
		}
	}
	return nil
}

// readLanguages fills an empty stack with GitHub's main language.
func (a *Atlas) readLanguages(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("atlas: %w", err)
	}
	var repos []struct{ Name, Language string }
	if err := json.Unmarshal(b, &repos); err != nil {
		return fmt.Errorf("atlas: %s: %w", path, err)
	}
	for _, r := range repos {
		if p := a.Projects[r.Name]; p != nil && p.Stack == "" {
			p.Stack = r.Language
		}
	}
	return nil
}

var (
	chapterFile = regexp.MustCompile(`^0*([1-9][0-9]*)-.*\.qmd$`)
	factRef     = regexp.MustCompile(`fact: ([A-Za-z0-9._-]+)@`)
)

// readLevels finds the chapters (levels) that cite each repo in a fact marker.
func (a *Atlas) readLevels(dir string) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.qmd"))
	if err != nil {
		return err
	}
	for _, f := range files {
		m := chapterFile.FindStringSubmatch(filepath.Base(f))
		if m == nil {
			continue
		}
		level, _ := strconv.Atoi(m[1])
		b, err := os.ReadFile(f)
		if err != nil {
			return fmt.Errorf("atlas: %w", err)
		}
		seen := map[string]bool{}
		for _, r := range factRef.FindAllStringSubmatch(string(b), -1) {
			if p := a.Projects[r[1]]; p != nil && !seen[r[1]] {
				seen[r[1]] = true
				p.Levels = append(p.Levels, level)
			}
		}
	}
	for _, p := range a.Projects {
		sort.Ints(p.Levels)
	}
	return nil
}

func (a *Atlas) readLinks(path string) error {
	rows, err := readCSVRows(path)
	if err != nil {
		return err
	}
	for _, m := range rows {
		if m["kind"] == "play" {
			a.Links[m["ref"]] = true
		}
	}
	return nil
}

// attachPacks lists Naproti-content under Naproti, rymomat-packs under RymoMat, …
func (a *Atlas) attachPacks() {
	lower := map[string]string{}
	for r := range a.Projects {
		lower[strings.ToLower(r)] = r
	}
	for _, g := range a.Groups {
		if !g.Packs {
			continue
		}
		for _, r := range g.Repos {
			base := strings.ToLower(r)
			for _, suf := range []string{"-content", "-packs"} {
				base = strings.TrimSuffix(base, suf)
			}
			if main, ok := lower[base]; ok {
				a.Projects[main].Packs = append(a.Projects[main].Packs, r)
			}
		}
	}
}

// Ref is the links.csv ref of a project's QR.
func Ref(p *Project) string { return "atlas-" + p.Slug }

var months = []string{"leden", "únor", "březen", "duben", "květen", "červen", "červenec", "srpen", "září", "říjen", "listopad", "prosinec"}

// Period renders "říjen–listopad 2026", "prosinec 2025 – březen 2026" or "září 2026".
func Period(first, last string) string {
	if first == "" {
		return ""
	}
	y1, m1 := first[:4], monthName(first)
	y2, m2 := last[:4], monthName(last)
	switch {
	case first[:7] == last[:7]:
		return m1 + " " + y1
	case y1 == y2:
		return m1 + "–" + m2 + " " + y1
	default:
		return m1 + " " + y1 + " – " + m2 + " " + y2
	}
}

func monthName(d string) string {
	m, _ := strconv.Atoi(d[5:7])
	if m < 1 || m > 12 {
		return d[5:7]
	}
	return months[m-1]
}

// Commits renders the Czech plural: 1 commit, 2–4 commity, 5+ commitů.
func Commits(n int) string {
	switch {
	case n == 1:
		return "1 commit"
	case n >= 2 && n <= 4:
		return fmt.Sprintf("%d commity", n)
	default:
		return fmt.Sprintf("%d commitů", n)
	}
}

func sentence(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s[len(s)-1:], ".!?…") {
		return s
	}
	return s + "."
}

// Render writes the Atlas chapter as Quarto markdown. Output is deterministic.
func Render(a *Atlas) (string, error) {
	var b strings.Builder
	cards := 0
	for _, g := range a.Groups {
		if !g.Packs {
			cards += len(g.Repos)
		}
	}
	b.WriteString("<!-- Generated by `bookharvest atlas` from editorial/atlas.csv. Do not edit. -->\n\n")
	b.WriteString("# Atlas projektů {#sec-atlas .unnumbered}\n\n")
	fmt.Fprintf(&b, "Všech %d projektů roku na jednom místě.\n", cards)
	b.WriteString("U každého je jedna věta, z čeho je postavený, kdy na něm vznikaly commity a kolik jich bylo.\n")
	b.WriteString("Když se o projektu píše v některém levelu, najdeš tu jeho číslo.\n")
	b.WriteString("Kde je appka nebo hra k vyzkoušení, je u ní kód QR.\n")
	for _, g := range a.Groups {
		if g.Packs {
			continue
		}
		fmt.Fprintf(&b, "\n## %s {.unnumbered}\n", g.Title)
		ps := make([]*Project, 0, len(g.Repos))
		for _, r := range g.Repos {
			ps = append(ps, a.Projects[r])
		}
		sort.Slice(ps, func(i, j int) bool {
			return strings.ToLower(ps[i].Name) < strings.ToLower(ps[j].Name)
		})
		for _, p := range ps {
			ref := ""
			if p.Slug != "" {
				if !a.Links[Ref(p)] {
					return "", fmt.Errorf("atlas: %s has app page %q but links.csv has no play row %q", p.Repo, p.Slug, Ref(p))
				}
				ref = fmt.Sprintf(" ref=%q", Ref(p))
			}
			fmt.Fprintf(&b, "\n::: {.atlas%s}\n", ref)
			fmt.Fprintf(&b, "**%s** · %s\n\n", p.Name, sentence(p.Line))
			var meta []string
			if p.Stack != "" {
				meta = append(meta, p.Stack)
			}
			if per := Period(p.First, p.Last); per != "" {
				meta = append(meta, per)
			}
			if p.Commits > 0 {
				meta = append(meta, Commits(p.Commits))
			}
			if len(p.Levels) > 0 {
				ls := make([]string, len(p.Levels))
				for i, l := range p.Levels {
					ls[i] = strconv.Itoa(l)
				}
				meta = append(meta, "level "+strings.Join(ls, ", "))
			}
			if p.Name != p.Repo {
				meta = append(meta, "repo `"+p.Repo+"`")
			}
			if len(p.Packs) > 0 {
				meta = append(meta, "obsah v `"+strings.Join(p.Packs, "`, `")+"`")
			}
			fmt.Fprintf(&b, "[%s]{.atlas-meta}\n:::\n", strings.Join(meta, " · "))
		}
	}
	return b.String(), nil
}
