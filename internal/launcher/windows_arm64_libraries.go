package launcher

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// The LWJGL 2 archive and the 3.3.2 pairs come from HMCL's Windows ARM64
// natives.json at cc667628d6f048776414aa5121c6349d236c9bc1. The 3.3.1 pairs
// and 2.9.4 Java JARs come from Mojang's 1.19 and 1.8.9 manifests,
// respectively. The legacy wrapper artifacts
// follow MCPHackers' doc/org.mcphackers.launchwrapper.json for version 1.2.2.
//
//go:embed windows_arm64_lwjgl.json
var windowsARM64RecipeData []byte

type windowsARM64Module struct {
	JAR    Artifact
	Native Artifact
}

type windowsARM64Recipes struct {
	Legacy   Artifact
	LWJGL332 map[string]windowsARM64Module
	LWJGL331 map[string]windowsARM64Module
	LWJGL294 map[string]Library
	Wrapper  []Library
}

var loadWindowsARM64Recipes = sync.OnceValues(func() (windowsARM64Recipes, error) {
	var recipes windowsARM64Recipes
	err := json.Unmarshal(windowsARM64RecipeData, &recipes)
	return recipes, err
})

const (
	windowsARM64Native      = "natives-windows-arm64"
	mojangLaunchWrapper     = "net.minecraft.launchwrapper.Launch"
	windowsARM64Wrapper     = "org.mcphackers.launchwrapper.Launch"
	windowsARM64WrapperArgs = "--username ${auth_player_name} --session ${auth_session} --version ${version_name} " +
		"--gameDir ${game_directory} --assetsDir ${assets_root} --assetIndex ${assets_index_name} --width 854 --height 480"
)

func (m Manifest) launchJavaMajor(goos, arch string) int {
	if goos == "windows" && arch == "arm64" && m.windowsARM64CommunityRecipe() {
		return 17
	}
	return m.JavaMajor()
}

func (m Manifest) windowsARM64CommunityRecipe() bool {
	version, ok := parseModVersion(m.vanillaReleaseID())
	if !ok || version[0] != 1 {
		return false
	}
	switch m.MainClass {
	case mojangLaunchWrapper:
		return slices.Compare(version[:], []uint32{1, 5, 2, 0}) <= 0
	case "net.minecraft.client.main.Main":
		return slices.Compare(version[:], []uint32{1, 6, 1, 0}) >= 0 &&
			slices.Compare(version[:], []uint32{1, 18, 2, 0}) <= 0
	default:
		return false
	}
}

func (m Manifest) windowsARM64Libraries() (libraries, replacements []Library, err error) {
	recipes, err := loadWindowsARM64Recipes()
	if err != nil {
		return nil, nil, fmt.Errorf("read built-in Windows ARM64 library recipes: %w", err)
	}
	modules := recipes.LWJGL332
	lwjglVersion := "3.3.2"
	if m.JavaMajor() == 17 {
		// Minecraft 1.18.2 crashed with LWJGL 3.3.2 on the Windows ARM64
		// test guest and reached the menu with the 3.3.1 pair.
		modules = recipes.LWJGL331
		lwjglVersion = "3.3.1"
	}
	useWrapper := m.MainClass == mojangLaunchWrapper
	for _, lib := range m.Libraries {
		if windowsARM64OptionalNative(lib) || useWrapper && windowsARM64WrapperObsoleteLibrary(lib.Name) {
			continue
		}
		parts := strings.Split(lib.Name, ":")
		switch {
		case len(parts) == 3 && parts[0] == "org.lwjgl.lwjgl" && parts[1] == "lwjgl-platform" &&
			lib.Natives["windows"] != "":
			lib.Name = "org.glavo.hmcl:lwjgl2-natives:2.9.3-rc1"
			lib.Downloads.Artifact = nil
			lib.Downloads.Classifiers = map[string]Artifact{windowsARM64Native: recipes.Legacy}
			lib.Natives = map[string]string{"windows": windowsARM64Native}
			replacements = append(replacements, lib)
		case len(parts) == 3 && parts[0] == "org.lwjgl.lwjgl" &&
			(parts[2] == "2.9.1" || parts[2] == "2.9.1-nightly-20131120"):
			// The 2.9.1 Java bindings rendered only part of the menu on the
			// Windows ARM64 guest. The 2.9.4 bindings restored the full frame.
			if replacement, ok := recipes.LWJGL294[parts[0]+":"+parts[1]]; ok {
				replacement.Rules = lib.Rules
				lib = replacement
				replacements = append(replacements, lib)
			}
		case len(parts) == 3 && parts[0] == "org.lwjgl" &&
			(parts[2] == "3.1.6" || parts[2] == "3.2.1" || parts[2] == "3.2.2"):
			pair, ok := modules[parts[1]]
			if !ok {
				return nil, nil, fmt.Errorf("no Windows ARM64 native library recipe for %s", lib.Name)
			}
			lib.Name = parts[0] + ":" + parts[1] + ":" + lwjglVersion
			lib.Downloads.Artifact = &pair.JAR
			if lib.Natives["windows"] != "" {
				lib.Name += ":" + windowsARM64Native
				lib.Downloads.Artifact = &pair.Native
				lib.Downloads.Classifiers = nil
				lib.Natives = nil
			}
			replacements = append(replacements, lib)
		}
		libraries = append(libraries, lib)
	}
	if useWrapper {
		libraries = append(libraries, recipes.Wrapper...)
		replacements = append(replacements, recipes.Wrapper...)
	}
	return libraries, replacements, nil
}

func windowsARM64WrapperObsoleteLibrary(name string) bool {
	return strings.HasPrefix(name, "net.minecraft:launchwrapper:") ||
		strings.HasPrefix(name, "org.ow2.asm:") ||
		strings.HasPrefix(name, "org.json:json:")
}

// These optional classifiers publish x64 DLLs. Preserve their separate Java
// libraries for the narrator, controller input, and legacy Twitch client.
func windowsARM64OptionalNative(lib Library) bool {
	if lib.Natives["windows"] == "" {
		return false
	}
	return strings.HasPrefix(lib.Name, "com.mojang:text2speech:") ||
		lib.Name == "net.java.jinput:jinput-platform:2.0.5" ||
		strings.HasPrefix(lib.Name, "tv.twitch:twitch-platform:") ||
		strings.HasPrefix(lib.Name, "tv.twitch:twitch-external-platform:")
}
