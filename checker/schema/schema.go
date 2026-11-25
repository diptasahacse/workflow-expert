// Package schema validates documents against the JSON Schemas embedded in the kit.
package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v5"

	kit "workflowkit"
	"workflowkit/checker/doc"
	"workflowkit/checker/finding"
)

var (
	nameRe    = regexp.MustCompile(`^[a-z][a-z0-9-]*@[0-9]+$`)
	quotedRe  = regexp.MustCompile(`'([^']*)'`)
	cacheMu   sync.Mutex
	cache     = map[string]*jsonschema.Schema{}
	errNoFile = errors.New("no such schema")
)

func fail(d doc.Doc, rule, loc, msg string) finding.Finding {
	return finding.Finding{RuleID: rule, Severity: finding.SevError, Location: loc, Message: msg, NextAction: finding.FixHere}
}

// compiled returns the compiled schema for a validated name, compiling lazily.
func compiled(name string) (*jsonschema.Schema, error) {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if s, ok := cache[name]; ok {
		return s, nil
	}
	data, err := kit.Schemas.ReadFile("schemas/" + name + ".json")
	if err != nil {
		return nil, errNoFile
	}
	url := "kit:///" + name + ".json"
	c := jsonschema.NewCompiler()
	if err := c.AddResource(url, bytes.NewReader(data)); err != nil {
		return nil, err
	}
	s, err := c.Compile(url)
	if err != nil {
		return nil, err
	}
	cache[name] = s
	return s, nil
}

// normalize converts time values to YYYY-MM-DD, recursively.
func normalize(v any) any {
	switch x := v.(type) {
	case time.Time:
		return x.Format("2006-01-02")
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = normalize(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = normalize(e)
		}
		return out
	}
	return v
}

// Validate checks d against the schema named by its schema field.
func Validate(d doc.Doc) []finding.Finding {
	raw, present := d.Fields["schema"]
	if !present || raw == nil {
		return []finding.Finding{fail(d, "schema.missing-version", d.Path, "front matter has no schema field (expected for example schema: decision@1)")}
	}
	name, ok := raw.(string)
	if !ok || !nameRe.MatchString(name) {
		return []finding.Finding{fail(d, "schema.unknown", d.Path+"#/schema", fmt.Sprintf("field schema has an invalid value %v", raw))}
	}
	s, err := compiled(name)
	if errors.Is(err, errNoFile) {
		return []finding.Finding{fail(d, "schema.unknown", d.Path+"#/schema", fmt.Sprintf("field schema names %q, which is not a known schema", name))}
	}
	if err != nil {
		return []finding.Finding{fail(d, "schema.invalid", d.Path+"#/schema", fmt.Sprintf("schema %q cannot be compiled: %v", name, err))}
	}
	b, err := json.Marshal(normalize(d.Fields))
	if err != nil {
		return []finding.Finding{fail(d, "schema.invalid", d.Path+"#", fmt.Sprintf("front matter cannot be converted to JSON: %v", err))}
	}
	var inst any
	if err := json.Unmarshal(b, &inst); err != nil {
		return []finding.Finding{fail(d, "schema.invalid", d.Path+"#", fmt.Sprintf("front matter cannot be converted to JSON: %v", err))}
	}
	verr := s.Validate(inst)
	if verr == nil {
		return nil
	}
	var ve *jsonschema.ValidationError
	if !errors.As(verr, &ve) {
		return []finding.Finding{fail(d, "schema.invalid", d.Path+"#", verr.Error())}
	}
	var out []finding.Finding
	collect(d, ve, &out)
	return out
}

func collect(d doc.Doc, e *jsonschema.ValidationError, out *[]finding.Finding) {
	if len(e.Causes) > 0 {
		for _, c := range e.Causes {
			collect(d, c, out)
		}
		return
	}
	if strings.HasSuffix(e.KeywordLocation, "/required") {
		for _, m := range quotedRe.FindAllStringSubmatch(e.Message, -1) {
			prop := m[1]
			*out = append(*out, fail(d, "schema.invalid", d.Path+"#"+e.InstanceLocation+"/"+prop,
				fmt.Sprintf("required field %s is missing", prop)))
		}
		return
	}
	loc := e.InstanceLocation
	field := "front matter"
	if loc != "" {
		field = "field " + strings.TrimPrefix(loc, "/")
	}
	*out = append(*out, fail(d, "schema.invalid", d.Path+"#"+loc, fmt.Sprintf("%s is invalid: %s", field, e.Message)))
}
