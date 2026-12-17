// Package version exposes build version information to binaries and health checks.
package version

import "runtime"

var (
	Version   = "0.2.0-dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

// String returns the semantic version of this build.
func String() string {
	return Version
}

// GoVersion returns the Go toolchain version used to build the binary.
func GoVersion() string {
	return runtime.Version()
}
