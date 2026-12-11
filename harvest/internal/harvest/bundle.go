package harvest

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// BundleTokenBudget is the cap per repo for the Tier 1 card model (§6.2 step 6).
const BundleTokenBudget = 8000

// EstimateTokens is a deliberately pessimistic estimate for Czech/English mixed text.
func EstimateTokens(s string) int { return (len([]rune(s))*10 + 34) / 35 } // ~3.5 chars per token

// Bundle runs step 6: data/raw/<repo>/bundle.md for every extracted repo.
func Bundle(c Config) error {
	all, err := LoadAll(c)
	if err != nil {
		return err
	}
	over := 0
	maxTok := 0
	for _, d := range all {
		md := BuildBundle(c, d)
		tok := EstimateTokens(md)
		if tok > maxTok {
			maxTok = tok
		}
		if tok > BundleTokenBudget {
			over++
		}
		if err := os.WriteFile(filepath.Join(c.RawDir(d.Repo.Name), "bundle.md"), []byte(md), 0o644); err != nil {
			return err
		}
	}
	slog.Info("bundle", "repos", len(all), "max_tokens", maxTok, "over_budget", over)
	if over > 0 {
		return fmt.Errorf("%d bundles over %d tokens", over, BundleTokenBudget)
	}
	return nil
}

func readDoc(c Config, d *RepoData, doc DocInfo, limit int) string {
	b, err := os.ReadFile(filepath.Join(c.RawDir(d.Repo.Name), doc.Stored))
	if err != nil {
		return ""
	}
	s := string(b)
	if len(s) > limit {
		s = s[:limit]
		// do not cut inside a UTF-8 sequence
		for len(s) > 0 && !strings.HasSuffix(s, "\n") && (s[len(s)-1]&0xC0) == 0x80 {
			s = s[:len(s)-1]
		}
		s += "\n…(zkráceno)"
	}
	return s
}

// planDigest keeps every heading plus the first n bytes of the body.
func planDigest(s string, n int) string {
	head := s
	if len(head) > n {
		head = head[:n]
		for len(head) > 0 && (head[len(head)-1]&0xC0) == 0x80 {
			head = head[:len(head)-1]
		}
	}
	var heads []string
	for _, l := range strings.Split(s[len(head):], "\n") {
		if strings.HasPrefix(l, "#") {
			heads = append(heads, l)
		}
	}
	if len(heads) > 0 {
		head += "\n…\nDalší nadpisy:\n" + strings.Join(heads, "\n")
	}
	return head
}

func weekSubjects(c Config, commits []Commit, maxLines int) []string {
	type wk struct {
		name string
		cs   []Commit
	}
	byWeek := map[string]*wk{}
	var order []string
	for i := len(commits) - 1; i >= 0; i-- { // oldest first
		cm := commits[i]
		t, err := time.Parse(time.RFC3339, cm.Date)
		if err != nil || !IsOwn(cm) {
			continue
		}
		name, _ := isoWeek(t)
		if byWeek[name] == nil {
			byWeek[name] = &wk{name: name}
			order = append(order, name)
		}
		byWeek[name].cs = append(byWeek[name].cs, cm)
	}
	pick := func(cs []Commit) []Commit {
		if len(cs) <= 30 {
			return cs
		}
		keep := map[string]bool{}
		for _, x := range cs[:10] {
			keep[x.SHA] = true
		}
		for _, x := range cs[len(cs)-10:] {
			keep[x.SHA] = true
		}
		big := append([]Commit(nil), cs...)
		sort.Slice(big, func(i, j int) bool { return big[i].Add+big[i].Del+big[i].Files > big[j].Add+big[j].Del+big[j].Files })
		for _, x := range big[:10] {
			keep[x.SHA] = true
		}
		var out []Commit
		for _, x := range cs {
			if keep[x.SHA] {
				out = append(out, x)
			}
		}
		return out
	}
	var lines []string
	for _, name := range order {
		w := byWeek[name]
		sel := pick(w.cs)
		note := ""
		if len(sel) < len(w.cs) {
			note = fmt.Sprintf(" (vybráno %d z %d)", len(sel), len(w.cs))
		}
		lines = append(lines, fmt.Sprintf("### %s — %d commitů%s", name, len(w.cs), note))
		for _, x := range sel {
			stat := fmt.Sprintf("%d souborů", x.Files)
			if x.Stats {
				stat = fmt.Sprintf("+%d −%d", x.Add, x.Del)
			}
			lines = append(lines, fmt.Sprintf("- %s %s %s (%s)", x.Date[:10], x.SHA[:10], truncRunes(x.Subject, 140), stat))
		}
	}
	if len(lines) > maxLines {
		cut := len(lines) - maxLines
		lines = append(lines[:maxLines], fmt.Sprintf("…(dalších %d řádků vynecháno)", cut))
	}
	return lines
}

