//go:build !production

package main

import "os"

// Wails runs the development build via go run from the project root.
func startupPaths() (workspace, installation string, err error) {
	dir, err := os.Getwd()
	// The go run executable uses a temporary path. Use the project directory
	// to keep each checkout's development log stable between runs.
	return dir, dir, err
}
