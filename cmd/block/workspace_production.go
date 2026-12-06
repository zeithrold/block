//go:build production

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/zeithrold/block/internal/desktop"
)

func startupPaths() (workspace, installation string, err error) {
	path, err := os.Executable()
	if err != nil {
		return "", "", fmt.Errorf("find Block executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	workspace, err = desktop.WorkspaceForExecutable(path)
	return workspace, path, err
}
