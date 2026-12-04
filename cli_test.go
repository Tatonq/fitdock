package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionFlag(t *testing.T) {
	var out bytes.Buffer
	handled, code := runCLI([]string{"--version"}, &out)
	if !handled || code != 0 || !strings.HasPrefix(out.String(), "fitdock ") {
		t.Fatalf("handled=%v code=%d out=%q", handled, code, out.String())
	}
}

func TestNoFlagStartsGUI(t *testing.T) {
	if handled, _ := runCLI(nil, &bytes.Buffer{}); handled {
		t.Fatal("no args must fall through to the GUI")
	}
}

func TestSelftest(t *testing.T) {
	dir := filepath.Join("testdata", "local")
	if _, err := os.Stat(filepath.Join(dir, "2026-12-02-18-03-51.fit")); err != nil {
		t.Skip("fixtures not present")
	}
	var out bytes.Buffer
	_, code := runCLI([]string{"--selftest", dir}, &out)
	t.Log(out.String())
	if code != 0 {
		t.Fatalf("selftest exit %d", code)
	}
}

func TestSelftestEmptyFolderFails(t *testing.T) {
	var out bytes.Buffer
	if _, code := runCLI([]string{"--selftest", t.TempDir()}, &out); code == 0 {
		t.Fatalf("empty folder must fail: %s", out.String())
	}
}
