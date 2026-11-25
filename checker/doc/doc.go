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
	"time"

	"gopkg.in/yaml.v3"

	"workflowkit/checker/finding"
)

var (
	ErrNoFrontMatter       = errors.New("no front matter")
	ErrUnclosedFrontMatter = errors.New("unclosed front matter")
	ErrBadYAML             = errors.New("invalid YAML in front matter")
	ErrFrontMatterTooLarge = errors.New("front matter larger than 1 MiB")
)

const (
	// MaxFrontMatterBytes bounds the front matter read from one document.
	MaxFrontMatterBytes = 1 << 20
	// maxNodes bounds the YAML nodes visited while converting front matter,
	// counting every alias expansion, so alias bombs fail fast.
	maxNodes = 100000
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
		if fm.Len() > MaxFrontMatterBytes {
			return Doc{}, ErrFrontMatterTooLarge
		}
		rest = after
	}
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(fm.String()), &root); err != nil {
		return Doc{}, fmt.Errorf("%w: %v", ErrBadYAML, err)
	}
	fields := map[string]any{}
	if len(root.Content) > 0 {
		if root.Content[0].Kind != yaml.MappingNode {
			return Doc{}, fmt.Errorf("%w: front matter is not a mapping", ErrBadYAML)
		}
		budget := maxNodes
		v, err := convert(root.Content[0], &budget)
		if err != nil {
			return Doc{}, fmt.Errorf("%w: %v", ErrBadYAML, err)
		}
		fields = v.(map[string]any)
	}
	return Doc{Path: p, Fields: fields, Body: rest}, nil
}

// LoadDirs loads every .md file under each of dirs (relative to root), skipping
// INDEX.md and README.md. Unparseable files become doc.parse findings.
func LoadDirs(root string, dirs []string) ([]Doc, []finding.Finding) {
	return LoadDirsFilter(root, dirs, nil)
}

// LoadDirsFilter is LoadDirs, but files for which skip(rel) is true (rel is the
// slash-separated path relative to root) are never read or parsed.
func LoadDirsFilter(root string, dirs []string, skip func(rel string) bool) ([]Doc, []finding.Finding) {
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
			rel = path.Clean(filepath.ToSlash(rel))
			if skip != nil && skip(rel) {
				return nil
			}
			paths = append(paths, rel)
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

// convert turns a YAML node into plain Go values. Dates become strings
// (2006-01-02, or RFC3339 when a time of day or zone is present) and floats
// keep their source text, so 1.10 does not become 1.1.
// budget is decremented for every node visited (aliases count each time they
// are expanded); running out is an error. Duplicate mapping keys, compared as
// strings, are an error. Merge keys (<<) are kept as literal keys.
func convert(n *yaml.Node, budget *int) (any, error) {
	*budget--
	if *budget < 0 {
		return nil, fmt.Errorf("more than %d YAML nodes after alias expansion", maxNodes)
	}
	switch n.Kind {
	case yaml.AliasNode:
		return convert(n.Alias, budget)
	case yaml.MappingNode:
		m := map[string]any{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i].Value
			if _, dup := m[k]; dup {
				return nil, fmt.Errorf("duplicate key %q", k)
			}
			v, err := convert(n.Content[i+1], budget)
			if err != nil {
				return nil, err
			}
			m[k] = v
		}
		return m, nil
	case yaml.SequenceNode:
		l := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			v, err := convert(c, budget)
			if err != nil {
				return nil, err
			}
			l = append(l, v)
		}
		return l, nil
	}
	switch n.ShortTag() {
	case "!!float":
		return n.Value, nil
	case "!!timestamp":
		var t time.Time
		if err := n.Decode(&t); err != nil {
			return nil, err
		}
		if t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 && t.Nanosecond() == 0 && t.Location() == time.UTC {
			return t.Format("2006-01-02"), nil
		}
		return t.Format(time.RFC3339Nano), nil
	}
	var v any
	if err := n.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}
