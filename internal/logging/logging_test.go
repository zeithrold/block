package logging

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDesktopLogUsesUserDataDirectory(t *testing.T) {
	userDir, workspace := t.TempDir(), t.TempDir()
	t.Chdir(workspace)
	t.Setenv("HOME", userDir)
	t.Setenv("LOCALAPPDATA", userDir)
	t.Setenv("XDG_DATA_HOME", userDir)
	t.Setenv("BLOCK_LOG_LEVEL", "info")

	app, _, closeLog := OpenDesktop(io.Discard)
	app.Info("Starting Block")
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}

	dataDir := filepath.Join(userDir, "block")
	switch runtime.GOOS {
	case "darwin":
		dataDir = filepath.Join(userDir, "Library", "Application Support", "Block")
	case "windows":
		dataDir = filepath.Join(userDir, "Block")
	}
	filename := filepath.Join(dataDir, "logs", "block.jsonl")
	log, err := os.ReadFile(filename) // #nosec G304 -- filename is inside the test's temporary user data directory.
	if err != nil || !bytes.Contains(log, []byte(`"msg":"Starting Block"`)) {
		t.Fatalf("read %q: %s, %v", filename, log, err)
	}
	if _, err := os.Stat(filepath.Join(workspace, "logs")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("checking for a workspace log directory: %v", err)
	}
}
