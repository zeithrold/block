package main

import (
	"errors"
	"fmt"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/zeithrold/block/internal/desktop"
)

func requireSupportedWebView(app *application.App) error {
	if runtime.GOOS != "windows" {
		return nil
	}
	version, ok := app.Env.Info().PlatformInfo["WebView2"].(string)
	if ok && desktop.SupportsWebView2(version) {
		return nil
	}

	// Wails dialogs require the native event loop. Start it without opening a
	// WebView so the update message also works when the runtime is missing.
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		app.Dialog.Error().SetTitle("WebView2 required").
			SetMessage(fmt.Sprintf("Block requires Microsoft Edge WebView2 Runtime %d or later. Install or update the Evergreen Runtime, then reopen Block.", desktop.MinimumWebView2Major)).
			Show()
		app.Quit()
	})
	versionErr := fmt.Errorf("required WebView2 major version %d, detected %q", desktop.MinimumWebView2Major, version)
	return errors.Join(versionErr, app.Run())
}
