package atlas

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func fixture(t *testing.T, groups, rows, links string) Paths {
	d := t.TempDir()
	return Paths{
		Groups: write(t, d, "groups.md", groups),
		CSV:    write(t, d, "atlas.csv", "repo,name,group,line,stack,slug\n"+rows),
		Timeline: write(t, d, "timeline.csv", "date,repo,commits,sweep_commits,source\n"+
			"2026-10-29,Kaceny,3,0,github\n2026-11-02,Kaceny,1,1,github\n2026-03-01,Tool,1,0,github\n"),
		Repos:    write(t, d, "repos.json", `[{"name":"Tool","language":"Go"}]`),
		Chapters: filepath.Dir(write(t, d, "ch/07-x.qmd", "<!-- fact: Kaceny@abc 2026-10-30 -->\n<!-- fact: Kaceny@def 2026-10-30 -->")),
		Links:    write(t, d, "links.csv", "id,kind,ref,target,chapter,note\n"+links),
	}
}

const groups = "# x\n\n## Hry\nKaceny\n\n## Stroj\nTool\n\n## Obsahové balíčky (jen odkaz)\nKaceny-content\n"
const rows = "Kaceny,Kačeny,Hry,Střílečka na výšku,Flutter,kaceny\nTool,Tool,Stroj,Nástroj!,,\nKaceny-content,Kaceny-content,x,Obsah,,\n"

func TestRender(t *testing.T) {
	a, err := Load(fixture(t, groups, rows, "A-kaceny,play,atlas-kaceny,https://olin.now/kaceny.html,A,\n"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Render(a)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Všech 2 projektů",
		"::: {.atlas ref=\"atlas-kaceny\"}",
		"**Kačeny** · Střílečka na výšku.",
		"Flutter · říjen–listopad 2026 · 4 commity · level 7 · repo `Kaceny` · obsah v `Kaceny-content`",
		"**Tool** · Nástroj!",
		"Go · březen 2026 · 1 commit]",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "## Obsahové") {
		t.Error("content packs must not get a section")
	}
}

func TestMissingLink(t *testing.T) {
	a, err := Load(fixture(t, groups, rows, ""))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Render(a); err == nil || !strings.Contains(err.Error(), "atlas-kaceny") {
		t.Fatalf("want missing link error, got %v", err)
	}
}

func TestCoverage(t *testing.T) {
	if _, err := Load(fixture(t, groups+"Extra\n", rows, "")); err == nil {
		t.Fatal("repo in groups without a row must fail")
	}
	if _, err := Load(fixture(t, groups, rows+"Lost,Lost,x,Věta,,\n", "")); err == nil {
		t.Fatal("row without a group must fail")
	}
}

func TestPeriodAndCommits(t *testing.T) {
	cases := map[[2]string]string{
		{"2026-09-01", "2026-09-30"}: "září 2026",
		{"2025-12-24", "2026-03-02"}: "prosinec 2025 – březen 2026",
		{"", ""}:                     "",
	}
	for in, want := range cases {
		if got := Period(in[0], in[1]); got != want {
			t.Errorf("Period%v = %q want %q", in, got, want)
		}
	}
	for n, want := range map[int]string{1: "1 commit", 3: "3 commity", 5: "5 commitů", 0: "0 commitů"} {
		if got := Commits(n); got != want {
			t.Errorf("Commits(%d) = %q want %q", n, got, want)
		}
	}
}
