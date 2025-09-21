package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsLidClosed(t *testing.T) {
	dir := t.TempDir()
	openPath := filepath.Join(dir, "LID0", "state")
	closedPath := filepath.Join(dir, "LID1", "state")

	if err := os.MkdirAll(filepath.Dir(openPath), 0o755); err != nil {
		t.Fatalf("failed to create dirs: %v", err)
	}
	if err := os.WriteFile(openPath, []byte("state: open"), 0o644); err != nil {
		t.Fatalf("failed to write open state: %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(closedPath), 0o755); err != nil {
		t.Fatalf("failed to create dirs: %v", err)
	}
	if err := os.WriteFile(closedPath, []byte("state: closed"), 0o644); err != nil {
		t.Fatalf("failed to write closed state: %v", err)
	}

	t.Setenv(lidStateEnvKey, openPath+":"+closedPath)

	closed, err := isLidClosed()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !closed {
		t.Fatalf("expected lid to be closed")
	}

	t.Setenv(lidStateEnvKey, openPath)
	closed, err = isLidClosed()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if closed {
		t.Fatalf("expected lid to be open")
	}
}
