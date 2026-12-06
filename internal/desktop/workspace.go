package desktop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func WorkspaceFromExecutable() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("find Block executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	return workspaceForExecutable(path)
}

func workspaceForExecutable(path string) (string, error) {
	dir := filepath.Dir(path)
	if !systemInstallDirectory(dir) && checkDirectoryWritable(dir) == nil {
		return dir, nil
	}

	dir, err := userDataDirectory()
	if err != nil {
		return "", fmt.Errorf("find Block user data directory: %w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create Block user data directory: %w", err)
	}
	if err := checkDirectoryWritable(dir); err != nil {
		return "", fmt.Errorf("write to Block user data directory: %w", err)
	}
	return dir, nil
}

func systemInstallDirectory(dir string) bool {
	switch runtime.GOOS {
	case "darwin":
		contents := filepath.Dir(dir)
		bundle := filepath.Dir(contents)
		if filepath.Base(dir) == "MacOS" && filepath.Base(contents) == "Contents" && strings.EqualFold(filepath.Ext(bundle), ".app") {
			return true
		}
		return pathWithin("/Applications", dir) || pathWithin("/System/Applications", dir)
	case "windows":
		for _, key := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramW6432"} {
			if root := os.Getenv(key); filepath.IsAbs(root) && pathWithin(root, dir) {
				return true
			}
		}
	}
	return false
}

func pathWithin(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && filepath.IsLocal(relative)
}

func userDataDirectory() (string, error) {
	switch runtime.GOOS {
	case "windows":
		if local := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(local) {
			return filepath.Join(local, "Block"), nil
		}
		fallthrough
	case "darwin":
		dir, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(dir, "Block"), nil
	default:
		if data := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(data) {
			return filepath.Join(data, "block"), nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "share", "block"), nil
	}
}

func checkDirectoryWritable(dir string) error {
	file, err := os.CreateTemp(dir, ".block-write-*")
	if err != nil {
		return err
	}
	closeErr := file.Close()
	return errors.Join(closeErr, os.Remove(file.Name()))
}
