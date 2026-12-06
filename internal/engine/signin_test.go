package engine

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/credential"
)

func TestAuthlibTaskPromptsAndSavesSelectedProfile(t *testing.T) {
	const serverURL = "https://auth.example.test/api/"
	profiles := []AuthlibProfile{
		{ID: "00112233445566778899aabbccddeeff", Name: "Alex"},
		{ID: "00112233445566778899aabbccddee11", Name: "Steve"},
	}
	var icon bytes.Buffer
	if err := png.Encode(&icon, image.NewRGBA(image.Rect(0, 0, 32, 32))); err != nil {
		t.Fatal(err)
	}
	var avatarHits, selectedAvatarHits atomic.Int32
	avatarWaiting := make(chan struct{})
	avatarCancelled := make(chan struct{})
	var skinTexture bytes.Buffer
	if err := png.Encode(&skinTexture, image.NewRGBA(image.Rect(0, 0, 64, 64))); err != nil {
		t.Fatal(err)
	}
	deliverIcon := make(chan struct{})
	encoded, err := json.Marshal(profiles)
	if err != nil {
		t.Fatal(err)
	}
	texture := base64.StdEncoding.EncodeToString([]byte(`{"textures":{"SKIN":{"url":"https://auth.example.test/skin.png"}}}`))
	profileReply := func(id string) *http.Response {
		return signInFixtureReply(fmt.Sprintf(`{"id":%q,"properties":[{"name":"textures","value":%q}]}`, id, texture))
	}
	launcher := signInFixture(t, func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/api/":
			return signInFixtureReply(`{"meta":{"serverName":"Fixture Authlib","links":{"homepage":"https://auth.example.test/"}}}`), nil
		case "/":
			return signInFixtureReply(`<link rel="icon" href="/icon.png">`), nil
		case "/icon.png":
			select {
			case <-deliverIcon:
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(icon.Bytes()))}, nil
			case <-req.Context().Done():
				return nil, req.Context().Err()
			}
		case "/favicon.ico":
			return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
		case "/api/sessionserver/session/minecraft/profile/" + profiles[0].ID:
			avatarHits.Add(1)
			return profileReply(profiles[0].ID), nil
		case "/skin.png":
			if req.Header.Get("Authorization") != "" {
				t.Error("profile media received authorization")
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(skinTexture.Bytes()))}, nil
		case "/api/sessionserver/session/minecraft/profile/" + profiles[1].ID:
			if selectedAvatarHits.Add(1) > 1 {
				return profileReply(profiles[1].ID), nil
			}
			close(avatarWaiting)
			<-req.Context().Done()
			close(avatarCancelled)
			return nil, req.Context().Err()
		case "/api/authserver/authenticate":
			var body struct{ Username, Password, ClientToken string }
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				return nil, err
			}
			if body.Username == "fixture-user" && body.Password == "wrong-password" {
				return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
			}
			if body.Username != "fixture-user" || body.Password != "fixture-password" {
				return nil, errors.New("unexpected fixture credentials")
			}
			return signInFixtureReply(fmt.Sprintf(`{"accessToken":"fixture-unbound","clientToken":%q,"availableProfiles":%s}`, body.ClientToken, encoded)), nil
		case "/api/authserver/refresh":
			var body struct {
				ClientToken     string
				SelectedProfile AuthlibProfile
			}
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				return nil, err
			}
			if body.SelectedProfile != profiles[1] {
				return nil, errors.New("wrong profile was selected")
			}
			return signInFixtureReply(fmt.Sprintf(`{"accessToken":"fixture-bound","clientToken":%q,"selectedProfile":{"id":%q,"name":"Steve"}}`, body.ClientToken, profiles[1].ID)), nil
		default:
			return nil, fmt.Errorf("unexpected fixture request %s", req.URL.Path)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	sub := launcher.Subscribe()
	defer sub.Close()
	task, err := launcher.StartAuthlibSignIn(ctx, serverURL, AuthlibSignInOptions{
		IncludeIcon: true, IncludeProfileAvatars: true, RetryCredentials: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	first := nextSignInRequest(t, ctx, sub, task.TaskHandle)
	if request, ok := task.CredentialsRequest(first); !ok || request.ServerName != "Fixture Authlib" ||
		request.ServerURL != serverURL || request.ServerIcon != "" {
		t.Fatalf("unexpected credentials request %+v", request)
	}
	if step := AuthlibSignInStep(task.Snapshot().Stage); step != 1 {
		t.Fatalf("expected discovery at the first prompt, got %d", step)
	}
	close(deliverIcon)
	expectedIcon := "data:image/png;base64," + base64.StdEncoding.EncodeToString(icon.Bytes())
	for {
		request, ok := task.CredentialsRequest(first)
		if ok && request.ServerIcon == expectedIcon {
			break
		}
		if _, err := sub.Next(ctx); err != nil {
			t.Fatalf("icon did not update the existing credentials request: %v", err)
		}
	}
	if err := task.SelectProfile(first, profiles[1].ID); !errors.Is(err, ErrInputNotPending) {
		t.Fatalf("a profile response passed the credentials prompt %v", err)
	}
	if err := task.ProvideCredentials(first, " fixture-user ", "wrong-password"); err != nil {
		t.Fatal(err)
	}
	retry := nextSignInRequest(t, ctx, sub, task.TaskHandle)
	if request, ok := task.CredentialsRequest(retry); !ok || retry == first ||
		!request.Rejected || request.Username != "fixture-user" || request.ServerIcon != expectedIcon {
		t.Fatalf("unexpected credential retry: %+v", request)
	}
	if err := task.ProvideCredentials(first, "fixture-user", "fixture-password"); !errors.Is(err, ErrInputNotPending) {
		t.Fatalf("old credentials request was still accepted: %v", err)
	}
	if err := task.ProvideCredentials(retry, "fixture-user", "fixture-password"); err != nil {
		t.Fatal(err)
	}
	second := nextSignInRequest(t, ctx, sub, task.TaskHandle)
	if step := AuthlibSignInStep(task.Snapshot().Stage); step != 3 {
		t.Fatalf("expected profile preparation at the profile prompt, got %d", step)
	}
	request, ok := task.ProfileRequest(second)
	if !ok || len(request.Profiles) != 2 || request.Profiles[1] != profiles[1] || first == second {
		t.Fatalf("unexpected profile request %+v", request)
	}
	if avatarHits.Load() != 0 || task.ProfileAvatar(ctx, second, -1) != "" {
		t.Fatal("avatar lookup ran before a valid request")
	}
	avatar := task.ProfileAvatar(ctx, second, 0)
	if avatar == "" || task.ProfileAvatar(ctx, second, 0) != avatar || avatarHits.Load() != 1 {
		t.Fatal("avatar lookup did not load and cache the first profile")
	}
	go task.ProfileAvatar(ctx, second, 1)
	select {
	case <-avatarWaiting:
	case <-ctx.Done():
		t.Fatal("second avatar lookup did not start")
	}
	if err := task.SelectProfile(second, profiles[1].ID); err != nil {
		t.Fatal(err)
	}
	select {
	case <-avatarCancelled:
	case <-ctx.Done():
		t.Fatal("avatar lookup continued after profile confirmation")
	}
	if task.ProfileAvatar(ctx, second, 0) != "" {
		t.Fatal("an old profile prompt could still request avatars")
	}
	if err := task.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	if step := AuthlibSignInStep(task.Snapshot().Stage); step != 4 {
		t.Fatalf("expected save as the final phase, got %d", step)
	}
	account, ok := task.Result()
	if !ok || account.Name != "Steve" || account.PlayerID != profiles[1].ID || account.Provider != "authlib" {
		t.Fatalf("unexpected signed-in account %+v", account)
	}
	if selectedAvatarHits.Load() != 1 {
		t.Fatal("saving the account fetched a skin before the result requested it")
	}
	if got := task.SavedAvatar(ctx); got != avatar || selectedAvatarHits.Load() != 2 {
		t.Fatal("saved account avatar did not load the selected profile")
	}
	if status, err := launcher.DefaultAccountStatus(); err != nil || status.State != "credentials_saved" || status.Account == nil || *status.Account != account {
		t.Fatalf("unexpected account status %+v, %v", status, err)
	}
	accounts, err := launcher.ListAccounts()
	if err != nil {
		t.Fatal(err)
	}
	provider := accounts.AuthlibProviders[serverURL]
	if len(accounts.AuthlibProviders) != 1 || provider.Name != "Fixture Authlib" || provider.Homepage != "https://auth.example.test/" {
		t.Fatalf("unexpected Authlib providers: %+v", accounts.AuthlibProviders)
	}
	secret, err := (credential.Keyring{}).Get(account.ID)
	if err != nil || !strings.Contains(secret, "fixture-bound") {
		t.Fatalf("bound credential was not stored: %v", err)
	}
}

func TestMicrosoftDeviceTaskPromptsAndStoresRefreshToken(t *testing.T) {
	const texturePath = "/texture/00112233445566778899aabbccddeeff"
	skin := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	facePixel := color.NRGBA{R: 200, A: 255}
	hatPixel := color.NRGBA{G: 200, A: 255}
	skin.Set(8, 8, facePixel)
	skin.Set(41, 8, hatPixel)
	var texture bytes.Buffer
	if err := png.Encode(&texture, skin); err != nil {
		t.Fatal(err)
	}
	old := buildconfig.MicrosoftClientID
	buildconfig.MicrosoftClientID = "00112233-4455-6677-8899-aabbccddeeff"
	t.Cleanup(func() { buildconfig.MicrosoftClientID = old })
	launcher := signInFixture(t, func(req *http.Request) (*http.Response, error) {
		var body string
		switch req.URL.Path {
		case "/consumers/oauth2/v2.0/devicecode":
			body = `{"device_code":"synthetic-device","user_code":"TEST-CODE","verification_uri":"https://www.microsoft.com/link","expires_in":180,"interval":1}`
		case "/consumers/oauth2/v2.0/token":
			body = `{"access_token":"synthetic-access","refresh_token":"synthetic-renewal","token_type":"Bearer"}`
		case "/user/authenticate", "/xsts/authorize":
			body = `{"Token":"synthetic-xbox","DisplayClaims":{"xui":[{"uhs":"synthetic-hash"}]}}`
		case "/authentication/login_with_xbox":
			body = `{"access_token":"synthetic-minecraft"}`
		case "/entitlements/mcstore":
			body = `{"items":[{"name":"game_minecraft"}]}`
		case "/minecraft/profile":
			body = `{"id":"00112233445566778899aabbccddeeff","name":"Alex","skins":[{"state":"ACTIVE","url":"http://textures.minecraft.net` + texturePath + `"}]}`
		case texturePath:
			if req.URL.Scheme != "https" || req.URL.Host != "textures.minecraft.net" || req.Header.Get("Authorization") != "" {
				t.Error("expected a credential-free HTTPS skin download")
			}
			body = texture.String()
		default:
			return nil, fmt.Errorf("unexpected fixture request %s", req.URL.Path)
		}
		return signInFixtureReply(body), nil
	})
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	sub := launcher.Subscribe()
	defer sub.Close()
	task, err := launcher.StartMicrosoftSignIn(ctx, MicrosoftSignInOptions{DeviceCode: true, IncludeAvatar: true})
	if err != nil {
		t.Fatal(err)
	}
	id := nextSignInRequest(t, ctx, sub, task.TaskHandle)
	if request, ok := task.Authorization(id); !ok || request.URL != "https://www.microsoft.com/link" || request.UserCode != "TEST-CODE" {
		t.Fatalf("unexpected Microsoft authorization request %+v", request)
	}
	if err := task.AcknowledgeAuthorization(id); err != nil {
		t.Fatal(err)
	}
	if err := task.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	account, ok := task.Result()
	if !ok || account.Name != "Alex" || account.Provider != "microsoft" {
		t.Fatalf("unexpected signed-in account %+v", account)
	}
	profile, ok := task.Profile()
	if !ok {
		t.Fatal("missing Microsoft sign-in profile")
	}
	head, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(profile.Avatar)))
	if err != nil {
		t.Fatalf("invalid avatar PNG: %v", err)
	}
	if head.Bounds() != image.Rect(0, 0, 8, 8) || color.NRGBAModel.Convert(head.At(0, 0)) != facePixel ||
		color.NRGBAModel.Convert(head.At(1, 0)) != hatPixel {
		t.Fatal("avatar does not match the skin's face and overlay")
	}
	secret, err := (credential.Keyring{}).Get(account.ID)
	if err != nil || secret != "synthetic-renewal" {
		t.Fatalf("refresh credential was not stored: %v", err)
	}
}

func nextSignInRequest(t *testing.T, ctx context.Context, sub *Subscription, task TaskHandle) InputRequestID {
	t.Helper()
	for {
		snapshot := task.Snapshot()
		if snapshot.State == TaskWaitingForInput && snapshot.InputID != 0 {
			return snapshot.InputID
		}
		if snapshot.State.Done() {
			t.Fatalf("sign-in did not request input %+v", snapshot)
		}
		if _, err := sub.Next(ctx); err != nil {
			t.Fatal(err)
		}
	}
}

func signInFixture(t *testing.T, transport importTransport) *Engine {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("LOCALAPPDATA", home)
	t.Setenv("AppData", home)
	keyring.MockInit()
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = transport
	launcher := New("")
	t.Cleanup(launcher.Close)
	return launcher
}

func signInFixtureReply(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}
}
