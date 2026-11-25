// Package pathglob matches slash-separated paths against simple glob patterns.
package pathglob

import (
	"path"
	"strings"
)

func split(s string) []string {
	s = strings.ReplaceAll(s, `\`, "/")
	s = strings.ToLower(s)
	for strings.HasPrefix(s, "./") {
		s = s[2:]
	}
	var out []string
	for _, p := range strings.Split(s, "/") {
		if p != "" && p != "." {
			out = append(out, p)
		}
	}
	return out
}

// Match reports whether path matches pattern. Both are normalized (backslashes
// become slashes, case is ignored, a leading "./" is dropped). Matching is
// segment based: "**" matches zero or more whole segments, "*" matches within
// one segment, "?" matches one character of a segment.
func Match(pattern, p string) bool {
	return match(split(pattern), split(p))
}

func match(pat, segs []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			rest := pat[1:]
			for len(rest) > 0 && rest[0] == "**" {
				rest = rest[1:]
			}
			if len(rest) == 0 {
				return true
			}
			for i := 0; i <= len(segs); i++ {
				if match(rest, segs[i:]) {
					return true
				}
			}
			return false
		}
		if len(segs) == 0 {
			return false
		}
		if ok, err := path.Match(pat[0], segs[0]); err != nil || !ok {
			return false
		}
		pat, segs = pat[1:], segs[1:]
	}
	return len(segs) == 0
}
