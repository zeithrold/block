//go:build desktop && !production

package main

import "os"

// Wails runs the development build via go run from the project root.
func startupWorkspace() (string, error) { return os.Getwd() }
