//go:build tools

// Package main pins dependencies that BRIEF-01 needs before any code imports them,
// so `go mod tidy` keeps them and agents without network can build offline.
// Delete this file once internal/fitx and internal/store import these packages.
package main

import (
	_ "github.com/muktihari/fit/decoder"
	_ "modernc.org/sqlite"
)
