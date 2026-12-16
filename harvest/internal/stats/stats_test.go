package stats

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCollect(t *testing.T) {
	dir := t.TempDir()
	p := Paths{Raw: filepath.Join(dir, "raw"), Repos: filepath.Join(dir, "repos.json"), Sweeps: filepath.Join(dir, "sweeps.json")}
	write(t, p.Repos, `[{"name":"A","created_at":"2026-01-02T10:00:00Z"},{"name":"B","created_at":"2024-01-01T00:00:00Z"}]`)
	write(t, p.Sweeps, `[{"members":[{"repo":"B","sha":"s1"}]}]`)
	write(t, filepath.Join(p.Raw, "A", "commits.jsonl"), strings.Join([]string{
		`{"sha":"a1","date":"2026-01-01T23:30:00Z","who":"own","subject":"Add x","add":10,"del":2,"coauthors":["Claude Opus 5"]}`,
		`{"sha":"a2","date":"2026-01-03T10:00:00+01:00","who":"own","subject":"fix: y","add":1,"del":0,"coauthors":["Someone"]}`,
		`{"sha":"a3","date":"2026-01-03T11:00:00+01:00","who":"other","subject":"Add z"}`,
		`{"sha":"a4","date":"2027-01-03T11:00:00+01:00","who":"own","subject":"Add late"}`,
	}, "\n")+"\n")
	write(t, filepath.Join(p.Raw, "B", "commits.jsonl"),
		`{"sha":"s1","date":"2026-01-03T12:00:00+01:00","who":"own","subject":"Sweep"}`+"\n"+
			`{"sha":"b1","date":"2026-01-03T13:00:00+01:00","who":"own","subject":"add w","coauthors":["Claude Sonnet 5","Claude Opus 5"]}`+"\n")
	since := time.Date(2025, 12, 24, 0, 0, 0, 0, time.UTC)
	until := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	s, err := Collect(p, since, until)
	if err != nil {
		t.Fatal(err)
	}
	// a1 is 00:30 on 2 January in Prague.
	if s.Commits != 3 || s.Repos != 2 || s.NewRepos != 1 || s.Sweeps != 1 || s.SweepCommits != 1 {
		t.Fatalf("counts: %+v", s)
	}
	if s.FirstCommit.Date != "2026-01-02" || s.FirstCommit.Repo != "A" || s.ByHour[0] != 1 {
		t.Fatalf("first/hour: %+v %v", s.FirstCommit, s.ByHour)
	}
	if s.WithClaude != 2 || s.ClaudeModels != 2 || s.FirstWord != (Count{"add", 2}) {
		t.Fatalf("claude/word: %+v", s)
	}
	if s.BusiestDay.Date != "2026-01-03" || s.BusiestDay.Commits != 2 || s.BusiestDay.Repos != 2 {
		t.Fatalf("busiest: %+v", s.BusiestDay)
	}
	if s.Streak.Days != 2 || s.Streak.From != "2026-01-02" || s.Break.Days != 9 || s.Break.From != "2025-12-24" {
		t.Fatalf("runs: %+v %+v", s.Streak, s.Break)
	}
	md, charts := Render(s)
	for _, want := range []string{"3 commity", "{.diary data=\"rok\"", "../assets/stats/months.svg", "| `A` | 2 |"} {
		if !strings.Contains(md, want) {
			t.Errorf("render lacks %q", want)
		}
	}
	if len(charts) != 3 {
		t.Errorf("charts: %d", len(charts))
	}
}

func TestWords(t *testing.T) {
	if got := Thousands(7186); got != "7 186" {
		t.Errorf("Thousands: %q", got)
	}
	if got := Commits(12345); got != "12 345 commitů" {
		t.Errorf("Commits: %q", got)
	}
	if got := Range("2026-03-01", "2026-03-20"); got != "od 1. března do 20. března 2026" {
		t.Errorf("Range: %q", got)
	}
	if got := Date("2025-12-24"); got != "24. prosince 2025" {
		t.Errorf("Date: %q", got)
	}
}
