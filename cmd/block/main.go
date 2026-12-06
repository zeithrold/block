package main

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"os"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/zeithrold/block/frontend"
	"github.com/zeithrold/block/internal/desktop"
	"github.com/zeithrold/block/internal/logging"
)

//go:embed assets/appicon.png
var appIcon []byte

const (
	windowWidth  = 360
	windowHeight = 720
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	workspace, installation, err := startupPaths()
	if err != nil {
		return err
	}
	logger, wailsLogger, closeLog := logging.OpenDesktop(installation, os.Stderr)
	desktopLogger := logger.With("component", "desktop")
	desktopLogger.Info("Starting Block", "installation", installation)
	if err = runDesktop(workspace, logger, wailsLogger); err != nil {
		desktopLogger.Error("Could not run Block")
	}
	if closeErr := closeLog(); closeErr != nil {
		logging.NewCLI(os.Stderr).Warn("Could not close the Block log", "error", closeErr)
	}
	return err
}

func runDesktop(workspace string, logger, wailsLogger *slog.Logger) error {
	if err := os.Chdir(workspace); err != nil {
		return fmt.Errorf("enter Block workspace: %w", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var app *application.App
	var window *application.WebviewWindow
	service, closeService, hasActiveTasks := desktop.New(ctx, workspace, logger, func() {
		app.Event.Emit("block:tasks-changed")
	})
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
		Logger:     wailsLogger,
		Assets:     application.AssetOptions{Handler: application.AssetFileServerFS(frontend.Assets())},
		Services:   []application.Service{application.NewService(service)},
		ShouldQuit: canQuit,
		OnShutdown: stop,
	})
	if err := requireSupportedWebView(app); err != nil {
		return err
	}
	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:                 "Block",
		URL:                   "/",
		Width:                 windowWidth,
		Height:                windowHeight,
		MinWidth:              windowWidth,
		MinHeight:             windowHeight,
		MaxWidth:              windowWidth,
		MaxHeight:             windowHeight,
		DisableResize:         true,
		Frameless:             true,
		MaximiseButtonState:   application.ButtonDisabled,
		FullscreenButtonState: application.ButtonDisabled,
		Mac: application.MacWindow{
			CollectionBehavior: application.MacWindowCollectionBehaviorFullScreenNone,
		},
	})
	if runtime.GOOS == "darwin" {
		window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
			// Wails creates the initial AppKit window one point smaller on each axis.
			if width, height := window.Size(); width != windowWidth || height != windowHeight {
				window.SetSize(windowWidth, windowHeight)
			}
		})
	}
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if !canQuit() {
			event.Cancel()
		}
	})
	return app.Run()
}
