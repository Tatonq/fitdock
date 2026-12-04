package main

import (
	"fmt"
	"io"
	"os"

	"github.com/Tatonq/fitdock/internal/device"
	"github.com/Tatonq/fitdock/internal/store"
)

// Set at build time with -ldflags "-X main.version=... -X main.commit=... -X main.date=...".
var (
	version = "0.0.0-dev"
	commit  = "unknown"
	date    = "unknown"
)

// runCLI handles command-line flags before Wails starts, so they work without
// a display (CI). It reports whether a flag was handled and the exit code.
func runCLI(args []string, out io.Writer) (handled bool, code int) {
	if len(args) == 0 {
		return false, 0
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Fprintf(out, "fitdock %s (commit %s, built %s)\n", version, commit, date)
		return true, 0
	case "--selftest":
		if len(args) < 2 {
			fmt.Fprintln(out, "usage: fitdock --selftest <folder with .fit files>")
			return true, 2
		}
		return true, selftest(args[1], out)
	}
	return false, 0
}

// selftest imports a folder into a throwaway library twice and checks that
// decoding works and a second import adds nothing. It prints no GPS data.
func selftest(dir string, out io.Writer) int {
	tmp, err := os.MkdirTemp("", "fitdock-selftest-")
	if err != nil {
		fmt.Fprintln(out, "FAIL:", err)
		return 1
	}
	defer os.RemoveAll(tmp)
	s, err := store.Open(tmp)
	if err != nil {
		fmt.Fprintln(out, "FAIL: open store:", err)
		return 1
	}
	defer s.Close()

	first, err := device.ImportFolder(s, dir)
	if err != nil {
		fmt.Fprintln(out, "FAIL: import:", err)
		return 1
	}
	fmt.Fprintf(out, "first import: new=%d duplicate=%d failed=%d\n", first.New, first.Duplicate, first.Failed)
	for _, e := range first.Errors {
		fmt.Fprintln(out, "  failed:", e)
	}
	second, err := device.ImportFolder(s, dir)
	if err != nil {
		fmt.Fprintln(out, "FAIL: second import:", err)
		return 1
	}
	fmt.Fprintf(out, "second import: new=%d duplicate=%d failed=%d\n", second.New, second.Duplicate, second.Failed)

	ok := true
	if first.New == 0 {
		fmt.Fprintln(out, "FAIL: no activity imported")
		ok = false
	}
	if second.New != 0 || second.Duplicate != first.New {
		fmt.Fprintln(out, "FAIL: second import was not idempotent")
		ok = false
	}
	if !ok {
		return 1
	}
	fmt.Fprintln(out, "PASS")
	return 0
}