// BuildBundle assembles the card input and shrinks the biggest parts until it fits the budget.
func BuildBundle(c Config, d *RepoData) string {
	readmeLimit, planLimit, subjLines := 6<<10, 3<<10, 200
	for {
		md := buildBundle(c, d, readmeLimit, planLimit, subjLines)
		if EstimateTokens(md) <= BundleTokenBudget || subjLines <= 40 {
			return md
		}
		readmeLimit = readmeLimit * 3 / 4
		planLimit = planLimit * 3 / 4
		subjLines = subjLines * 3 / 4
	}
}

func buildBundle(c Config, d *RepoData, readmeLimit, planLimit, subjLines int) string {
	var b strings.Builder
	r, m := d.Repo, d.Milestones
	fmt.Fprintf(&b, "# %s\n\n## Metadata\n", r.Name)
	fmt.Fprintf(&b, "- popis: %s\n- jazyk: %s\n- vytvořeno: %s, poslední push: %s\n", orDash(r.Description), orDash(r.Language), date10(r.CreatedAt), date10(r.PushedAt))
	fmt.Fprintf(&b, "- commity: %d celkem; v okně knihy %d vlastních, %d cizích, %d botů\n", m.Commits, m.CommitsInWin, m.OtherInWin, m.BotInWin)
	fmt.Fprintf(&b, "- první commit %s (%s), první vlastní %s, poslední %s\n", date10(m.FirstCommit), short(m.FirstSHA), date10(m.FirstOwn), date10(m.LastCommit))
	fmt.Fprintf(&b, "- commity s Claude v Co-Authored-By: %d\n", m.ClaudeCoauth)
	if m.Blobless {
		b.WriteString("- pozn.: statistiky +/− nejsou k dispozici (klon bez blobů)\n")
	}
	b.WriteString("\n## Technologie (první výskyt)\n")
	for _, s := range d.Signals {
		state := ""
		if !s.AtHead {
			state = ", už není"
		}
		fmt.Fprintf(&b, "- %s: %s%s\n", s.Label, date10(s.FirstSeen), state)
	}
	b.WriteString("\n## Milníky\n")
	if m.FirstRelease != "" {
		fmt.Fprintf(&b, "- první commit na vydávání (fastlane/release): %s %s\n", date10(m.FirstRelease), short(m.FirstRelSHA))
	}
	for i, t := range m.Releases {
		if i >= 10 {
			fmt.Fprintf(&b, "- …a %d dalších releasů\n", len(m.Releases)-10)
			break
		}
		fmt.Fprintf(&b, "- release %s %s %s\n", t.Tag, date10(t.Date), t.Name)
	}
	if len(m.Releases) == 0 {
		for i, t := range m.Tags {
			if i >= 10 {
				fmt.Fprintf(&b, "- …a %d dalších tagů\n", len(m.Tags)-10)
				break
			}
			fmt.Fprintf(&b, "- tag %s %s\n", t.Tag, date10(t.Date))
		}
	}
	var days []string
	for _, x := range m.BusiestDays {
		days = append(days, fmt.Sprintf("%s (%d)", x.Day, x.Commits))
	}
	fmt.Fprintf(&b, "- nejrušnější dny: %s\n", strings.Join(days, ", "))

	var readme *DocInfo
	var plans []DocInfo
	for i, doc := range d.Docs {
		up := strings.ToUpper(doc.Path)
		if readme == nil && strings.HasPrefix(up, "README") {
			readme = &d.Docs[i]
		}
		if strings.HasSuffix(up, "_PLAN.MD") {
			plans = append(plans, doc)
		}
	}
	if readme != nil {
		fmt.Fprintf(&b, "\n## README (%s, revizí %d)\n\n%s\n", readme.Path, readme.Revisions, readDoc(c, d, *readme, readmeLimit))
	}
	sort.Slice(plans, func(i, j int) bool { return plans[i].Last > plans[j].Last })
	if len(plans) > 0 {
		var names []string
		for _, p := range plans {
			names = append(names, fmt.Sprintf("%s (%s → %s, %d rev.)", p.Path, date10(p.First), date10(p.Last), p.Revisions))
		}
		fmt.Fprintf(&b, "\n## Plány (%d)\n%s\n", len(plans), "- "+strings.Join(names, "\n- "))
		for i, p := range plans {
			if i >= 3 {
				break
			}
			fmt.Fprintf(&b, "\n### %s\n\n%s\n", p.Path, planDigest(readDoc(c, d, p, 1<<20), planLimit))
		}
	}
	b.WriteString("\n## Vlastní commity po týdnech\n")
	b.WriteString(strings.Join(weekSubjects(c, d.Commits, subjLines), "\n"))
	b.WriteString("\n\n## Soubory s největším pohybem (počet commitů)\n")
	var ch []FileChurn
	_ = readJSON(filepath.Join(c.RawDir(r.Name), "churn.json"), &ch)
	for i, x := range ch {
		if i >= 15 {
			break
		}
		fmt.Fprintf(&b, "- %s (%d)\n", x.Path, x.Touches)
	}
	return b.String()
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

func date10(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return orDash(s)
}

func short(sha string) string {
	if len(sha) > 10 {
		return sha[:10]
	}
	return sha
}
