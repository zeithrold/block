package desktop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/zeithrold/block/internal/userdata"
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

	dir, err := userdata.Dir()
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

func checkDirectoryWritable(dir string) error {
	file, err := os.CreateTemp(dir, ".block-write-*")
	if err != nil {
		return err
	}
	closeErr := file.Close()
	return errors.Join(closeErr, os.Remove(file.Name()))
}
