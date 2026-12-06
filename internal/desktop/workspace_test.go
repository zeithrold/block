package desktop

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestExecutableWorkspace(t *testing.T) {
	base := t.TempDir()
	userDir := filepath.Join(base, "user")
	t.Setenv("HOME", userDir)
	t.Setenv("LOCALAPPDATA", userDir)
	t.Setenv("XDG_DATA_HOME", userDir)
	fallback := filepath.Join(userDir, "block")
	switch runtime.GOOS {
	case "darwin":
		fallback = filepath.Join(userDir, "Library", "Application Support", "Block")
	case "windows":
		fallback = filepath.Join(userDir, "Block")
	}

	assertWorkspace := func(executable, want string) {
		t.Helper()
		got, err := workspaceForExecutable(executable)
		if err != nil || got != want {
			t.Fatalf("workspace = %q, %v; want %q", got, err, want)
		}
	}

	portable := t.TempDir()
	assertWorkspace(filepath.Join(portable, "block"), portable)
	if entries, err := os.ReadDir(portable); err != nil || len(entries) != 0 {
		t.Fatalf("portable directory after write probe = %v, %v", entries, err)
	}

	assertWorkspace(filepath.Join(base, "missing", "block"), fallback)
	if info, err := os.Stat(fallback); err != nil || !info.IsDir() {
		t.Fatalf("user data directory was not created: %v", err)
	}

	switch runtime.GOOS {
	case "darwin":
		bundle := filepath.Join(base, "Block.app", "Contents", "MacOS")
		if err := os.MkdirAll(bundle, 0o700); err != nil {
			t.Fatal(err)
		}
		assertWorkspace(filepath.Join(bundle, "Block"), fallback)
	case "windows":
		programFiles := t.TempDir()
		t.Setenv("ProgramFiles", programFiles)
		assertWorkspace(filepath.Join(programFiles, "Block.exe"), fallback)
		roaming := t.TempDir()
		t.Setenv("LOCALAPPDATA", "")
		t.Setenv("APPDATA", roaming)
		assertWorkspace(filepath.Join(programFiles, "Block.exe"), filepath.Join(roaming, "Block"))
	}
}
