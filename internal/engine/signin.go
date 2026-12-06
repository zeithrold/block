package engine

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/zeithrold/block/internal/accounts"
	"github.com/zeithrold/block/internal/authlib"
	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/microsoft"
)

type MicrosoftAuthorization = microsoft.Authorization

type SignInError struct {
	Kind     string
	Cause    error
	Reason   string
	NextStep string
}

func (e *SignInError) Error() string { return e.Reason }
func (e *SignInError) Unwrap() error { return e.Cause }

type MicrosoftSignInError = SignInError

func signInError(err error, kind, nextStep string) *SignInError {
	return &SignInError{Cause: err, Kind: kind, Reason: err.Error(), NextStep: nextStep}
}

type MicrosoftSignInTask struct{ SignInTask }

type MicrosoftSignInOptions struct {
	DeviceCode    bool
	IncludeAvatar bool
}

type MicrosoftSignInResult struct {
	Account
	Avatar string
}

func (t MicrosoftSignInTask) Profile() (MicrosoftSignInResult, bool) {
	return taskResult[MicrosoftSignInResult](t.TaskHandle)
}

func (t MicrosoftSignInTask) Result() (Account, bool) {
	result, ok := t.Profile()
	return result.Account, ok
}

const savingMicrosoftAccount = "Saving Microsoft account"

// MicrosoftSignInStep is the current verification action, or zero while awaiting authorization.
func MicrosoftSignInStep(stage string) int {
	switch stage {
	case microsoft.AuthorizingXbox:
		return 1
	case microsoft.CheckingJavaAccess:
		return 2
	case microsoft.FetchingProfile:
		return 3
	case savingMicrosoftAccount:
		return 4
	default:
		return 0
	}
}

func (t MicrosoftSignInTask) Authorization(id InputRequestID) (MicrosoftAuthorization, bool) {
	request, ok := t.inputPayload(id).(MicrosoftAuthorization)
	return request, ok
}

// AcknowledgeAuthorization resumes the sign-in after the application has
// presented the URL or device code to the user.
func (t MicrosoftSignInTask) AcknowledgeAuthorization(id InputRequestID) error {
	return t.submitInput(id, struct{}{})
}

func (e *Engine) StartMicrosoftSignIn(ctx context.Context, options MicrosoftSignInOptions) (MicrosoftSignInTask, error) {
	task, err := e.tasks.start(ctx, taskSpec{
		name: "Sign in to Microsoft",
		work: func(run taskRun) (any, error) { return microsoftSignIn(run, options) },
	})
	return MicrosoftSignInTask{SignInTask{task}}, err
}

func microsoftSignIn(run taskRun, options MicrosoftSignInOptions) (MicrosoftSignInResult, error) {
	client, err := microsoft.New(strings.TrimSpace(buildconfig.MicrosoftClientID))
	if err != nil {
		return MicrosoftSignInResult{}, microsoftSignInError(err, "microsoft-config", "Use a Block build configured with a Microsoft Client ID")
	}
	store, err := accounts.Open()
	if err != nil {
		return MicrosoftSignInResult{}, microsoftSignInError(err, "account-storage", "Check that Block can access your user configuration directory")
	}
	if err := store.ProbeCredentials(); err != nil {
		return MicrosoftSignInResult{}, microsoftSignInError(err, "credential-store", "Unlock or start your system credential store, then try again")
	}
	token, err := client.Acquire(run.ctx, options.DeviceCode, func(ctx context.Context, prompt microsoft.Authorization) error {
		_, err := run.awaitInputUntil(ctx, prompt)
		return err
	})
	if err != nil {
		return MicrosoftSignInResult{}, microsoftSignInError(err, "microsoft-service", "Start sign-in again and complete authorization in the browser")
	}
	profile, err := client.MinecraftAccount(run.ctx, token, run.report)
	if err != nil {
		return MicrosoftSignInResult{}, microsoftSignInError(err, "microsoft-service", "Start sign-in again. If it still fails, report the reason shown above")
	}
	result := MicrosoftSignInResult{Account: profile.Account}
	if options.IncludeAvatar {
		result.Avatar = client.SkinAvatar(run.ctx, profile.SkinURL)
	}
	run.report(savingMicrosoftAccount)
	if err := store.AddWithCommit(run.ctx, result.Account, token.RefreshToken, run.commit); err != nil {
		return MicrosoftSignInResult{}, microsoftSignInError(err, "account-storage", "Check the system credential store and your account directory, then try again")
	}
	return result, nil
}

