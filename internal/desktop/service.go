package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/zeithrold/block/internal/config"
	"github.com/zeithrold/block/internal/engine"
)

type preferences struct {
	Workspace string `toml:"workspace"`
}

type Service struct {
	ctx             context.Context
	preferencesPath string
	pickDirectory   func() (string, error)
	notify          func()

	mu        sync.Mutex
	workspace string
	engine    *engine.Engine
	tasks     []*trackedTask
	nextID    uint64
	picking   bool
	closed    bool
	workers   sync.WaitGroup
}

type Game struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Problem string `json:"problem"`
}

type AccountChoice struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Provider string `json:"provider"`
	Default  bool   `json:"default"`
}

type JavaChoice struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Arch    string `json:"arch"`
	Problem string `json:"problem"`
}

func New(ctx context.Context, pickDirectory func() (string, error), notify func()) (*Service, func(), func() bool, error) {
	dir, err := config.UserDir()
	if err != nil {
		return nil, nil, nil, err
	}
	s := &Service{ctx: ctx, preferencesPath: filepath.Join(dir, "desktop.toml"), pickDirectory: pickDirectory, notify: notify}
	var saved preferences
	if err := config.ReadTOML(s.preferencesPath, &saved); err != nil {
		return nil, nil, nil, err
	}
	if filepath.IsAbs(saved.Workspace) {
		s.setWorkspace(saved.Workspace)
	}
	return s, s.close, s.hasActiveTasks, nil
}

func (s *Service) Workspace() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.workspace
}

func (s *Service) ChooseWorkspace() (string, error) {
	s.mu.Lock()
	if s.closed || s.picking || s.activeLocked() {
		s.mu.Unlock()
		return "", errors.New("finish the current task or directory selection before changing workspaces")
	}
	s.picking = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.picking = false
		s.mu.Unlock()
	}()

	path, err := s.pickDirectory()
	if err != nil || path == "" {
		return s.Workspace(), err
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || filepath.Base(path) == ".minecraft" {
		return "", errors.New("choose the directory that contains .minecraft")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return "", errors.New("the application is closing")
	}
	if path == s.workspace {
		return path, nil
	}
	if err := writePreferences(s.preferencesPath, preferences{Workspace: path}); err != nil {
		return "", fmt.Errorf("remember workspace: %w", err)
	}
	if s.engine != nil {
		s.engine.Close()
	}
	s.setWorkspace(path)
	return path, nil
}

// setWorkspace runs before publishing the service or while its mutex is held.
func (s *Service) setWorkspace(path string) {
	s.workspace = path
	s.engine = engine.New(path)
	s.tasks = nil
	sub := s.engine.Subscribe()
	s.workers.Go(func() {
		defer sub.Close()
		for {
			if _, err := sub.Next(s.ctx); err != nil {
				return
			}
			s.notify()
		}
	})
}

func (s *Service) close() {
	s.mu.Lock()
	s.closed = true
	activeEngine := s.engine
	s.mu.Unlock()
	if activeEngine != nil {
		activeEngine.Close()
	}
	s.workers.Wait()
}

func (s *Service) ListVersions() ([]Game, error) {
	s.mu.Lock()
	selected := s.engine
	s.mu.Unlock()
	if selected == nil {
		return []Game{}, nil
	}
	versions, err := selected.InstalledVersions()
	if err != nil {
		return nil, err
	}
	games := make([]Game, 0, len(versions))
	for _, version := range versions {
		game := Game{ID: version.ID, Type: version.Type}
		if version.Problem != nil {
			game.Problem = version.Problem.Error()
		}
		games = append(games, game)
	}
	return games, nil
}

func (s *Service) ListAccounts() ([]AccountChoice, error) {
	lookup := engine.New("")
	defer lookup.Close()
	state, err := lookup.ListAccounts()
	if err != nil {
		return nil, err
	}
	choices := make([]AccountChoice, 0, len(state.Accounts))
	for _, account := range state.Accounts {
		choices = append(choices, AccountChoice{ID: account.ID, Name: account.Name, Provider: account.Provider, Default: account.ID == state.DefaultID})
	}
	return choices, nil
}

func (s *Service) ListJava(ctx context.Context) ([]JavaChoice, error) {
	lookup := engine.New("")
	defer lookup.Close()
	entries, err := lookup.ListJava(ctx)
	if err != nil {
		return nil, err
	}
	choices := make([]JavaChoice, 0, len(entries))
	for _, entry := range entries {
		choice := JavaChoice{Name: entry.Name, Version: entry.Version, Arch: entry.Arch}
		if entry.Problem != nil {
			choice.Problem = entry.Problem.Error()
		}
		choices = append(choices, choice)
	}
	return choices, nil
}
