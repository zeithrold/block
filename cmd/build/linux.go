package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const linuxDesktopFile = "cmd/build/linux/one.ztd.block.desktop"

func (b desktopBuild) linux(tarName string) ([]string, error) {
	if runtime.GOOS != "linux" || runtime.GOARCH != b.arch {
		return nil, fmt.Errorf("packaging requires a native Linux %s toolchain", b.arch)
	}
	binary := filepath.Join(b.stage, "block-desktop")
	icon := filepath.Join(b.stage, "block-desktop.png")
	if err := b.compile(b.arch, binary); err != nil {
		return nil, err
	}
	if err := copyFile(iconPath, icon); err != nil {
		return nil, err
	}
	if err := execute(b.ctx, nil, "tar", "-czf", filepath.Join(b.stage, tarName), "-C", b.stage,
		filepath.Base(binary), filepath.Base(icon)); err != nil {
		return nil, err
	}

	base := "block-linux-" + b.arch
	names, err := b.linuxInstallerPackages(base)
	if err != nil {
		return nil, err
	}
	appImage := base + ".appimage"
	if err := b.linuxAppImage(binary, icon, appImage); err != nil {
		return nil, err
	}
	return append(names, tarName, appImage), nil
}

func (b desktopBuild) linuxInstallerPackages(base string) ([]string, error) {
	version := strings.TrimPrefix(os.Getenv("BLOCK_VERSION"), "v")
	if version == "" {
		version = "0.0.0-dev"
	}
	env := []string{"BLOCK_PACKAGE_ARCH=" + b.arch, "BLOCK_PACKAGE_VERSION=" + version, "BLOCK_PACKAGE_DIR=" + b.stage}
	formats := []struct{ kind, extension string }{
		{"deb", ".deb"},
		{"rpm", ".rpm"},
		{"archlinux", ".pkg.tar.zst"},
	}
	var names []string
	for _, format := range formats {
		if err := execute(b.ctx, env, "wails3", "tool", "package", "-name", base, "-format", format.kind,
			"-config", "cmd/build/linux/nfpm.yaml", "-out", b.stage); err != nil {
			return nil, fmt.Errorf("package %s: %w", format.kind, err)
		}
		names = append(names, base+format.extension)
	}
	return names, nil
}

func (b desktopBuild) linuxAppImage(binary, icon, archive string) error {
	buildDir := filepath.Join(b.stage, "appimage")
	if err := execute(b.ctx, nil, "wails3", "generate", "appimage",
		"-binary", binary, "-icon", icon, "-desktopfile", linuxDesktopFile,
		"-builddir", buildDir, "-outputdir", b.stage); err != nil {
		return fmt.Errorf("package AppImage: %w", err)
	}
	// Wails names AppImages using the binary basename and the host CPU name.
	cpu := "x86_64"
	if b.arch == "arm64" {
		cpu = "aarch64"
	}
	source := filepath.Join(b.stage, "block-desktop-"+cpu+".AppImage")
	return os.Rename(source, filepath.Join(b.stage, archive))
}
