// PicoClaw - Ultra-lightweight personal AI agent
// License: MIT
//
// Copyright (c) 2026 PicoClaw contributors

package pkg

import (
	"os"
	"path/filepath"
)

// DefaultPicoclawHomeDir returns the picoclaw data root (normally ~/.picoclaw) when
// PICOCLAW_HOME is not set. Callers must check PICOCLAW_HOME first.
//
// If $HOME is missing, not a directory, or not writable (typical when $HOME points at
// a read-only factory image), it falls back to filepath.Join(os.TempDir(), "picoclaw-home").
// On many embedded Linux images /tmp is still on a writable partition even when /system is ro.
//
// If $HOME does not exist but its parent directory is writable, it still returns
// $HOME/.picoclaw so MkdirAll can create the tree on first use (matches legacy behavior).
func DefaultPicoclawHomeDir() string {
	userHome, err := os.UserHomeDir()
	if err != nil || userHome == "" {
		return filepath.Join(os.TempDir(), "picoclaw-home")
	}
	candidate := filepath.Join(userHome, DefaultPicoClawHome)

	fi, statErr := os.Stat(userHome)
	if statErr != nil {
		if os.IsNotExist(statErr) {
			parent := filepath.Dir(userHome)
			if parent != userHome && dirWritable(parent) {
				return candidate
			}
		}
		return filepath.Join(os.TempDir(), "picoclaw-home")
	}
	if !fi.IsDir() {
		return filepath.Join(os.TempDir(), "picoclaw-home")
	}
	if dirWritable(userHome) {
		return candidate
	}
	return filepath.Join(os.TempDir(), "picoclaw-home")
}
