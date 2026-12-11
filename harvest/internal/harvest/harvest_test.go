package harvest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMatchPath(t *testing.T) {
	cases := []struct {
		pat, p string
		want   bool
	}{
		{"pubspec.yaml", "app/pubspec.yaml", true},
		{"pubspec.yaml", "pubspec.yaml.bak", false},
		{"*_PLAN.md", "docs/AGENT_PLAN.md", true},
		{"fastlane/", "ios/fastlane/Fastfile", true},
		{"fastlane/", "fastlane.md", false},
		{".github/workflows/", ".github/workflows/ci.yml", true},
		{".claude/agents/", "x/.claude/agents/a.md", true},
		{"*.xcodeproj/", "ios/Runner.xcodeproj/project.pbxproj", true},
		{"ProjectSettings/", "ProjectSettings/ProjectVersion.txt", true},
		{"astro.config.*", "web/astro.config.mjs", true},
	}
	for _, c := range cases {
		if got := MatchPath(c.pat, c.p); got != c.want {
			t.Errorf("MatchPath(%q,%q)=%v want %v", c.pat, c.p, got, c.want)
		}
	}
}

func TestParseLogNumstatAndRaw(t *testing.T) {
	num := "\x1eaaa\x1f2026-01-02T10:00:00+01:00\x1fOl1n\x1fAdd game\x1fBody line\nCo-Authored-By: Claude <noreply@anthropic.com>\nClaude-Session: x\x1f\n\n10\t2\tlib/main.dart\n-\t-\tassets/a.png\n3\t0\tfastlane/Fastfile\n"
	kind := Config{}.AuthorKind
	cs := parseLog(num, true, kind)
	if len(cs) != 1 {
		t.Fatalf("want 1 commit, got %d", len(cs))
	}
	c := cs[0]
	if c.Who != "own" || c.CoAuthors[0] != "Claude" {
		t.Fatalf("who/coauthor %+v", c)
	}
	if c.Add != 13 || c.Del != 2 || c.Files != 3 || !c.Release || c.Body != "Body line" || len(c.CoAuthors) != 1 {
		t.Fatalf("bad commit %+v", c)
	}
	if strings.Join(c.Dirs, ",") != "assets,fastlane,lib" {
		t.Fatalf("dirs %v", c.Dirs)
	}
	raw := "\x1ebbb\x1f2026-01-03T10:00:00Z\x1fOl1n\x1fFix\x1f\x1f\n\n:100644 100644 1111 2222 M\tREADME.md\n"
	cs = parseLog(raw, false, kind)
	if len(cs) != 1 || cs[0].Files != 1 || cs[0].Stats || cs[0].Dirs[0] != "." {
		t.Fatalf("raw parse %+v", cs)
	}
}

func TestFilterRepos(t *testing.T) {
	since, _ := time.Parse("2006-01-02", "2025-12-24")
	all := []ghRepo{
		{Name: "pub", PushedAt: "2026-03-01T00:00:00Z"},
		{Name: "old", PushedAt: "2020-03-01T00:00:00Z"},
		{Name: "secret", PushedAt: "2026-03-01T00:00:00Z", IsPrivate: true},
		{Name: "fork", PushedAt: "2026-03-01T00:00:00Z", IsFork: true},
	}
	kept, priv := FilterRepos(all, since)
	if len(kept) != 1 || kept[0].Name != "pub" || kept[0].DefaultBranch != "main" {
		t.Fatalf("kept %+v", kept)
	}
	if len(priv) != 1 || priv[0] != "secret" {
		t.Fatalf("private %v", priv)
	}
}

func TestRedactorAndScrubNames(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "private_names.txt"), []byte("Hidden\nmy-tool\n"), 0o600)
	red, err := Redactor(Config{DataDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	got := red("uses hidden and my-tool, not my-tool2 or Hiddenness; mail a.b@example.org at 10.0.0.7, 127.0.0.1")
	want := "uses " + Redacted + " and " + Redacted + ", not my-tool2 or Hiddenness; mail ‹e-mail› at ‹ip›, 127.0.0.1"
	if got != want {
		t.Fatalf("got %q", got)
	}
}

func TestDetectSweeps(t *testing.T) {
	since, _ := time.Parse("2006-01-02", "2025-12-24")
	until, _ := time.Parse("2006-01-02", "2026-12-24")
	c := Config{Since: since, Until: until}
	var all []*RepoData
	for i := 0; i < SweepMinRepos; i++ {
		own := time.Date(2026, 11, 1+i, 10, 0, 0, 0, time.UTC).Format(time.RFC3339) // own work on different days
		all = append(all, &RepoData{Repo: Repo{Name: string(rune('a' + i))}, Commits: []Commit{
			{SHA: "s", Date: "2026-11-17T21:30:00+01:00", Subject: "chore: conventions"},
			{SHA: "o", Date: own, Subject: "own work"},
		}})
	}
	sw, in := DetectSweeps(c, all)
	if len(sw) != 1 || sw[0].Repos != SweepMinRepos || !in["a@s"] || in["a@o"] {
		t.Fatalf("sweeps %+v", sw)
	}
}

func TestPlanDigestAndTokens(t *testing.T) {
	s := "# A\n" + strings.Repeat("x", 100) + "\n## B\ntext\n## C\n"
	d := planDigest(s, 20)
	if !strings.Contains(d, "## B") || !strings.Contains(d, "## C") {
		t.Fatalf("digest %q", d)
	}
	if EstimateTokens(strings.Repeat("a", 350)) != 100 {
		t.Fatal("token estimate")
	}
}

func TestAuthorKind(t *testing.T) {
	c := Config{OwnAuthors: []string{"jane doe"}}
	for _, x := range []struct{ n, e, want string }{
		{"lioilsources", "", "own"}, {"Jane Doe", "", "own"}, {"Claude", "noreply@anthropic.com", "own"},
		{"github-actions[bot]", "", "bot"}, {"Upstream Dev", "u@example.org", "other"},
	} {
		if got := c.AuthorKind(x.n, x.e); got != x.want {
			t.Errorf("%s: %s want %s", x.n, got, x.want)
		}
	}
}
