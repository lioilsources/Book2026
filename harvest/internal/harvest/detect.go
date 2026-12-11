package harvest

import (
	"fmt"
	"os"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

// Detector finds one technology in a repo (detectors.yaml).
type Detector struct {
	ID    string `yaml:"id"`
	Label string `yaml:"label"`
	Path  string `yaml:"path"`
	Dep   *struct {
		File     string `yaml:"file"`
		Contains string `yaml:"contains"`
	} `yaml:"dep"`
}

func LoadDetectors(p string) ([]Detector, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Detectors []Detector `yaml:"detectors"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	for _, d := range doc.Detectors {
		if d.ID == "" || (d.Path == "" && d.Dep == nil) {
			return nil, fmt.Errorf("%s: detector %q needs id and path or dep", p, d.ID)
		}
	}
	return doc.Detectors, nil
}

// MatchPath implements the three pattern forms documented in detectors.yaml.
func MatchPath(pattern, p string) bool {
	switch {
	case strings.HasSuffix(pattern, "/"):
		dir := strings.TrimSuffix(pattern, "/")
		parts := strings.Split(p, "/")
		if strings.Contains(dir, "/") {
			return strings.HasPrefix(p, pattern) || strings.Contains(p, "/"+pattern)
		}
		for _, seg := range parts[:len(parts)-1] {
			if ok, _ := path.Match(dir, seg); ok {
				return true
			}
		}
		return false
	case !strings.Contains(pattern, "/"):
		ok, _ := path.Match(pattern, path.Base(p))
		return ok
	default:
		ok, _ := path.Match(pattern, p)
		return ok
	}
}

// skipPath drops vendored and generated trees from detection and docs.
func skipPath(p string) bool {
	for _, s := range []string{"node_modules/", "vendor/", "Pods/", ".dart_tool/", "build/", "Library/PackageCache/", "third_party/"} {
		if strings.HasPrefix(p, s) || strings.Contains(p, "/"+s) {
			return true
		}
	}
	return false
}
