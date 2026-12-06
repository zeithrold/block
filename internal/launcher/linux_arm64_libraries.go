package launcher

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"path"
	"strings"
	"sync"
)

// The artifact URLs, sizes and digests are derived from PrismLauncher's
// meta-launcher at 6c8bebf34f44292249953cf8ab2765be5876b7ed. The custom
// FreeType build used by its 3.4.1 recipe also supplies the matching 3.4.3
// Mojang FreeType native. The 3.4.1 sizes are from the published JARs, checked
// against their pinned SHA-1 values. See https://github.com/PrismLauncher/meta-launcher.
//
//go:embed linux_arm64_lwjgl.json
var linuxARM64RecipeData []byte

type linuxARM64Recipes struct {
	LWJGL2      map[string]Library
	EarlyLWJGL3 map[string]Library
	NativeJARs  map[string]map[string]Artifact
}

var loadLinuxARM64Recipes = sync.OnceValues(func() (linuxARM64Recipes, error) {
	var recipes linuxARM64Recipes
	err := json.Unmarshal(linuxARM64RecipeData, &recipes)
	return recipes, err
})

const (
	linuxNative      = "natives-linux"
	linuxARM64Native = "natives-linux-arm64"
)

func (r linuxARM64Recipes) apply(original []Library, target platform) (libraries, replacements []Library, err error) {
	// Native classifiers provided by the manifest take precedence over recipes.
	provided := make(map[string]bool)
	for _, lib := range original {
		coordinate, isARM64Native := strings.CutSuffix(lib.Name, ":"+linuxARM64Native)
		if !isARM64Native && lib.Natives["linux"] != linuxARM64Native {
			continue
		}
		if enabled, err := allowed(lib.Rules, target); err != nil {
			return nil, nil, fmt.Errorf("library %s: %w", lib.Name, err)
		} else if enabled {
			provided[coordinate] = true
		}
	}

	for _, lib := range original {
		parts := strings.SplitN(lib.Name, ":", 4)
		if len(parts) < 3 {
			libraries = append(libraries, lib)
			continue
		}
		group, module, version := parts[0], parts[1], parts[2]
		key := group + ":" + module
		// Mojang's optional profiler and old narrator ship x86-64 Linux natives.
		// Keep their Java APIs available so the client can run without them.
		switch lib.Name {
		case "com.mojang:jtracy:1.0.29:natives-linux",
			"com.mojang:jtracy:1.0.36:natives-linux",
			"com.mojang:jtracy:1.0.37:natives-linux",
			"com.mojang:jtracy:1.14.38:natives-linux":
			continue
		}
		oldNarrator := key == "com.mojang:text2speech" &&
			(version == "1.10.3" || version == "1.11.3" || version == "1.12.4")
		if len(parts) == 4 && parts[3] == linuxNative && group == "org.lwjgl" {
			if provided[key+":"+version] {
				continue
			}
			if artifact, ok := r.NativeJARs[version][module]; ok {
				lib.Name = key + ":" + version + ":" + linuxARM64Native
				lib.Downloads.Artifact = &artifact
				// Keep third-party binaries apart from identically named upstream ones.
				artifact.Path = path.Join("dev/block/linux-arm64", artifact.SHA1, module+".jar")
				replacements = append(replacements, lib)
			} else if enabled, err := allowed(lib.Rules, target); err != nil {
				return nil, nil, fmt.Errorf("library %s: %w", lib.Name, err)
			} else if enabled {
				return nil, nil, fmt.Errorf("no Linux ARM64 native library recipe for %s", lib.Name)
			}
		} else if len(parts) == 3 && lib.Natives["linux"] == linuxNative &&
			(provided[lib.Name] || oldNarrator) {
			if !lib.HasMainArtifact() {
				continue
			}
			lib.Natives = nil
			lib.Downloads.Classifiers = nil
		} else if len(parts) == 3 && !provided[lib.Name] {
			var replacement Library
			switch {
			case group == "org.lwjgl.lwjgl" && strings.HasPrefix(version, "2.9.") &&
				!provided["org.lwjgl.lwjgl:lwjgl-platform:"+version]:
				replacement = r.LWJGL2[key]
			case key == "net.java.jinput:jinput-platform" && version == "2.0.5":
				replacement = r.LWJGL2[key]
			case group == "org.lwjgl" && (version == "3.1.6" || version == "3.2.1" || version == "3.2.2"):
				replacement = r.EarlyLWJGL3[key]
			}
			if replacement.Name != "" {
				replacement.Rules = lib.Rules
				lib = replacement
				replacements = append(replacements, lib)
			}
		}
		libraries = append(libraries, lib)
	}
	return libraries, replacements, nil
}
