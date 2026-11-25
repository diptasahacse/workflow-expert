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
