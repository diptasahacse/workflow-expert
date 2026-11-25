// Package kit exposes files embedded from the workflow kit root.
package kit

import "embed"

// Version is the contents of the root VERSION file.
//
//go:embed VERSION
var Version string

// Schemas holds the JSON Schema files, named like decision@1.json.
//
//go:embed schemas/*.json
var Schemas embed.FS

// Rules holds the declarative rule files, rules/<id>.yaml.
//
//go:embed rules/*.yaml
var Rules embed.FS

// RolesTable is the stage and size to roles table, stages/roles-table.yaml.
//
//go:embed stages/roles-table.yaml
var RolesTable []byte
