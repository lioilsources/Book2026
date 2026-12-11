package harvest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// WeekPrompt asks for the two-sentence weekly digest (§6.4 "Týdenní shrnutí").
const WeekPrompt = `Jsi kronikář. Ze statistik jednoho týdne napiš přesně dvě věty česky: co se ten týden dělo.
Používej jen to, co je v podkladech; nic nevymýšlej a nehodnoť. Názvy repozitářů piš přesně.
Piš neosobně ve třetí osobě (ne „jsem“, ne „jsi“). Nezačínej označením týdne ani počtem commitů,
ty stojí v řádku zvlášť; začni rovnou tím, co se dělo. Hromadné zásahy napříč repy (sweepy) zmiň
jen jednou a stručně. Dvě věty znamenají dvě tečky. Výstup: pouze JSON {"summary": "..."}.`

const weekHint = `Schéma: {"summary": "dvě věty, nejvýš 60 slov"}`

type weekEntry struct {
	Hash    string `json:"hash"`
	Model   string `json:"model"`
	Summary string `json:"summary"`
}

var sentenceEnd = regexp.MustCompile(`[.!?…](\s|$)`)

// weekInput is a compact view of one week for the model.
func weekInput(w Week) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Týden %s (%s až %s): %d vlastních commitů", w.Week, w.From, w.To, w.Commits)
	if w.SweepCommits > 0 {
		fmt.Fprintf(&b, ", navíc %d commitů v hromadných zásazích", w.SweepCommits)
	}
	b.WriteString(".\n")
	var act []string
	for i, a := range w.ActiveRepos {
		if i >= 8 {
			act = append(act, fmt.Sprintf("…a %d dalších", len(w.ActiveRepos)-8))
			break
		}
		act = append(act, fmt.Sprintf("%s (%d)", a.Repo, a.Commits))
	}
	fmt.Fprintf(&b, "Aktivní repa: %s\n", strings.Join(act, ", "))
	if len(w.NewRepos) > 0 {
		fmt.Fprintf(&b, "Nová repa: %s\n", strings.Join(w.NewRepos, ", "))
	}
	for _, t := range w.FirstTech {
		fmt.Fprintf(&b, "Poprvé technologie: %s (v %s)\n", t.Label, t.Repo)
	}
	for _, s := range w.Sweeps {
		fmt.Fprintf(&b, "Hromadný zásah: %s\n", s)
	}
	b.WriteString("Vybrané commit zprávy:\n")
	for _, s := range w.TopSubjects {
		fmt.Fprintf(&b, "- %s %s: %s\n", s.Date, s.Repo, s.Subject)
	}
	return b.String()
}

// Weeks writes data/weeks.md with two sentences per week; cached per week by input hash + model.
func Weeks(ctx context.Context, c Config, be Backend) error {
	files, err := filepath.Glob(filepath.Join(c.DataDir, "weeks", "*.json"))
	if err != nil {
		return err
	}
	sort.Strings(files)
	cachePath := filepath.Join(c.DataDir, "weeks_summaries.json")
	cache := map[string]weekEntry{}
	_ = readJSON(cachePath, &cache)
	var weeks []Week
	for _, f := range files {
		var w Week
		if err := readJSON(f, &w); err != nil {
			return err
		}
		weeks = append(weeks, w)
	}
	schema := map[string]any{"type": "object", "properties": map[string]any{"summary": map[string]any{"type": "string"}},
		"required": []string{"summary"}, "additionalProperties": false}
	var done, failed int
	for _, w := range weeks {
		in := weekInput(w)
		h := sha256.Sum256([]byte(WeekPrompt + in))
		hash := hex.EncodeToString(h[:8])
		if e, ok := cache[w.Week]; ok && e.Hash == hash && e.Model == be.Model() {
			continue
		}
		var summary string
		var lastErr string
		for attempt := 0; attempt < 3 && summary == ""; attempt++ {
			user := "Podklady:\n" + in
			if lastErr != "" {
				user += "\nPředchozí pokus neprošel: " + lastErr
			}
			text, _, _, err := be.Complete(ctx, Request{System: WeekPrompt, User: user, SchemaName: "week", Schema: schema, SchemaHint: weekHint, MaxTokens: 400})
			if err != nil {
				return fmt.Errorf("week %s: %w", w.Week, err)
			}
			var r struct{ Summary string }
			if err := json.Unmarshal([]byte(extractJSON(text)), &r); err != nil {
				lastErr = "výstup není JSON"
				continue
			}
			s := strings.TrimSpace(r.Summary)
			switch n := len(sentenceEnd.FindAllString(s+" ", -1)); {
			case s == "":
				lastErr = "prázdné shrnutí"
			case n > 2:
				lastErr = fmt.Sprintf("má %d vět, chci dvě", n)
			case words(s) > 60:
				lastErr = fmt.Sprintf("má %d slov, chci nejvýš 60", words(s))
			default:
				summary = s
			}
		}
		if summary == "" {
			failed++
			slog.Warn("week summary invalid", "week", w.Week, "err", lastErr)
			continue
		}
		cache[w.Week] = weekEntry{Hash: hash, Model: be.Model(), Summary: summary}
		done++
		if err := writeJSON(cachePath, cache); err != nil {
			return err
		}
	}
	var b strings.Builder
	b.WriteString("# Týdny: co se dělo (Tier 1, generováno)\n\n")
	for _, w := range weeks {
		e, ok := cache[w.Week]
		if !ok {
			continue
		}
		fmt.Fprintf(&b, "- **%s** (%s → %s, %d commitů): %s\n", w.Week, w.From[5:], w.To[5:], w.Commits, e.Summary)
	}
	if err := os.WriteFile(filepath.Join(c.DataDir, "weeks.md"), []byte(b.String()), 0o644); err != nil {
		return err
	}
	slog.Info("weeks", "summarized", done, "failed", failed, "total", len(weeks))
	if failed > 0 {
		return fmt.Errorf("%d week summaries failed validation", failed)
	}
	return nil
}
