package desktop

import (
	"context"
	"errors"

	"github.com/zeithrold/block/internal/engine"
)

type SignInRequest struct {
	Provider   string `json:"provider"`
	DeviceCode bool   `json:"deviceCode"`
	Server     string `json:"server"`
	Name       string `json:"name"`
}

type SignInStatus struct {
	AuthlibStep     int                  `json:"authlibStep"`
	MicrosoftStep   int                  `json:"microsoftStep"`
	State           string               `json:"state"`
	Verifying       bool                 `json:"verifying"`
	AuthlibUsername string               `json:"authlibUsername"`
	Problem         string               `json:"problem"`
	Account         string               `json:"account"`
	Avatar          string               `json:"avatar"`
	CanCancel       bool                 `json:"canCancel"`
	RequestID       uint64               `json:"requestId"`
	Authorization   *SignInAuthorization `json:"authorization"`
	Server          *SignInServer        `json:"server"`
	Profiles        []string             `json:"profiles"`
}

type SignInAuthorization struct {
	URL      string `json:"url"`
	UserCode string `json:"userCode"`
}

type SignInServer struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Icon string `json:"icon"`
}

type desktopSignIn struct {
	id        uint64
	task      engine.SignInTask
	microsoft *engine.MicrosoftSignInTask
	authlib   *engine.AuthlibSignInTask
}

func (s *desktopSignIn) result() (string, string, bool) {
	if s.microsoft != nil {
		result, ok := s.microsoft.Profile()
		return result.Name, result.Avatar, ok
	}
	if s.authlib != nil {
		result, ok := s.authlib.Profile()
		return result.Name, result.Avatar, ok
	}
	account, ok := s.task.Result()
	return account.Name, "", ok
}

func (s *Service) StartSignIn(request SignInRequest) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.signInActiveLocked() {
		return 0, errors.New("cannot start sign-in while another sign-in is active or Block is closing")
	}
	signIn := &desktopSignIn{}
	var err error
	switch request.Provider {
	case "microsoft":
		var task engine.MicrosoftSignInTask
		task, err = s.engine.StartMicrosoftSignIn(s.ctx, engine.MicrosoftSignInOptions{
			DeviceCode: request.DeviceCode, IncludeAvatar: true,
		})
		signIn.task, signIn.microsoft = task.SignInTask, &task
	case "authlib":
		var task engine.AuthlibSignInTask
		task, err = s.engine.StartAuthlibSignIn(s.ctx, request.Server, engine.AuthlibSignInOptions{
			IncludeIcon: true, IncludeProfileAvatars: true, RetryCredentials: true,
		})
		signIn.task, signIn.authlib = task.SignInTask, &task
	case "offline":
		signIn.task, err = s.engine.StartOfflineSignIn(s.ctx, request.Name)
	default:
		return 0, errors.New("unknown sign-in provider")
	}
	if err != nil {
		return 0, err
	}
	s.nextID++
	signIn.id = s.nextID
	s.signIn = signIn
	return signIn.id, nil
}

func (s *Service) SignIn(id uint64) (*SignInStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	signIn := s.signIn
	if signIn == nil || signIn.id != id {
		return nil, errors.New("unknown sign-in task")
	}
	snapshot := signIn.task.Snapshot()
	status := &SignInStatus{
		State: string(snapshot.State), CanCancel: !snapshot.State.Done() && snapshot.State != engine.TaskCancelling && snapshot.State != engine.TaskCommitting,
		RequestID: uint64(snapshot.InputID), Verifying: snapshot.Stage != "",
	}
	if signIn.microsoft != nil {
		status.MicrosoftStep = engine.MicrosoftSignInStep(snapshot.Stage)
	}
	if signIn.authlib != nil {
		status.AuthlibStep = engine.AuthlibSignInStep(snapshot.Stage)
	}
	if snapshot.State.Done() {
		if name, avatar, ok := signIn.result(); ok {
			status.Account, status.Avatar = name, avatar
		} else if snapshot.State != engine.TaskCancelled {
			var problem *engine.SignInError
			status.Problem = "unknown"
			if errors.As(signIn.task.Wait(context.Background()), &problem) {
				status.Problem = problem.Kind
			}
		}
	}
	if snapshot.InputID == 0 {
		return status, nil
	}
	if signIn.microsoft != nil {
		if request, ok := signIn.microsoft.Authorization(snapshot.InputID); ok {
			status.Authorization = &SignInAuthorization{URL: request.URL, UserCode: request.UserCode}
		}
	}
	if signIn.authlib != nil {
		if request, ok := signIn.authlib.CredentialsRequest(snapshot.InputID); ok {
			status.Server = &SignInServer{Name: request.ServerName, URL: request.ServerURL, Icon: request.ServerIcon}
			status.AuthlibUsername = request.Username
			if request.Rejected {
				status.Problem = "authlib-credentials"
			}
		}
		if request, ok := signIn.authlib.ProfileRequest(snapshot.InputID); ok {
			status.Profiles = make([]string, 0, len(request.Profiles))
			for _, profile := range request.Profiles {
				status.Profiles = append(status.Profiles, profile.Name)
			}
		}
	}
	return status, nil
}

func (s *Service) AcknowledgeSignIn(id, requestID uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.signIn == nil || s.signIn.id != id || s.signIn.microsoft == nil {
		return engine.ErrInputNotPending
	}
	return s.signIn.microsoft.AcknowledgeAuthorization(engine.InputRequestID(requestID))
}

func (s *Service) SubmitSignInCredentials(id, requestID uint64, username, password string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.signIn == nil || s.signIn.id != id || s.signIn.authlib == nil {
		return engine.ErrInputNotPending
	}
	return s.signIn.authlib.ProvideCredentials(engine.InputRequestID(requestID), username, password)
}

func (s *Service) LoadSignInProfileAvatar(ctx context.Context, id, requestID uint64, index int) string {
	s.mu.Lock()
	signIn := s.signIn
	s.mu.Unlock()
	if signIn == nil || signIn.id != id || signIn.authlib == nil {
		return ""
	}
	return signIn.authlib.ProfileAvatar(ctx, engine.InputRequestID(requestID), index)
}

func (s *Service) LoadSavedAuthlibAvatar(ctx context.Context, id uint64) string {
	s.mu.Lock()
	signIn := s.signIn
	s.mu.Unlock()
	if signIn == nil || signIn.id != id || signIn.authlib == nil {
		return ""
	}
	return signIn.authlib.SavedAvatar(ctx)
}

func (s *Service) SelectSignInProfile(id, requestID uint64, index int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.signIn == nil || s.signIn.id != id || s.signIn.authlib == nil {
		return engine.ErrInputNotPending
	}
	inputID := engine.InputRequestID(requestID)
	request, ok := s.signIn.authlib.ProfileRequest(inputID)
	if !ok || index < 0 || index >= len(request.Profiles) {
		return engine.ErrInputNotPending
	}
	return s.signIn.authlib.SelectProfile(inputID, request.Profiles[index].ID)
}

func (s *Service) CancelSignIn(id uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.signIn != nil && s.signIn.id == id && s.signIn.task.Cancel()
}

func (s *Service) signInActiveLocked() bool {
	return s.signIn != nil && !s.signIn.task.Snapshot().State.Done()
}
