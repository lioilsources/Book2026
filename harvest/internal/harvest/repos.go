package harvest

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Repo is one public, non-fork repository in the book window.
type Repo struct {
	Name          string `json:"name"`
	CreatedAt     string `json:"created_at"`
	PushedAt      string `json:"pushed_at"`
	Language      string `json:"language,omitempty"`
	Description   string `json:"description,omitempty"`
	URL           string `json:"url"`
	DefaultBranch string `json:"default_branch"`
}

type ghRepo struct {
	Name             string                 `json:"name"`
	CreatedAt        string                 `json:"createdAt"`
	PushedAt         string                 `json:"pushedAt"`
	IsPrivate        bool                   `json:"isPrivate"`
	IsFork           bool                   `json:"isFork"`
	Description      string                 `json:"description"`
	URL              string                 `json:"url"`
	PrimaryLanguage  *struct{ Name string } `json:"primaryLanguage"`
	DefaultBranchRef *struct{ Name string } `json:"defaultBranchRef"`
}

// FilterRepos applies D2 and D4: no forks, no private repos, pushed inside the window.
// It returns the kept repos and the private names (for scrub only).
func FilterRepos(all []ghRepo, since time.Time) (kept []Repo, private []string) {
	for _, r := range all {
		if r.IsPrivate {
			private = append(private, r.Name)
			continue
		}
		if r.IsFork {
			continue
		}
		pushed, err := time.Parse(time.RFC3339, r.PushedAt)
		if err != nil || pushed.Before(since) {
			continue
		}
		rp := Repo{Name: r.Name, CreatedAt: r.CreatedAt, PushedAt: r.PushedAt,
			Description: r.Description, URL: r.URL, DefaultBranch: "main"}
		if r.PrimaryLanguage != nil {
			rp.Language = r.PrimaryLanguage.Name
		}
		if r.DefaultBranchRef != nil && r.DefaultBranchRef.Name != "" {
			rp.DefaultBranch = r.DefaultBranchRef.Name
		}
		kept = append(kept, rp)
	}
	sort.Slice(kept, func(i, j int) bool { return strings.ToLower(kept[i].Name) < strings.ToLower(kept[j].Name) })
	sort.Strings(private)
	return kept, private
}

// Repos runs step 1: gh repo list → data/repos.json (+ data/private_names.txt, ignored).
func Repos(ctx context.Context, c Config) error {
	out, err := run(ctx, ".", "gh", "repo", "list", c.Owner, "--limit", "300", "--json",
		"name,createdAt,pushedAt,isPrivate,isFork,primaryLanguage,description,url,defaultBranchRef")
	if err != nil {
		return err
	}
	var all []ghRepo
	if err := json.Unmarshal(out, &all); err != nil {
		return fmt.Errorf("parse gh output: %w", err)
	}
	kept, private := FilterRepos(all, c.Since)
	if err := writeJSON(filepath.Join(c.DataDir, "repos.json"), kept); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(c.DataDir, "private_names.txt"), []byte(strings.Join(private, "\n")+"\n"), 0o600); err != nil {
		return err
	}
	slog.Info("repos", "total", len(all), "kept", len(kept), "private_skipped", len(private))
	return nil
}

func LoadRepos(c Config) ([]Repo, error) {
	var rs []Repo
	if err := readJSON(filepath.Join(c.DataDir, "repos.json"), &rs); err != nil {
		return nil, fmt.Errorf("load repos.json (run `bookharvest repos` first): %w", err)
	}
	return rs, nil
}
