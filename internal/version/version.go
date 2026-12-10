// Package version holds the build version.
package version

// Version is set at build time from the VERSION file (see Makefile).
var Version = "dev"

// String returns the version shown to clients.
func String() string {
	return "netline-" + Version
}
