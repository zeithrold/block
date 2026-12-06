// Command build packages one Block desktop target from the repository root.
//
//  1. Prepare the native toolchain and build frontend/dist. CI generates the
//     Wails bindings and runs pnpm before calling this command. Locally, run
//     just desktop-frontend to prepare the same assets.
//  2. Compile cmd/block with the production tag to embed the frontend. Release
//     jobs can also inject the Microsoft client ID and CurseForge key at link time.
//  3. Package the executable for the target OS. macOS merges both slices into a
//     signed Universal app and packages it as a ZIP and a drag-to-install image.
//     Windows links the icon and manifest into Block.exe and zips it. Linux
//     reuses one executable for the tarball, distribution packages and AppImage.
//  4. Move finished packages from staging to the output directory. CI then
//     uploads each package as its own artifact.
//
// The run subcommand uses the same native compiler settings and launches the
// local executable. Wails uses run --dev to load the frontend from Vite.
package main

import (
	"archive/zip"
	"context"
	"debug/buildinfo"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
)

const (
	module      = "github.com/zeithrold/block"
	desktopDir  = "cmd/block"
	iconPath    = desktopDir + "/assets/appicon.png"
	macOSMinVer = "13.3"
)

var (
	clientIDPattern = regexp.MustCompile(`^[[:xdigit:]]{8}(-[[:xdigit:]]{4}){3}-[[:xdigit:]]{12}$`)
	apiKeyPattern   = regexp.MustCompile(`^[-a-zA-Z0-9$./_+=]+$`)
)

type desktopBuild struct {
	ctx      context.Context
	targetOS string
	arch     string
	stage    string
	ldflags  string
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 1 && args[0] == "run" {
		return runLocal(ctx, false)
	}
	if len(args) == 2 && args[0] == "run" && args[1] == "--dev" {
		return runLocal(ctx, true)
	}
	if len(args) != 3 {
		return errors.New("usage: go run ./cmd/build run [--dev] or go run ./cmd/build <os> <arch> <output-directory>")
	}
	targetOS, arch := args[0], args[1]
	var name string
	switch targetOS + "/" + arch {
	case "darwin/universal":
		name = "block-macos-universal.zip"
	case "windows/amd64":
		name = "block-windows-amd64.zip"
	case "windows/arm64":
		name = "block-windows-arm64.zip"
	case "linux/amd64":
		name = "block-linux-amd64.tar.gz"
	case "linux/arm64":
		name = "block-linux-arm64.tar.gz"
	default:
		return fmt.Errorf("unsupported desktop target %s/%s", targetOS, arch)
	}

	ldflags, err := linkFlags()
	if err != nil {
		return err
	}
	output, err := filepath.Abs(args[2])
	if err != nil {
		return err
	}
	if err := os.MkdirAll(output, 0o750); err != nil { // #nosec G703 -- The caller explicitly selects the output directory.
		return err
	}
	root, err := os.OpenRoot(output)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	// Stage on the output filesystem so the last rename exposes a complete archive.
	stage, err := os.MkdirTemp(output, ".block-build-")
	if err != nil {
		return err
	}
	defer func() { _ = root.RemoveAll(filepath.Base(stage)) }()
	archive := filepath.Join(stage, name)
	names := []string{name}
	build := desktopBuild{ctx: ctx, targetOS: targetOS, arch: arch, stage: stage, ldflags: ldflags}
	switch targetOS {
	case "darwin":
		const imageName = "block-macos-universal.dmg"
		names = append(names, imageName)
		err = build.macOS(archive, filepath.Join(stage, imageName))
	case "windows":
		err = build.windows(archive)
	case "linux":
		names, err = build.linux(name)
	}
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := root.Rename(filepath.Join(filepath.Base(stage), name), name); err != nil {
			return err
		}
		fmt.Println(filepath.Join(output, name))
	}
	return nil
}

