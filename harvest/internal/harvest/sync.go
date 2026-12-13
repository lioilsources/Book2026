package harvest

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Clone says where a repo's history lives and which ref is the published state.
// Ref always points at what GitHub has (origin), never at unpushed local work.
type Clone struct {
	Dir      string `json:"dir"`
	Ref      string `json:"ref"`
	Blobless bool   `json:"blobless"` // stats from --raw, no line counts, no blob reads in bulk
}

// SyncMap is run/sync.json (ignored: contains local paths).
type SyncMap map[string]Clone

func repoSlug(url string) string {
	u := strings.TrimSuffix(strings.TrimSpace(url), ".git")
	u = strings.ReplaceAll(u, ":", "/")
	parts := strings.Split(u, "/")
	if len(parts) < 2 {
		return ""
	}
	return strings.ToLower(parts[len(parts)-2] + "/" + parts[len(parts)-1])
}

// localClones maps owner/name → dir for clones directly under root (and one level deeper).
func localClones(ctx context.Context, root string) map[string]string {
	out := map[string]string{}
	var dirs []string
	for _, pat := range []string{"*", "*/*"} {
		m, _ := filepath.Glob(filepath.Join(root, pat, ".git"))
		dirs = append(dirs, m...)
	}
	for _, g := range dirs {
		dir := filepath.Dir(g)
		u, err := git(ctx, dir, "remote", "get-url", "origin")
		if err != nil {
			continue
		}
		slug := repoSlug(string(u))
		if _, dup := out[slug]; !dup && slug != "" {
			out[slug] = dir
		}
	}
	return out
}

func forEach[T any](items []T, workers int, fn func(T)) {
	if workers < 1 {
		workers = 1
	}
	ch := make(chan T)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for it := range ch {
				fn(it)
			}
		}()
	}
	for _, it := range items {
		ch <- it
	}
	close(ch)
	wg.Wait()
}

// Sync runs step 2: fetch local clones, blobless-clone the missing ones.
func Sync(ctx context.Context, c Config) error {
	repos, err := LoadRepos(c)
	if err != nil {
		return err
	}
	local := localClones(ctx, c.ReposRoot)
	if err := os.MkdirAll(c.CloneCache, 0o755); err != nil {
		return err
	}
	var mu sync.Mutex
	sm := SyncMap{}
	var failed []string
	forEach(repos, c.Workers, func(r Repo) {
		cl, err := syncOne(ctx, c, r, local[strings.ToLower(c.Owner+"/"+r.Name)])
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			slog.Warn("sync", "repo", r.Name, "err", err)
			failed = append(failed, r.Name)
			return
		}
		sm[r.Name] = cl
	})
	if err := writeJSON(filepath.Join(c.RunDir, "sync.json"), sm); err != nil {
		return err
	}
	slog.Info("sync", "ok", len(sm), "failed", len(failed), "failed_repos", failed)
	if len(failed) > 0 {
		return fmt.Errorf("%d repos failed to sync", len(failed))
	}
	return nil
}

func syncOne(ctx context.Context, c Config, r Repo, localDir string) (Clone, error) {
	if localDir != "" {
		if _, err := git(ctx, localDir, "fetch", "origin", "--tags", "--quiet"); err != nil {
			// A rewritten remote moves tags; never clobber the owner's local tags,
			// fetch branches only (tags feed metadata, not commits).
			if _, err2 := git(ctx, localDir, "fetch", "origin", "--no-tags", "--quiet"); err2 != nil {
				return Clone{}, err
			}
			slog.Warn("sync: tags not updated in local clone", "repo", r.Name, "err", err)
		}
		ref := "refs/remotes/origin/" + r.DefaultBranch
		if _, err := git(ctx, localDir, "rev-parse", "--verify", "--quiet", ref); err != nil {
			return Clone{}, fmt.Errorf("no %s in local clone: %w", ref, err)
		}
		promisor, _ := git(ctx, localDir, "config", "--get", "remote.origin.promisor")
		return Clone{Dir: localDir, Ref: ref, Blobless: strings.TrimSpace(string(promisor)) == "true"}, nil
	}
	dir, err := filepath.Abs(filepath.Join(c.CloneCache, r.Name+".git"))
	if err != nil {
		return Clone{}, err
	}
	if _, err := os.Stat(dir); err != nil {
		if _, err := git(ctx, ".", "clone", "--bare", "--quiet", "--filter=blob:none", r.URL+".git", dir); err != nil {
			return Clone{}, err
		}
	} else if _, err := git(ctx, dir, "fetch", "origin", "--quiet", "--tags", "+refs/heads/*:refs/heads/*"); err != nil {
		return Clone{}, err
	}
	return Clone{Dir: dir, Ref: "refs/heads/" + r.DefaultBranch, Blobless: true}, nil
}

func LoadSync(c Config) (SyncMap, error) {
	var sm SyncMap
	if err := readJSON(filepath.Join(c.RunDir, "sync.json"), &sm); err != nil {
		return nil, fmt.Errorf("load run/sync.json (run `bookharvest sync` first): %w", err)
	}
	return sm, nil
}
