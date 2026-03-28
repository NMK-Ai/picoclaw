// PicoClaw - Ultra-lightweight personal AI agent
// License: MIT
//
// Copyright (c) 2026 PicoClaw contributors

package pkg

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDefaultPicoclawHomeDir_ReadOnlyHome(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod read-only home is not portable on Windows")
	}
	t.Setenv("PICOCLAW_HOME", "")

	base := t.TempDir()
	roHome := filepath.Join(base, "rohome")
	if err := os.MkdirAll(roHome, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", roHome)
	if err := os.Chmod(roHome, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(roHome, 0o755) })

	got := DefaultPicoclawHomeDir()
	want := filepath.Join(os.TempDir(), "picoclaw-home")
	if got != want {
		t.Fatalf("DefaultPicoclawHomeDir() = %q, want %q (read-only $HOME should fall back to temp)", got, want)
	}
}
