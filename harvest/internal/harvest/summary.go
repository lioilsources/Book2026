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

// SummaryMaxLines is the cap from §6.2 step 7: this is what the main session reads.
const SummaryMaxLines = 150

// Summary runs step 7: data/raw/_summary.md.
func Summary(c Config) error {
	repos, err := LoadRepos(c)
	if err != nil {
		return err
	}
	all, err := LoadAll(c)
	if err != nil {
		return err
	}
	sweeps, inSweep := DetectSweeps(c, all)
	md := BuildSummary(c, repos, all, sweeps, inSweep)
	p := filepath.Join(c.DataDir, "raw", "_summary.md")
	if err := os.WriteFile(p, []byte(md), 0o644); err != nil {
		return err
	}
	slog.Info("summary", "path", p, "lines", strings.Count(md, "\n"))
	return nil
}

func BuildSummary(c Config, repos []Repo, all []*RepoData, sweeps []Sweep, inSweep map[string]bool) string {
	var lines []string
	add := func(f string, a ...any) { lines = append(lines, fmt.Sprintf(f, a...)) }

	type stat struct {
		d                    *RepoData
		win, total, sweepWin int
	}
	var stats []stat
	months := map[string]int{}
	activeWeeks := map[string]bool{}
	var totalWin, totalAll, claude, claudeWin, sweepCommits, withRelease, blobless, foreign int
	for _, d := range all {
		s := stat{d: d, total: len(d.Commits)}
		for _, cm := range d.Commits {
			t, err := time.Parse(time.RFC3339, cm.Date)
			if err != nil || !c.InRange(t) {
				continue
			}
			if !IsOwn(cm) {
				foreign++
				continue
			}
			s.win++
			if inSweep[d.Repo.Name+"@"+cm.SHA] {
				s.sweepWin++
				continue
			}
			months[cm.Date[:7]]++
			wk, _ := isoWeek(t)
			activeWeeks[wk] = true
			for _, a := range cm.CoAuthors {
				if strings.Contains(strings.ToLower(a), "claude") {
					claudeWin++
					break
				}
			}
		}
		totalWin += s.win
		totalAll += s.total
		sweepCommits += s.sweepWin
		claude += d.Milestones.ClaudeCoauth
		if len(d.Milestones.Releases) > 0 || len(d.Milestones.Tags) > 0 {
			withRelease++
		}
		if d.Milestones.Blobless {
			blobless++
		}
		stats = append(stats, s)
	}

	add("# Souhrn Tier 0 (GitHub) — %s až %s", c.Since.Format("2006-01-02"), c.Until.Format("2006-01-02"))
	add("")
	add("Generuje `bookharvest summary`. Jen veřejná repa bez forků s pushem v okně (D2, D4).")
	add("")
	add("## Součty")
	add("- rep v rozsahu: %d, s daty: %d (%d z klonu bez blobů)", len(repos), len(all), blobless)
	add("- commitů v okně: %d (z toho %d v %d hromadných zásazích), celkem v historii: %d", totalWin, sweepCommits, len(sweeps), totalAll)
	add("- cizích a botích commitů v okně (nezapočítané): %d", foreign)
	add("- aktivních týdnů: %d", len(activeWeeks))
	if totalWin-sweepCommits > 0 {
		add("- commitů v okně s Claude v Co-Authored-By (bez sweepů): %d (%.0f %%)", claudeWin, 100*float64(claudeWin)/float64(totalWin-sweepCommits))
	}
	add("- rep s tagem nebo releasem: %d", withRelease)
	add("")
	add("## Commity po měsících (bez sweepů)")
	var ms []string
	for m := range months {
		ms = append(ms, m)
	}
	sort.Strings(ms)
	maxM := 1
	for _, m := range ms {
		if months[m] > maxM {
			maxM = months[m]
		}
	}
	for _, m := range ms {
		add("- %s %5d %s", m, months[m], strings.Repeat("█", (months[m]*30+maxM-1)/maxM))
	}
	add("")
	add("## Top 20 rep podle commitů v okně (bez sweepů)")
	add("| repo | commity | první | poslední | jazyk | technologie |")
	add("|---|---|---|---|---|---|")
	sort.Slice(stats, func(i, j int) bool {
		a, b := stats[i].win-stats[i].sweepWin, stats[j].win-stats[j].sweepWin
		return a > b || (a == b && stats[i].d.Repo.Name < stats[j].d.Repo.Name)
	})
	for i, s := range stats {
		if i >= 20 {
			break
		}
		var tech []string
		for _, sg := range s.d.Signals {
			if sg.AtHead && len(tech) < 4 && !strings.HasPrefix(sg.ID, "claude") && sg.ID != "plan-md" && sg.ID != "makefile" && sg.ID != "gha" {
				tech = append(tech, sg.Label)
			}
		}
		add("| %s | %d | %s | %s | %s | %s |", s.d.Repo.Name, s.win-s.sweepWin, date10(s.d.Milestones.FirstOwn), date10(s.d.Milestones.LastCommit), orDash(s.d.Repo.Language), strings.Join(tech, ", "))
	}
	add("")
	add("## Hromadné zásahy (≥ %d rep ve stejné hodině, UTC)", SweepMinRepos)
	for i, s := range sweeps {
		if i >= 15 {
			add("- …a %d dalších (data/sweeps.json)", len(sweeps)-15)
			break
		}
		add("- %s: %d rep, %d commitů, „%s“", s.Hour, s.Repos, s.Commits, firstOr(s.Subjects))
	}
	add("")
	add("## Anomálie")
	var noReadme, noWin, noData []string
	have := map[string]bool{}
	for _, s := range stats {
		have[s.d.Repo.Name] = true
		hasReadme := false
		for _, doc := range s.d.Docs {
			if strings.HasPrefix(strings.ToUpper(doc.Path), "README") {
				hasReadme = true
			}
		}
		if !hasReadme {
			noReadme = append(noReadme, s.d.Repo.Name)
		}
		if s.win == 0 {
			noWin = append(noWin, s.d.Repo.Name)
		} else if s.win == s.sweepWin {
			noWin = append(noWin, s.d.Repo.Name+" (jen sweepy)")
		}
	}
	for _, r := range repos {
		if !have[r.Name] {
			noData = append(noData, r.Name)
		}
	}
	sort.Strings(noReadme)
	sort.Strings(noWin)
	add("- bez README (%d): %s", len(noReadme), joinCap(noReadme, 30))
	add("- bez vlastních commitů v okně (%d): %s", len(noWin), joinCap(noWin, 30))
	add("- bez dat z extract (%d): %s", len(noData), joinCap(noData, 30))
	if len(lines) > SummaryMaxLines {
		lines = append(lines[:SummaryMaxLines-1], "…(zkráceno na 150 řádků)")
	}
	return strings.Join(lines, "\n") + "\n"
}

func joinCap(s []string, n int) string {
	if len(s) == 0 {
		return "—"
	}
	if len(s) > n {
		return strings.Join(s[:n], ", ") + fmt.Sprintf(" …(+%d)", len(s)-n)
	}
	return strings.Join(s, ", ")
}
