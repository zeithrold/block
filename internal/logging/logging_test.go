package logging

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDesktopLogsSeparateInstallationsInUserDataDirectory(t *testing.T) {
	userDir, workspace := t.TempDir(), t.TempDir()
	t.Chdir(workspace)
	t.Setenv("HOME", userDir)
	t.Setenv("LOCALAPPDATA", userDir)
	t.Setenv("XDG_DATA_HOME", userDir)
	t.Setenv("BLOCK_LOG_LEVEL", "info")

	writeLog := func(installation, message string) {
		t.Helper()
		app, wails, closeLog := OpenDesktop(installation, io.Discard)
		app.Info(message)
		wails.Warn("Wails warning")
		if err := closeLog(); err != nil {
			t.Fatal(err)
		}
	}
	first := filepath.Join(workspace, "first", "block")
	second := filepath.Join(workspace, "second", "block")
	writeLog(first, "first start")
	writeLog(second, "second start")
	writeLog(first, "first restart")

	dataDir := filepath.Join(userDir, "block")
	switch runtime.GOOS {
	case "darwin":
		dataDir = filepath.Join(userDir, "Library", "Application Support", "Block")
	case "windows":
		dataDir = filepath.Join(userDir, "Block")
	}
	files, err := filepath.Glob(filepath.Join(dataDir, "logs", "block-*.jsonl"))
	if err != nil || len(files) != 2 {
		t.Fatalf("installation logs = %v, %v; want two files", files, err)
	}
	var firstLogs, secondLogs int
	for _, filename := range files {
		log, err := os.ReadFile(filename) // #nosec G304 -- filename is inside the test's temporary user data directory.
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(log, []byte(fmt.Sprintf(`"pid":%d`, os.Getpid()))) ||
			!bytes.Contains(log, []byte(`"component":"wails"`)) {
			t.Fatalf("log is missing the process ID or Wails records: %s", log)
		}
		hasFirst := bytes.Contains(log, []byte(`"msg":"first start"`))
		hasRestart := bytes.Contains(log, []byte(`"msg":"first restart"`))
		hasSecond := bytes.Contains(log, []byte(`"msg":"second start"`))
		switch {
		case hasFirst && hasRestart && !hasSecond:
			firstLogs++
		case hasSecond && !hasFirst && !hasRestart:
			secondLogs++
		default:
			t.Fatalf("wrong installation records in %q: %s", filename, log)
		}
	}
	if firstLogs != 1 || secondLogs != 1 {
		t.Fatalf("found %d first and %d second installation logs, want one each", firstLogs, secondLogs)
	}
	if _, err := os.Stat(filepath.Join(workspace, "logs")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("checking for a workspace log directory: %v", err)
	}
}
