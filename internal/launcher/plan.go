package launcher

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/zeithrold/block/internal/gamesession"
	"github.com/zeithrold/block/internal/javaruntime"
)

type Plan struct {
	Version string
	GameDir string
	Java    javaruntime.Runtime
	missing []string

	workspace Workspace
	settings  settings
	mainClass string
	vars      map[string]string
	jvm       []string
	game      []string
	natives   []nativeArchive
	assets    []assetCopy

	missingARM64Libraries []Artifact
}

func (w Workspace) Plan(ctx context.Context, id, javaName string) (Plan, error) {
	settings, err := w.readSettings()
	if err != nil {
		return Plan{}, err
	}
	version, err := w.resolveVersion(id)
	if err != nil {
		return Plan{}, err
	}
	java, err := selectJava(ctx, settings, version.manifest, javaName)
	if err != nil {
		return Plan{}, err
	}
	return w.buildPlan(version, settings, java, "")
}

func selectJava(ctx context.Context, settings settings, manifest Manifest, javaName string) (javaruntime.Runtime, error) {
	registry, err := javaruntime.Open()
	if err != nil {
		return javaruntime.Runtime{}, err
	}
	if javaName == "" {
		javaName = settings.Java.Runtime
	}
	return registry.Select(ctx, javaName, manifest.launchJavaMajor(runtime.GOOS, runtime.GOARCH))
}

func (w Workspace) buildPlan(v version, settings settings, java javaruntime.Runtime, stagedDir string) (Plan, error) {
	root, err := os.OpenRoot(w.root)
	if err != nil {
		return Plan{}, err
	}
	defer func() { _ = root.Close() }()
	p := Plan{
		Version: v.id, GameDir: filepath.Join(w.root, gameDirectory(v.id, settings.Launch.DataMode)),
		Java: java, workspace: w, settings: settings, mainClass: v.manifest.MainClass,
	}
	versionDir := filepath.Join("versions", v.id)
	client := versionFile(v.clientJarID, ".jar")
	if stagedDir != "" {
		versionDir = stagedDir
		client = filepath.Join(stagedDir, v.id+".jar")
	}
	if err := w.checkGameDataMode(settings, v.manifest.Block); err != nil {
		return Plan{}, err
	}
	if mod := v.manifest.Block; mod != nil && mod.OptiFineMod != "" {
		active := filepath.Join(versionDir, "mods", mod.OptiFineMod)
		info, activeErr := root.Stat(active)
		if errors.Is(activeErr, fs.ErrNotExist) {
			if disabled, err := root.Stat(active + ".disabled"); err == nil && disabled.Mode().IsRegular() {
				info = disabled
			}
		}
		if info == nil || !info.Mode().IsRegular() {
			if err := p.needFile(root, active); err != nil {
				return Plan{}, err
			}
		}
	}
	if err := p.needFile(root, client); err != nil {
		return Plan{}, err
	}
	platform := host(java)
	libraries, replacements, err := v.manifest.runtimeLibraries(runtime.GOOS, java.Arch, platform)
	if err != nil {
		return Plan{}, err
	}
	classpath, err := p.libraries(root, libraries, platform, client)
	if err != nil {
		return Plan{}, err
	}
	if err := p.recordMissingARM64Libraries(replacements, false); err != nil {
		return Plan{}, err
	}
	if runtime.GOOS == "darwin" && runtime.GOARCH == "arm64" && v.manifest.Type == "release" {
		// Earlier installations may cache only one architecture's Mojang
		// libraries. Recover the stock files needed by the selected Java.
		if err := p.recordMissingARM64Libraries(libraries, true); err != nil {
			return Plan{}, err
		}
	}
	assetsRoot := filepath.Join(w.root, "assets")
	gameAssets, err := p.assetPaths(root, v.manifest.AssetIndex.ID, assetsRoot)
	if err != nil {
		return Plan{}, err
	}
	p.vars = map[string]string{
		"version_name": v.id, "version_type": v.manifest.Type,
		"game_directory": p.GameDir, "assets_root": assetsRoot, "game_assets": gameAssets,
		"assets_index_name": v.manifest.AssetIndex.ID, "library_directory": filepath.Join(w.root, "libraries"),
		"launcher_name": "Block", "launcher_version": "0", "classpath": classpath,
		"classpath_separator": string(os.PathListSeparator), "resolution_width": "854", "resolution_height": "480",
	}
	manifest := v.manifest
	if runtime.GOOS == "windows" && java.Arch == "arm64" && manifest.MainClass == mojangLaunchWrapper &&
		manifest.windowsARM64CommunityRecipe() {
		p.mainClass = windowsARM64Wrapper
		manifest.LegacyArgs = windowsARM64WrapperArgs
	}
	if err := p.arguments(root, manifest, platform); err != nil {
		return Plan{}, err
	}
	if runtime.GOOS == "darwin" && java.Arch == "arm64" {
		if err := p.macOSARM64Arguments(root, manifest); err != nil {
			return Plan{}, err
		}
	}
	if _, err := p.args(gamesession.Session{}, "", ""); err != nil {
		return Plan{}, err
	}
	slices.Sort(p.missing)
	p.missing = slices.Compact(p.missing)
	return p, nil
}

