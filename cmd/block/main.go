//go:build desktop

package main

import (
	"context"
	_ "embed"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/zeithrold/block/frontend"
	"github.com/zeithrold/block/internal/desktop"
)

//go:embed assets/appicon.png
var appIcon []byte

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	var app *application.App
	var window *application.WebviewWindow
	service, closeService, hasActiveTasks, err := desktop.New(ctx, func() (string, error) {
		return app.Dialog.OpenFile().SetTitle("Choose a Block workspace").
			CanChooseDirectories(true).CanChooseFiles(false).AttachToWindow(window).PromptForSingleSelection()
	}, func() {
		app.Event.Emit("block:tasks-changed")
	})
	if err != nil {
		cancel()
		return err
	}
	stop := func() {
		cancel()
		closeService()
	}
	defer stop()
	canQuit := func() bool {
		if !hasActiveTasks() {
			return true
		}
		app.Dialog.Info().SetTitle("Block is still working").
			SetMessage("Let the active tasks finish or cancel them before closing Block.").AttachToWindow(window).Show()
		return false
	}
	app = application.New(application.Options{
		Name:       "Block",
		Icon:       appIcon,
		Assets:     application.AssetOptions{Handler: application.AssetFileServerFS(frontend.Assets())},
		Services:   []application.Service{application.NewService(service)},
		ShouldQuit: canQuit,
		OnShutdown: stop,
	})
	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Block", URL: "/", Width: 1120, Height: 760, MinWidth: 560, MinHeight: 520,
	})
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if !canQuit() {
			event.Cancel()
		}
	})
	return app.Run()
}
