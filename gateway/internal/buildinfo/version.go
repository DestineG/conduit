// Package buildinfo provides the gateway's release version.
package buildinfo

import "strings"

// Version can be overridden at link time with -ldflags -X.
var Version = "3.6.1"

// DisplayVersion returns the release label or "dev" for an unversioned build.
func DisplayVersion() string {
	if v := strings.TrimSpace(Version); v != "" {
		return v
	}
	return "dev"
}
