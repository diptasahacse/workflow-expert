// Package protect decides which changed paths are protected and loads the
// protected-path patterns.
package protect

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"workflowkit/checker/pathglob"
)

// patternsPath is the project's pattern file, relative to the project root.
const patternsPath = "workflow/protected-paths.yaml"

// DefaultPatterns apply when a project has no workflow/protected-paths.yaml.
var DefaultPatterns = []string{
	"workflow/roles.yaml",
	"workflow/config.yaml",
	"workflow/protected-paths.yaml",
	"rules/**",
	"schemas/**",
	"checker/**",
	"docs/decisions/**",
}

// Matches reports whether the changed path is covered by pattern. Paths that
// could dodge protection (containing a ".." segment, or absolute) are always
// treated as protected.
func Matches(changed, pattern string) bool {
	p := strings.ReplaceAll(changed, `\`, "/")
	if strings.HasPrefix(p, "/") || (len(p) >= 2 && p[1] == ':') {
		return true
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return true
		}
	}
	return pathglob.Match(pattern, p)
}

// LoadPatterns reads <root>/workflow/protected-paths.yaml. A missing file
// yields DefaultPatterns; malformed content is an error.
func LoadPatterns(root string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(patternsPath)))
	if errors.Is(err, fs.ErrNotExist) {
		return append([]string(nil), DefaultPatterns...), nil
	}
	if err != nil {
		return nil, err
	}
	var f struct {
		Patterns []string `yaml:"patterns"`
	}
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", patternsPath, err)
	}
	if len(f.Patterns) == 0 {
		return nil, fmt.Errorf("%s: no patterns listed", patternsPath)
	}
	return f.Patterns, nil
}
