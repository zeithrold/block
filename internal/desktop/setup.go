package desktop

import (
	"errors"
	"os"
	"slices"

	"github.com/zeithrold/block/internal/engine"
)

const skippedSetupMarker = ".block/setup-skipped"

type SetupStatus struct {
	Skipped      bool   `json:"skipped"`
	Account      string `json:"account"`
	GameReady    bool   `json:"gameReady"`
	AccountError bool   `json:"accountError"`
	GameError    bool   `json:"gameError"`
}

func (s *Service) Setup() (SetupStatus, error) {
	root, err := os.OpenRoot(s.workspace)
	if err != nil {
		return SetupStatus{}, err
	}
	defer func() { _ = root.Close() }()
	marker, err := root.Stat(skippedSetupMarker)
	if err == nil {
		if !marker.Mode().IsRegular() {
			return SetupStatus{}, errors.New("invalid setup marker")
		}
		return SetupStatus{Skipped: true}, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return SetupStatus{}, err
	}
	status := SetupStatus{}
	state, err := s.engine.ListAccounts()
	status.AccountError = err != nil
	if len(state.Accounts) > 0 {
		status.Account = state.Accounts[0].Name
		if account, err := state.Lookup(state.DefaultID); state.DefaultID != "" && err == nil {
			status.Account = account.Name
		}
	}
	versions, err := s.engine.InstalledVersions()
	status.GameError = err != nil
	status.GameReady = slices.ContainsFunc(versions, func(version engine.InstalledVersion) bool { return version.Problem == nil })
	return status, nil
}

func (s *Service) SkipSetup() error {
	root, err := os.OpenRoot(s.workspace)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if err := root.MkdirAll(".block", 0o700); err != nil {
		return err
	}
	file, err := root.OpenFile(skippedSetupMarker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		info, err := root.Stat(skippedSetupMarker)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return errors.New("invalid setup marker")
		}
		return nil
	}
	if err != nil {
		return err
	}
	return file.Close()
}