func microsoftSignInError(err error, kind, nextStep string) error {
	report := signInError(err, kind, nextStep)
	var failure *microsoft.SignInFailure
	if errors.As(err, &failure) {
		report.Kind, report.Reason, report.NextStep = failure.Kind, failure.Reason, failure.NextStep
	}
	return report
}

type (
	AuthlibCredentialsRequest struct {
		ServerName, ServerURL, ServerIcon string
		Username                          string
		Rejected                          bool
	}
	AuthlibProfile        = authlib.Profile
	AuthlibProfileRequest struct {
		Profiles []AuthlibProfile
		avatars  *authlibAvatars
	}
)

type authlibCredentials struct{ username, password string }

type AuthlibSignInTask struct{ SignInTask }

type AuthlibSignInResult struct {
	Account
	Avatar string
	server authlib.Client
}

func (t AuthlibSignInTask) Profile() (AuthlibSignInResult, bool) {
	return taskResult[AuthlibSignInResult](t.TaskHandle)
}

func (t AuthlibSignInTask) Result() (Account, bool) {
	result, ok := t.Profile()
	return result.Account, ok
}

func (t AuthlibSignInTask) SavedAvatar(ctx context.Context) string {
	result, ok := t.Profile()
	if !ok {
		return ""
	}
	if result.Avatar != "" {
		return result.Avatar
	}
	return result.server.ProfileAvatar(ctx, result.PlayerID)
}

const (
	discoveringAuthlibServer    = "Discovering Authlib server"
	verifyingAuthlibCredentials = "Verifying credentials"
	preparingAuthlibProfile     = "Preparing Minecraft profile"
	savingAuthlibAccount        = "Saving Authlib account"
)

// AuthlibSignInStep returns the current Authlib phase, or zero before discovery.
func AuthlibSignInStep(stage string) int {
	switch stage {
	case discoveringAuthlibServer:
		return 1
	case verifyingAuthlibCredentials:
		return 2
	case preparingAuthlibProfile:
		return 3
	case savingAuthlibAccount:
		return 4
	default:
		return 0
	}
}

type AuthlibSignInOptions struct {
	IncludeIcon           bool
	IncludeProfileAvatars bool
	RetryCredentials      bool
}

func (t AuthlibSignInTask) CredentialsRequest(id InputRequestID) (AuthlibCredentialsRequest, bool) {
	request, ok := t.inputPayload(id).(AuthlibCredentialsRequest)
	return request, ok
}

func (t AuthlibSignInTask) ProvideCredentials(id InputRequestID, username, password string) error {
	if _, ok := t.CredentialsRequest(id); !ok {
		return ErrInputNotPending
	}
	return t.submitInput(id, authlibCredentials{strings.TrimSpace(username), password})
}

func (t AuthlibSignInTask) ProfileRequest(id InputRequestID) (AuthlibProfileRequest, bool) {
	request, ok := t.inputPayload(id).(AuthlibProfileRequest)
	request.Profiles = slices.Clone(request.Profiles)
	return request, ok
}

func (t AuthlibSignInTask) SelectProfile(id InputRequestID, profileID string) error {
	if _, ok := t.inputPayload(id).(AuthlibProfileRequest); !ok {
		return ErrInputNotPending
	}
	return t.submitInput(id, profileID)
}

func (e *Engine) StartAuthlibSignIn(ctx context.Context, address string, options AuthlibSignInOptions) (AuthlibSignInTask, error) {
	task, err := e.tasks.start(ctx, taskSpec{
		name: "Sign in to Authlib",
		work: func(run taskRun) (any, error) { return authlibSignIn(run, address, options) },
	})
	return AuthlibSignInTask{SignInTask{task}}, err
}

