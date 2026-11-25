// Package kit exposes files embedded from the workflow kit root.
package kit

import _ "embed"

// Version is the contents of the root VERSION file.
//
//go:embed VERSION
var Version string