func linkFlags() (string, error) {
	flags := "-s -w"
	if clientID := os.Getenv("MICROSOFT_CLIENT_ID"); clientID != "" {
		if !clientIDPattern.MatchString(clientID) {
			return "", errors.New("MICROSOFT_CLIENT_ID must be a UUID")
		}
		flags += " -X " + module + "/internal/buildconfig.MicrosoftClientID=" + clientID
	}
	if apiKey := os.Getenv("CURSEFORGE_API_KEY"); apiKey != "" {
		if !apiKeyPattern.MatchString(apiKey) {
			return "", errors.New("CURSEFORGE_API_KEY contains invalid characters")
		}
		flags += " -X " + module + "/internal/buildconfig.CurseForgeAPIKey=" + apiKey
	}
	return flags, nil
}

func (b desktopBuild) compile(arch, output string, options ...string) error {
	ldflags := b.ldflags
	if b.targetOS == "windows" {
		ldflags += " -H=windowsgui"
	}
	args := []string{"-trimpath", "-buildvcs=false", "-tags", "production", "-ldflags", ldflags}
	return b.buildExecutable(arch, output, append(args, options...)...)
}

func (b desktopBuild) buildExecutable(arch, output string, options ...string) error {
	env := []string{"GOOS=" + b.targetOS, "GOARCH=" + arch, "CGO_ENABLED=1"}
	switch b.targetOS {
	case "darwin":
		// Match the deployment target in Info.plist during both CGO compilation and linking.
		env = append(env,
			"MACOSX_DEPLOYMENT_TARGET="+macOSMinVer,
			"CGO_CFLAGS=-mmacosx-version-min="+macOSMinVer,
			"CGO_LDFLAGS=-mmacosx-version-min="+macOSMinVer,
		)
	case "windows":
		// The Windows backend uses the system WebView2 runtime through Go bindings.
		env = append(env, "CGO_ENABLED=0")
	}
	args := []string{"build", "-o", output}
	args = append(args, options...)
	if err := execute(b.ctx, env, "go", append(args, "./"+desktopDir)...); err != nil {
		return err
	}
	info, err := buildinfo.ReadFile(output)
	if err != nil {
		return err
	}
	for _, setting := range info.Settings {
		if setting.Key == "GOARCH" && setting.Value == arch {
			return nil
		}
	}
	return fmt.Errorf("%s does not contain a Go build for %s", output, arch)
}

func (b desktopBuild) macOS(archive, image string) error {
	if _, err := exec.LookPath("dmgbuild"); err != nil {
		return fmt.Errorf("install dmgbuild and add it to PATH for macOS packaging: %w", err)
	}
	bundle := filepath.Join(b.stage, "Block.app")
	dmgSettings := filepath.Join(b.stage, "dmg-settings.json")
	if err := writeDMGSettings(dmgSettings, bundle); err != nil {
		return err
	}
	contents := filepath.Join(bundle, "Contents")
	binDir := filepath.Join(contents, "MacOS")
	resources := filepath.Join(contents, "Resources")
	for _, dir := range []string{binDir, resources} {
		if err := os.MkdirAll(dir, 0o755); err != nil { // #nosec G301 -- The app bundle needs traversable directories after distribution.
			return err
		}
	}
	if err := copyFile(desktopDir+"/Info.plist", filepath.Join(contents, "Info.plist")); err != nil {
		return err
	}
	if err := b.generateIcons(filepath.Join(resources, "Block.icns"), filepath.Join(b.stage, "Block.ico")); err != nil {
		return err
	}
	intel := filepath.Join(b.stage, "Block-amd64")
	apple := filepath.Join(b.stage, "Block-arm64")
	if err := b.compile("amd64", intel); err != nil {
		return err
	}
	if err := b.compile("arm64", apple); err != nil {
		return err
	}
	binary := filepath.Join(binDir, "Block")
	// Sign the assembled bundle so the signature covers the Universal binary and resources.
	for _, command := range [][]string{
		{"lipo", "-create", intel, apple, "-output", binary},
		{"lipo", binary, "-verify_arch", "x86_64"},
		{"lipo", binary, "-verify_arch", "arm64"},
		{"codesign", "--force", "--sign", "-", bundle},
		{"codesign", "--verify", "--strict", bundle},
		{"dmgbuild", "-s", dmgSettings, "Block", image},
		{"hdiutil", "verify", image},
		{"ditto", "-c", "-k", "--keepParent", bundle, archive},
	} {
		if err := execute(b.ctx, nil, command[0], command[1:]...); err != nil {
			return err
		}
	}
	return nil
}

