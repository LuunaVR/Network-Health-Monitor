// Package networkhealthmonitor holds build metadata shared by the monitoring
// service and the VPS agent.
package networkhealthmonitor

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var version string

// Version returns the product version from the authoritative VERSION file.
func Version() string { return strings.TrimSpace(version) }