func authlibSignIn(run taskRun, address string, options AuthlibSignInOptions) (AuthlibSignInResult, error) {
	store, err := accounts.Open()
	if err != nil {
		return AuthlibSignInResult{}, signInError(err, "account-storage", "Check that Block can access your user configuration directory")
	}
	if err := store.ProbeCredentials(); err != nil {
		return AuthlibSignInResult{}, signInError(err, "credential-store", "Unlock or start your system credential store, then try again")
	}
	run.report(discoveringAuthlibServer)
	server, err := authlib.Discover(run.ctx, address)
	if err != nil {
		return AuthlibSignInResult{}, authlibSignInError(err, "authlib-server")
	}
	pending, err := authenticateAuthlib(run, server, options)
	if err != nil {
		return AuthlibSignInResult{}, err
	}
	run.report(preparingAuthlibProfile)
	profiles := pending.Profiles()
	profileID, avatar := profiles[0].ID, ""
	if len(profiles) > 1 {
		profileID, avatar, err = awaitAuthlibProfile(run, server, profiles, options.IncludeProfileAvatars)
		if err != nil {
			return AuthlibSignInResult{}, err
		}
	}
	account, credential, err := pending.Bind(run.ctx, profileID)
	if err != nil {
		return AuthlibSignInResult{}, authlibSignInError(err, "authlib-signin")
	}
	run.report(savingAuthlibAccount)
	if err := store.AddAuthlibWithCommit(run.ctx, account, credential, server.Provider(), run.commit); err != nil {
		return AuthlibSignInResult{}, signInError(err, "account-storage", "Check the system credential store and your account directory, then try again")
	}
	return AuthlibSignInResult{Account: account, Avatar: avatar, server: server}, nil
}

func awaitAuthlibProfile(run taskRun, server authlib.Client, profiles []AuthlibProfile, includeAvatars bool) (string, string, error) {
	request := AuthlibProfileRequest{Profiles: profiles}
	if includeAvatars {
		ctx, cancel := context.WithCancel(run.ctx)
		defer cancel()
		request.avatars = &authlibAvatars{
			ctx: ctx, server: server, slots: make(chan struct{}, 3), loads: make(map[string]*avatarLoad),
		}
	}
	reply, err := run.awaitInput(request)
	if err != nil {
		return "", "", err
	}
	id, ok := reply.(string)
	if !ok {
		return "", "", errors.New("invalid Authlib profile response")
	}
	return id, request.avatars.cached(id), nil
}

func authenticateAuthlib(run taskRun, server authlib.Client, options AuthlibSignInOptions) (authlib.PendingLogin, error) {
	request := AuthlibCredentialsRequest{ServerName: server.Name(), ServerURL: server.Root()}
	var update func(context.Context) any
	if options.IncludeIcon {
		update = func(ctx context.Context) any {
			request.ServerIcon = server.Icon(ctx)
			if request.ServerIcon == "" {
				return nil
			}
			return request
		}
	}
	for {
		reply, err := run.awaitInputWithUpdate(run.ctx, request, update)
		if err != nil {
			return authlib.PendingLogin{}, err
		}
		update = nil
		login, ok := reply.(authlibCredentials)
		if !ok {
			return authlib.PendingLogin{}, errors.New("invalid Authlib credentials response")
		}
		run.report(verifyingAuthlibCredentials)
		pending, err := server.Login(run.ctx, login.username, login.password)
		if err == nil {
			return pending, nil
		}
		if errors.Is(err, authlib.ErrNoProfiles) {
			run.report(preparingAuthlibProfile)
		}
		if !authlib.CredentialsRejected(err) {
			return authlib.PendingLogin{}, authlibSignInError(err, "authlib-signin")
		}
		if !options.RetryCredentials {
			return authlib.PendingLogin{}, signInError(err, "authlib-credentials", "Check the username and password for this server")
		}
		request.Username, request.Rejected = login.username, true
		run.report("")
	}
}

func authlibSignInError(err error, kind string) error {
	switch {
	case errors.Is(err, authlib.ErrNetwork), errors.Is(err, context.DeadlineExceeded):
		kind = "network"
	case errors.Is(err, authlib.ErrNoProfiles):
		kind = "authlib-no-profiles"
	}
	return signInError(err, kind, "")
}
