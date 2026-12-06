// Package engine coordinates launcher operations without a terminal dependency.
package engine

import (
	"log/slog"

	"github.com/zeithrold/block/internal/gameinstall"
	"github.com/zeithrold/block/internal/launcher"
)

// Engine runs tasks for one launcher workspace. A caller must close it when done.
type Engine struct {
	workspace launcher.Workspace
	catalog   gameinstall.Catalog
	tasks     scheduler
}

func New(directory string) *Engine {
	return NewWithLogger(directory, nil)
}

// NewWithLogger sends engine diagnostics to the caller's logger.
func NewWithLogger(directory string, logger *slog.Logger) *Engine {
	if logger != nil {
		logger = logger.With("component", "engine")
	}
	return &Engine{
		workspace: launcher.NewWorkspace(directory),
		catalog:   gameinstall.NewCatalog(),
		tasks:     scheduler{logger: logger},
	}
}

// Close stops accepting tasks, requests cancellation, and waits for cleanup.
func (e *Engine) Close() { e.tasks.close() }

func (e *Engine) Task(id TaskID) (TaskSnapshot, bool) { return e.tasks.snapshot(id) }

// Subscribe observes task additions and changes, including a snapshot
// notification for each task already known to the engine.
func (e *Engine) Subscribe() *Subscription { return e.tasks.subscribe() }
