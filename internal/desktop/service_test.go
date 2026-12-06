package desktop

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWorkspaceAndTaskResults(t *testing.T) {
	userConfig := t.TempDir()
	t.Setenv("HOME", userConfig)
	t.Setenv("APPDATA", userConfig)
	t.Setenv("XDG_CONFIG_HOME", userConfig)
	workspace := t.TempDir()
	versionDir := filepath.Join(workspace, ".minecraft", "versions", "fixture")
	if err := os.MkdirAll(versionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(versionDir, "fixture.json"), []byte(`{"id":"fixture","type":"release","mainClass":"fixture.Main"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	updates := make(chan struct{}, 1)
	service, closeService, _, err := New(ctx, func() (string, error) { return workspace, nil }, func() {
		select {
		case updates <- struct{}{}:
		default:
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer closeService()
	if _, err := service.StartLaunch(LaunchRequest{Version: "fixture"}); err == nil {
		t.Fatal("launch accepted without a workspace")
	}
	if got, err := service.ChooseWorkspace(); got != workspace || err != nil {
		t.Fatalf("workspace = %q, %v", got, err)
	}
	versions, err := service.ListVersions()
	if err != nil || len(versions) != 1 || versions[0].ID != "fixture" {
		t.Fatalf("versions = %+v, %v", versions, err)
	}
	doctor, err := service.StartDoctor(LaunchRequest{Version: "fixture"})
	if err != nil {
		t.Fatal(err)
	}
	launch, err := service.StartLaunch(LaunchRequest{Version: "missing"})
	if err != nil {
		t.Fatal(err)
	}
	for {
		tasks := service.Tasks()
		if len(tasks) == 2 && !tasks[0].Active && !tasks[1].Active {
			if tasks[0].ID != launch || tasks[0].State != "blocked" || tasks[0].Problem == "" {
				t.Fatalf("launch result = %+v", tasks[0])
			}
			if tasks[1].ID != doctor || tasks[1].State != "succeeded" || len(tasks[1].Diagnostics) == 0 {
				t.Fatalf("diagnostics result = %+v", tasks[1])
			}
			break
		}
		select {
		case <-updates:
		case <-ctx.Done():
			t.Fatalf("did not observe completed tasks: %+v", tasks)
		}
	}

	reopened, closeReopened, _, err := New(ctx, nil, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer closeReopened()
	if got := reopened.Workspace(); got != workspace {
		t.Fatalf("remembered workspace = %q", got)
	}
}
