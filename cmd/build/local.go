package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
)

func runLocal(ctx context.Context, dev bool) error {
	dir := "desktop-local"
	options := []string{"-tags", "production"}
	if dev {
		dir = "desktop-dev"
		options = nil
	}
	output, err := filepath.Abs(filepath.Join("dist", dir))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(output, 0o750); err != nil {
		return err
	}
	name := "block"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	executable := filepath.Join(output, name)
	build := desktopBuild{ctx: ctx, targetOS: runtime.GOOS}
	if err := build.buildExecutable(runtime.GOARCH, executable, options...); err != nil {
		return err
	}
	return execute(ctx, nil, executable)
}
