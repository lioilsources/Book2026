// Package harvest implements Tier 0 of the book pipeline (KNIHA_PLAN §6.2):
// deterministic collection from GitHub and git history, zero LLM tokens.
package harvest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Config holds paths and the data window (D2).
type Config struct {
	Owner      string    // GitHub account
	ReposRoot  string    // folder with the user's local clones
	CloneCache string    // blobless clones of repos missing locally
	DataDir    string    // data/ (committed parts + ignored raw/)
	RunDir     string    // run/ (ignored: sync map, scrub reports)
	BookDir    string    // book/ (scrubbed before every build)
	Detectors  string    // detectors.yaml
	Since      time.Time // inclusive
	Until      time.Time // inclusive (end of day)
	Workers    int
	Force      bool     // ignore the repo@HEAD cache
	D4File     string   // harvest/d4.yaml: Ol1n's D4 decisions
	OwnAuthors []string // lowercase name fragments of Ol1n and his agents (OWN_AUTHORS in .env)
}

// DefaultOwnAuthors are always "own"; real names come from OWN_AUTHORS, never from code.
var DefaultOwnAuthors = []string{"lioilsources", "ol1n", "claude", "codex"}

// AuthorKind classifies a commit author without storing the name.
func (c Config) AuthorKind(name, email string) string {
	n, e := strings.ToLower(name), strings.ToLower(email)
	if strings.Contains(n, "[bot]") || strings.Contains(e, "[bot]") {
		return "bot"
	}
	for _, a := range append(DefaultOwnAuthors, c.OwnAuthors...) {
		if a != "" && (strings.Contains(n, a) || strings.Contains(e, a)) {
			return "own"
		}
	}
	return "other"
}

// InRange reports whether t falls in the book window.
func (c Config) InRange(t time.Time) bool {
	return !t.Before(c.Since) && t.Before(c.Until.AddDate(0, 0, 1))
}

func (c Config) RawDir(repo string) string { return filepath.Join(c.DataDir, "raw", repo) }

// run executes a command and returns stdout; stderr is folded into the error.
func run(ctx context.Context, dir string, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	// Never prompt (credentials, lazy fetch confirmations).
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	return run(ctx, dir, "git", args...)
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func truncRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func parseTime(s string) (time.Time, error) { return time.Parse(time.RFC3339, s) }
