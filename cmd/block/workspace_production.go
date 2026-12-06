//go:build production

package main

import "github.com/zeithrold/block/internal/desktop"

func startupWorkspace() (string, error) { return desktop.WorkspaceFromExecutable() }
