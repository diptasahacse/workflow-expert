// Package doc parses Markdown documents with YAML front matter and loads them from disk.
package doc

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"workflowkit/checker/finding"
)

var (
	ErrNoFrontMatter       = errors.New("no front matter")
	ErrUnclosedFrontMatter = errors.New("unclosed front matter")
	ErrBadYAML             = errors.New("invalid YAML in front matter")
)

// Doc is a parsed document.
type Doc struct {
	Path   string
	Fields map[string]any
	Body   string
}

func scalar(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

// String returns the field as a string, or "" if missing or nil.
func (d Doc) String(key string) string { return scalar(d.Fields[key]) }

// Strings returns the field as a string list, or nil if missing or not a list.
func (d Doc) Strings(key string) []string {
	l, ok := d.Fields[key].([]any)
	if !ok {
		return nil
	}
	out := make([]string, len(l))
	for i, v := range l {
		out[i] = scalar(v)
	}
	return out
}

func isDelim(line string) bool {
	return strings.TrimRight(line, " \t") == "---"
}

// Parse splits data into YAML front matter and body.
func Parse(p string, data []byte) (Doc, error) {
	s := strings.TrimPrefix(string(data), "\xef\xbb\xbf")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	first, rest, _ := strings.Cut(s, "\n")
	if !isDelim(first) {
		return Doc{}, ErrNoFrontMatter
	}
	var fm strings.Builder
	for {
		if rest == "" {
			return Doc{}, ErrUnclosedFrontMatter
		}
		line, after, found := strings.Cut(rest, "\n")
		if isDelim(line) {
			rest = after
			break
		}
		if !found {
			return Doc{}, ErrUnclosedFrontMatter
		}
		fm.WriteString(line)
		fm.WriteByte('\n')
		rest = after
	}
	fields := map[string]any{}
	if err := yaml.Unmarshal([]byte(fm.String()), &fields); err != nil {
		return Doc{}, fmt.Errorf("%w: %v", ErrBadYAML, err)
	}
	if fields == nil {
		fields = map[string]any{}
	}
	return Doc{Path: p, Fields: fields, Body: rest}, nil
}

// LoadDirs loads every .md file under each of dirs (relative to root), skipping
// INDEX.md and README.md. Unparseable files become doc.parse findings.
func LoadDirs(root string, dirs []string) ([]Doc, []finding.Finding) {
	var paths []string
	for _, d := range dirs {
		base := filepath.Join(root, filepath.FromSlash(d))
		_ = filepath.WalkDir(base, func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return nil
			}
			name := e.Name()
			if !strings.HasSuffix(name, ".md") || name == "INDEX.md" || name == "README.md" {
				return nil
			}
			rel, rerr := filepath.Rel(root, p)
			if rerr != nil {
				return nil
			}
			paths = append(paths, path.Clean(filepath.ToSlash(rel)))
			return nil
		})
	}
	sort.Strings(paths)
	var docs []Doc
	var bad []finding.Finding
	for i, rel := range paths {
		if i > 0 && paths[i-1] == rel {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err == nil {
			var d Doc
			if d, err = Parse(rel, data); err == nil {
				docs = append(docs, d)
				continue
			}
		}
		bad = append(bad, finding.Finding{
			RuleID:     "doc.parse",
			Severity:   finding.SevError,
			Location:   rel,
			Message:    fmt.Sprintf("cannot parse document: %v", err),
			NextAction: finding.FixHere,
		})
	}
	return docs, bad
}
