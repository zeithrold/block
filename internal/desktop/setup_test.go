package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/engine"
)

func TestSetupDiscoversGamesAndRemembersSkipPerWorkspace(t *testing.T) {
	workspace := t.TempDir()
	isolateUserConfig(t)
	service, closeService, _ := New(t.Context(), workspace, nil, func() {})
	defer closeService()

	writeVersion := func(id, manifest string) {
		t.Helper()
		path := filepath.Join(workspace, ".minecraft", "versions", id)
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, id+".json"), []byte(manifest), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeVersion("broken", `{"id":"different"}`)
	if setup, err := service.Setup(); err != nil || setup.Skipped || setup.GameReady || setup.GameError {
		t.Fatalf("setup with a broken version: %+v, %v", setup, err)
	}
	writeVersion("installed", `{"id":"installed","type":"release","mainClass":"fixture.Main"}`)
	if setup, err := service.Setup(); err != nil || !setup.GameReady || setup.GameError {
		t.Fatalf("setup with a discoverable version: %+v, %v", setup, err)
	}

	if err := service.SkipSetup(); err != nil {
		t.Fatal(err)
	}
	if err := service.SkipSetup(); err != nil {
		t.Fatalf("repeating skip: %v", err)
	}
	reopened, closeReopened, _ := New(t.Context(), workspace, nil, func() {})
	defer closeReopened()
	if setup, err := reopened.Setup(); err != nil || !setup.Skipped {
		t.Fatalf("setup after reopening the workspace: %+v, %v", setup, err)
	}
	other, closeOther, _ := New(t.Context(), t.TempDir(), nil, func() {})
	defer closeOther()
	if setup, err := other.Setup(); err != nil || setup.Skipped || setup.GameReady {
		t.Fatalf("setup for a different workspace: %+v, %v", setup, err)
	}
}

func TestOfflineSignInCompletesAccountSetup(t *testing.T) {
	isolateUserConfig(t)
	service, closeService, _ := New(t.Context(), t.TempDir(), nil, func() {})
	defer closeService()

	for _, tc := range []struct {
		input, state, problem, account string
	}{
		{"invalid name", string(engine.TaskFailed), "offline-name", ""},
		{"Steve", string(engine.TaskSucceeded), "", "Steve"},
	} {
		id, err := service.StartSignIn(SignInRequest{Provider: "offline", Name: tc.input})
		if err != nil {
			t.Fatal(err)
		}
		// Wait for the engine to publish the terminal state before reading the binding.
		_ = service.signIn.task.Wait(context.Background())
		status, err := service.SignIn(id)
		if err != nil || status.State != tc.state || status.Problem != tc.problem || status.Account != tc.account {
			t.Fatalf("sign-in projection = %+v, %v", status, err)
		}
	}
	if setup, err := service.Setup(); err != nil || setup.AccountError || setup.Account != "Steve" {
		t.Fatalf("setup with an offline account: %+v, %v", setup, err)
	}
}

func isolateUserConfig(t *testing.T) {
	t.Helper()
	userConfig := t.TempDir()
	t.Setenv("HOME", userConfig)
	t.Setenv("APPDATA", userConfig)
	t.Setenv("XDG_CONFIG_HOME", userConfig)
}

func TestMicrosoftSignInCanCancelPendingAuthorization(t *testing.T) {
	isolateUserConfig(t)
	keyring.MockInit()
	originalClientID := buildconfig.MicrosoftClientID
	buildconfig.MicrosoftClientID = "00112233-4455-6677-8899-aabbccddeeff"
	t.Cleanup(func() { buildconfig.MicrosoftClientID = originalClientID })

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	changed := make(chan struct{}, 1)
	service, closeService, active := New(ctx, t.TempDir(), nil, func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	})
	defer closeService()
	id, err := service.StartSignIn(SignInRequest{Provider: "microsoft"})
	if err != nil {
		t.Fatal(err)
	}
	var requestID uint64
	for requestID == 0 {
		status, err := service.SignIn(id)
		if err != nil || status.Problem != "" {
			t.Fatalf("waiting for Microsoft authorization: %+v, %v", status, err)
		}
		if status.Authorization != nil {
			requestID = status.RequestID
			if !status.CanCancel || !active() || !strings.HasPrefix(status.Authorization.URL, "https://login.microsoftonline.com/") {
				t.Fatal("expected an active, cancellable browser request")
			}
			break
		}
		select {
		case <-changed:
		case <-ctx.Done():
			t.Fatal("did not observe Microsoft authorization request")
		}
	}
	if _, err := service.StartSignIn(SignInRequest{Provider: "offline", Name: "Alex"}); err == nil {
		t.Fatal("started another sign-in while Microsoft was awaiting authorization")
	}
	if err := service.AcknowledgeSignIn(id, requestID+1); !errors.Is(err, engine.ErrInputNotPending) {
		t.Fatalf("accepted wrong input request: %v", err)
	}
	if err := service.AcknowledgeSignIn(id, requestID); err != nil {
		t.Fatal(err)
	}
	if !service.CancelSignIn(id) {
		t.Fatal("could not cancel Microsoft sign-in")
	}
	if err := service.signIn.task.Wait(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("sign-in result = %v", err)
	}
	status, err := service.SignIn(id)
	if err != nil || status.State != string(engine.TaskCancelled) || status.Authorization != nil || active() {
		t.Fatalf("cancelled sign-in: %+v, %v", status, err)
	}
}
