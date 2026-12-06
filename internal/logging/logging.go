package logging

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/zeithrold/block/internal/userdata"
)

func NewCLI(stderr io.Writer) *slog.Logger {
	return slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: logLevel(slog.LevelWarn)}))
}

// OpenDesktop opens the installation's log in the user's data directory.
// The caller closes it after Wails and the engine have shut down.
func OpenDesktop(installation string, stderr io.Writer) (app, wails *slog.Logger, closeLog func() error) {
	dataDir, err := userdata.Dir()
	if err == nil && !filepath.IsAbs(dataDir) {
		err = errors.New("user data directory must be absolute")
	}
	dir := filepath.Join(dataDir, "logs")
	if err == nil {
		err = os.MkdirAll(dir, 0o700)
	}
	var file *os.File
	if err == nil {
		digest := sha256.Sum256([]byte(filepath.Clean(installation)))
		name := fmt.Sprintf("block-%x.jsonl", digest[:8])
		// #nosec G304 -- The filename contains only a fixed prefix and the hex digest.
		file, err = os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	}

	writer := stderr
	closeLog = func() error { return nil }
	if err == nil {
		writer = file
		closeLog = file.Close
	}

	pid := os.Getpid()
	app = slog.New(slog.NewJSONHandler(writer, &slog.HandlerOptions{Level: logLevel(slog.LevelInfo)})).With("pid", pid)
	// Wails debug records can contain binding arguments and return values.
	wails = slog.New(slog.NewJSONHandler(writer, &slog.HandlerOptions{Level: slog.LevelWarn})).With("pid", pid, "component", "wails")
	if err != nil {
		slog.New(slog.NewTextHandler(stderr, nil)).Warn("Could not open the Block log", "error", err)
	}
	return app, wails, closeLog
}

func logLevel(fallback slog.Level) slog.Level {
	var level slog.Level
	if level.UnmarshalText([]byte(os.Getenv("BLOCK_LOG_LEVEL"))) == nil {
		return level
	}
	return fallback
}