func writeDMGSettings(path, bundle string) error {
	// Match the glass panels and arrow in the 600 × 360 pt Finder background.
	// Let Finder handle file extensions to avoid changing the bundle's FinderInfo.
	settings, err := json.Marshal(map[string]any{
		"title":      "Block",
		"background": "cmd/build/macos/background.tiff",
		"format":     "ULFO",
		"icon-size":  112,
		"text-size":  13,
		"window": map[string]map[string]int{
			"position": {"x": 120, "y": 120},
			"size":     {"width": 600, "height": 360},
		},
		"contents": []map[string]any{
			{"type": "file", "path": bundle, "x": 165, "y": 164},
			{"type": "link", "path": "/Applications", "x": 435, "y": 164},
		},
	})
	if err != nil {
		return err
	}
	return os.WriteFile(path, settings, 0o600) // #nosec G703 -- The caller supplies a fixed filename in the build staging directory.
}

func (b desktopBuild) windows(archive string) error {
	icon := filepath.Join(b.stage, "Block.ico")
	if err := b.generateIcons(filepath.Join(b.stage, "Block.icns"), icon); err != nil {
		return err
	}
	resources, err := os.MkdirTemp(desktopDir, ".windows-resources.")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(resources) }()
	if err := os.WriteFile(filepath.Join(resources, "resources.go"), []byte("package resources\n"), 0o600); err != nil {
		return err
	}
	resource := filepath.Join(resources, "icon_windows_"+b.arch+".syso")
	if err := execute(b.ctx, nil, "wails3", "generate", "syso", "-arch", b.arch, "-icon", icon,
		"-manifest", desktopDir+"/assets/Block.exe.manifest", "-out", resource); err != nil {
		return err
	}
	// The linker opens .syso files by their real paths, so keep the generated
	// object on disk and use the overlay to add its package import to cmd/block.
	importFile := filepath.Join(b.stage, "icon-import.go")
	source := fmt.Sprintf("package main\nimport _ %q\n", module+"/"+filepath.ToSlash(resources))
	if err := os.WriteFile(importFile, []byte(source), 0o600); err != nil {
		return err
	}
	overlay, err := json.Marshal(struct{ Replace map[string]string }{
		Replace: map[string]string{desktopDir + "/icon_resources_windows.go": importFile},
	})
	if err != nil {
		return err
	}
	overlayFile := filepath.Join(b.stage, "icon-overlay.json")
	if err := os.WriteFile(overlayFile, overlay, 0o600); err != nil {
		return err
	}
	executable := filepath.Join(b.stage, "Block.exe")
	if err := b.compile(b.arch, executable, "-overlay", overlayFile); err != nil {
		return err
	}
	return zipFile(archive, executable)
}

func (b desktopBuild) generateIcons(mac, windows string) error {
	return execute(b.ctx, nil, "wails3", "generate", "icons", "-input", iconPath, "-macfilename", mac, "-windowsfilename", windows)
}

func execute(ctx context.Context, env []string, tool string, args ...string) error {
	cmd := exec.CommandContext(ctx, tool, args...) // #nosec G204 G702 -- Build tools are fixed in code and receive arguments directly.
	if len(env) != 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(cmd.Path), err)
	}
	return nil
}

func copyFile(source, destination string) error {
	data, err := os.ReadFile(source) // #nosec G304 -- Read the checked-in app icon or bundle plist.
	if err != nil {
		return err
	}
	return os.WriteFile(destination, data, 0o644) // #nosec G306 G703 -- Public resources are written to fixed paths in staging.
}

func zipFile(archive, source string) (err error) {
	input, err := os.Open(source) // #nosec G304 -- Package the executable just built in the staging directory.
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, input.Close()) }()
	out, err := os.Create(archive) // #nosec G304 G703 -- Write the validated archive name inside the staging directory.
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, out.Close()) }()
	writer := zip.NewWriter(out)
	defer func() { err = errors.Join(err, writer.Close()) }()
	entry, err := writer.Create(filepath.Base(source))
	if err != nil {
		return err
	}
	_, err = io.Copy(entry, input)
	return err
}
