package desktop

import (
	"context"
	"log/slog"
	"sync"

	"github.com/zeithrold/block/internal/engine"
)

type Service struct {
	ctx       context.Context
	workspace string
	engine    *engine.Engine
	logger    *slog.Logger
	notify    func()

	mu     sync.Mutex
	tasks  []*trackedTask
	signIn *desktopSignIn

	nextID  uint64
	closed  bool
	workers sync.WaitGroup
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

func New(ctx context.Context, workspace string, logger *slog.Logger, notify func()) (*Service, func(), func() bool) {
	s := &Service{ctx: ctx, workspace: workspace, engine: engine.NewWithLogger(workspace, logger), logger: logger, notify: notify}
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
	return s, s.close, s.hasActiveTasks
}

func (s *Service) Workspace() string { return s.workspace }

func (s *Service) close() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	s.engine.Close()
	s.workers.Wait()
}

func (s *Service) ListVersions() ([]Game, error) {
	versions, err := s.engine.InstalledVersions()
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
	lookup := engine.NewWithLogger("", s.logger)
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
	lookup := engine.NewWithLogger("", s.logger)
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
