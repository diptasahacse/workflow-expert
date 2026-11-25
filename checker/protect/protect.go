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

// DefaultPatterns always apply; a project's workflow/protected-paths.yaml can
// only add to them. The installed kit lives under workflow/. Approved and
// superseded documents are protected by status (see the engine), not by path.
var DefaultPatterns = []string{
	"workflow/**",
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

// ParsePatterns parses the bytes of a protected-paths file. The effective list
// is DefaultPatterns plus the file's patterns: a file can only add protection.
// Empty data is valid; malformed content or the wrong shape is an error.
func ParsePatterns(data []byte) ([]string, error) {
	var f struct {
		Patterns []string `yaml:"patterns"`
	}
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", patternsPath, err)
	}
	out := append([]string(nil), DefaultPatterns...)
	seen := map[string]bool{}
	for _, d := range out {
		seen[strings.ToLower(d)] = true
	}
	for _, p := range f.Patterns {
		if !seen[strings.ToLower(p)] {
			seen[strings.ToLower(p)] = true
			out = append(out, p)
		}
	}
	return out, nil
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
	return ParsePatterns(data)
}