func (w Workspace) checkGameDataMode(settings settings, game *CreatedGame) error {
	if game != nil {
		if game.Modpack != nil {
			if err := checkPackIsolation(settings); err != nil {
				return err
			}
		}
		if game.OptiFineMod != "" {
			return w.checkManagedMod(settings, game.OptiFineMod)
		}
	}
	return nil
}

// PlanCreated prepares validation for a staged game with the launch planner.
func (w Workspace) PlanCreated(m Manifest, stagedDir string, java javaruntime.Runtime) (Plan, error) {
	settings, err := w.readSettings()
	if err != nil {
		return Plan{}, err
	}
	if java.Arch == "" {
		java = hostJava()
	}
	return w.buildPlan(version{id: m.ID, manifest: m}, settings, java, stagedDir)
}

// MissingARM64Libraries lists missing files supplied by Block's built-in
// recipes or needed when switching JVM architectures on Apple silicon.
// Paths are relative to the Minecraft workspace.
func (p Plan) MissingARM64Libraries() []Artifact {
	return slices.Clone(p.missingARM64Libraries)
}

func (p *Plan) recordMissingARM64Libraries(replacements []Library, mojangOnly bool) error {
	if len(replacements) == 0 || len(p.missing) == 0 {
		return nil
	}
	missing := make(map[string]bool, len(p.missing))
	for _, path := range p.missing {
		missing[path] = true
	}
	for _, artifact := range p.missingARM64Libraries {
		delete(missing, artifact.Path)
	}
	for _, lib := range replacements {
		artifacts, err := lib.InstallArtifacts("")
		if err != nil {
			return err
		}
		for _, artifact := range artifacts {
			if !missing[artifact.Path] {
				continue
			}
			if mojangOnly && (!strings.HasPrefix(artifact.URL, "https://libraries.minecraft.net/") ||
				artifact.Size <= 0 || !assetHash.MatchString(artifact.SHA1)) {
				continue
			}
			p.missingARM64Libraries = append(p.missingARM64Libraries, artifact)
			delete(missing, artifact.Path)
		}
	}
	return nil
}

func hostJava() javaruntime.Runtime {
	arch := runtime.GOARCH
	switch arch {
	case "arm64":
		arch = "aarch64"
	case "386":
		arch = "x86"
	}
	return javaruntime.Runtime{Arch: runtime.GOARCH, JavaArch: arch}
}

func (p Plan) DataMode() string {
	return p.settings.Launch.DataMode
}

func (p Plan) Validate() error {
	if len(p.missing) == 0 {
		return nil
	}
	const limit = 10
	shown := p.missing[:min(len(p.missing), limit)]
	extra := ""
	if len(p.missing) > limit {
		extra = fmt.Sprintf("\n  … and %d more", len(p.missing)-limit)
	}
	return fmt.Errorf("version %q is missing %d file(s) under %s\n  %s%s", p.Version, len(p.missing), p.workspace.root, strings.Join(shown, "\n  "), extra)
}

func (p *Plan) needFile(root *os.Root, relative string) error {
	if !filepath.IsLocal(relative) {
		return fmt.Errorf("invalid Minecraft file path %q", relative)
	}
	info, err := root.Stat(relative)
	if errors.Is(err, fs.ErrNotExist) {
		p.missing = append(p.missing, relative)
		return nil
	}
	if err != nil {
		return fmt.Errorf("check %s: %w", relative, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s must be a regular file", relative)
	}
	return nil
}
