package launcher

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// The LWJGL Java and 3.3.1 native JARs are from Mojang's 1.8.9 and 1.19
// manifests. The LWJGL 2 native comes from MinecraftMachina's
// 2.9.4-20150209-mmachina.2 release. The narration replacements come from
// HMCL's macos-arm64 map at cc667628d6f048776414aa5121c6349d236c9bc1.
// The early LWJGL 3 icon workaround uses GameParrot's pinned GLFW build.
//
//go:embed macos_arm64_lwjgl.json
var macOSARM64RecipeData []byte

type macOSARM64Module struct {
	JAR    Artifact
	Native Artifact
}

type macOSARM64Recipes struct {
	LegacyJava   map[string]Library
	LegacyNative Artifact
	Modern       map[string]macOSARM64Module
	Bridge       Library
	Narrator     Library
	GLFW         Artifact
}

var loadMacOSARM64Recipes = sync.OnceValues(func() (macOSARM64Recipes, error) {
	var recipes macOSARM64Recipes
	err := json.Unmarshal(macOSARM64RecipeData, &recipes)
	return recipes, err
})

const macOSARM64Native = "natives-macos-arm64"

type macOSCommunityRecipe int

const (
	noMacOSCommunityRecipe macOSCommunityRecipe = iota
	macOSLWJGL2
	macOSLWJGL3WithGLFW
	macOSLWJGL3
)

func (m Manifest) macOSARM64Recipe() macOSCommunityRecipe {
	release, ok := parseModVersion(m.vanillaReleaseID())
	if !ok || release[0] != 1 {
		return noMacOSCommunityRecipe
	}
	if m.MainClass == mojangLaunchWrapper && slices.Compare(release[:], []uint32{1, 5, 2, 0}) <= 0 {
		return macOSLWJGL2
	}
	if m.MainClass != "net.minecraft.client.main.Main" {
		return noMacOSCommunityRecipe
	}
	switch {
	case slices.Compare(release[:], []uint32{1, 6, 1, 0}) < 0:
		return noMacOSCommunityRecipe
	case release[1] < 13:
		return macOSLWJGL2
	case release[1] < 18:
		return macOSLWJGL3WithGLFW
	case slices.Compare(release[:], []uint32{1, 18, 2, 0}) <= 0:
		return macOSLWJGL3
	default:
		return noMacOSCommunityRecipe
	}
}

func (m Manifest) macOSLibraries(arch string) (libraries, replacements []Library, err error) {
	recipe := noMacOSCommunityRecipe
	if arch == "arm64" {
		recipe = m.macOSARM64Recipe()
	}
	var recipes macOSARM64Recipes
	if recipe != noMacOSCommunityRecipe {
		recipes, err = loadMacOSARM64Recipes()
		if err != nil {
			return nil, nil, fmt.Errorf("read built-in macOS ARM64 library recipes: %w", err)
		}
	}

	for _, lib := range m.Libraries {
		// Mojang lists both macOS classifiers with OS-only rules. LWJGL
		// must see the classifier for the selected JVM, even under Rosetta.
		name, _, _ := strings.Cut(lib.Name, "@")
		_, classifier, _ := strings.Cut(name, ":natives-")
		switch classifier {
		case "macos", "macos-patch", "osx":
			if arch == "arm64" {
				continue
			}
		case "macos-arm64", "osx-arm64":
			if arch == "amd64" {
				continue
			}
		}
		if recipe == noMacOSCommunityRecipe {
			libraries = append(libraries, lib)
			continue
		}
		replacement, replace, err := recipes.replace(lib, recipe)
		if err != nil {
			return nil, nil, err
		}
		if replace {
			if replacement.Name == "" {
				continue
			}
			replacement.Rules = lib.Rules
			lib = replacement
			replacements = append(replacements, lib)
		}
		libraries = append(libraries, lib)
	}
	return libraries, replacements, nil
}

func (r macOSARM64Recipes) replace(lib Library, recipe macOSCommunityRecipe) (Library, bool, error) {
	native := lib.Natives["osx"] != ""
	if native && strings.HasPrefix(lib.Name, "tv.twitch:twitch-platform:") {
		return Library{}, true, nil
	}
	switch lib.Name {
	case "ca.weblite:java-objc-bridge:1.0.0":
		if native {
			return Library{}, true, nil
		}
		return r.Bridge, true, nil
	case "com.mojang:text2speech:1.10.3":
		if !native {
			return r.Narrator, true, nil
		}
		fallthrough
	case "com.mojang:text2speech:1.11.3", "com.mojang:text2speech:1.12.4", "net.java.jinput:jinput-platform:2.0.5":
		if native {
			return Library{}, true, nil
		}
		return lib, false, nil
	}

	parts := strings.Split(lib.Name, ":")
	if len(parts) != 3 {
		return lib, false, nil
	}
	module := parts[1]
	switch {
	case recipe == macOSLWJGL2 && parts[0] == "org.lwjgl.lwjgl":
		if replacement, ok := r.LegacyJava[module]; ok {
			return replacement, true, nil
		}
		if module == "lwjgl-platform" && native {
			lib.Name = "org.lwjgl.lwjgl:lwjgl-platform:2.9.4-20150209-mmachina.2"
			lib.Downloads.Artifact = nil
			lib.Downloads.Classifiers = map[string]Artifact{macOSARM64Native: r.LegacyNative}
			lib.Natives = map[string]string{"osx": macOSARM64Native}
			return lib, true, nil
		}
	case recipe != macOSLWJGL2 && parts[0] == "org.lwjgl":
		pair, ok := r.Modern[module]
		if !ok {
			return Library{}, false, fmt.Errorf("no macOS ARM64 library recipe for %s", lib.Name)
		}
		lib.Name = "org.lwjgl:" + module + ":3.3.1"
		lib.Downloads.Artifact = &pair.JAR
		if len(lib.Natives) != 0 {
			lib.Name += ":" + macOSARM64Native
			lib.Downloads.Artifact = &pair.Native
			lib.Downloads.Classifiers = nil
			lib.Natives = nil
		}
		return lib, true, nil
	}
	return lib, false, nil
}

func (p *Plan) macOSARM64Arguments(root *os.Root, manifest Manifest) error {
	switch manifest.macOSARM64Recipe() {
	case macOSLWJGL2:
		p.jvm = append(p.jvm, "-Dorg.lwjgl.librarypath=${natives_directory}")
	case macOSLWJGL3WithGLFW:
		recipes, err := loadMacOSARM64Recipes()
		if err != nil {
			return err
		}
		glfw := recipes.GLFW
		relative, err := LibraryPath("dev.block:macos-glfw:3@dylib", "", glfw)
		if err != nil {
			return err
		}
		before := len(p.missing)
		if err := p.needFile(root, relative); err != nil {
			return err
		}
		if len(p.missing) > before {
			glfw.Path = relative
			p.missingARM64Libraries = append(p.missingARM64Libraries, glfw)
		}
		p.jvm = append(p.jvm, "-Dorg.lwjgl.glfw.libname="+filepath.Join(p.workspace.root, relative))
	}
	return nil
}
