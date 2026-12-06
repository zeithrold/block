package launcher

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMacOSNativeClassifierFollowsJVM(t *testing.T) {
	manifest := Manifest{ID: "1.21.11", Type: "release", MainClass: "net.minecraft.client.main.Main", Libraries: []Library{
		{Name: "org.lwjgl:lwjgl:3.3.3"},
		{Name: "org.lwjgl:lwjgl:3.3.3:natives-macos"},
		{Name: "org.lwjgl:lwjgl:3.3.3:natives-macos-arm64"},
		{Name: "org.lwjgl:lwjgl-freetype:3.3.3:natives-macos-patch"},
	}}
	for _, test := range []struct {
		arch string
		want []string
	}{
		{"arm64", []string{"org.lwjgl:lwjgl:3.3.3", "org.lwjgl:lwjgl:3.3.3:natives-macos-arm64"}},
		{"amd64", []string{"org.lwjgl:lwjgl:3.3.3", "org.lwjgl:lwjgl:3.3.3:natives-macos", "org.lwjgl:lwjgl-freetype:3.3.3:natives-macos-patch"}},
	} {
		libs, replacements, err := manifest.runtimeLibraries("darwin", test.arch, platform{name: "osx"})
		if err != nil || len(replacements) > 0 {
			t.Fatalf("%s: replacements %v, %v", test.arch, replacements, err)
		}
		var names []string
		for _, lib := range libs {
			names = append(names, lib.Name)
		}
		if !slices.Equal(names, test.want) {
			t.Fatalf("%s: %v, want %v", test.arch, names, test.want)
		}
	}
}

func TestMacOSLegacyGLFWAndRosettaClasspath(t *testing.T) {
	stock := Library{Name: "org.lwjgl:lwjgl:3.1.6"}
	stock.Downloads.Artifact = &Artifact{Path: "stock-java.jar"}
	native := Library{Name: stock.Name, Natives: map[string]string{"osx": "natives-macos"}}
	native.Downloads.Classifiers = map[string]Artifact{"natives-macos": {Path: "stock-native.jar"}}
	manifest := Manifest{ID: "1.13", Type: "release", MainClass: "net.minecraft.client.main.Main", Libraries: []Library{stock, native}}
	where := t.TempDir()
	root, err := os.OpenRoot(where)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	target := platform{name: "osx", arch: "x86_64", bits: "64"}
	intel, replacements, err := manifest.runtimeLibraries("darwin", "amd64", target)
	if err != nil || len(replacements) != 0 {
		t.Fatalf("Rosetta libraries: %v, %v", replacements, err)
	}
	plan := Plan{workspace: Workspace{root: where}}
	cp, err := plan.libraries(root, intel, target, "client.jar")
	if err != nil || !strings.Contains(cp, "stock-java.jar") || len(plan.natives) != 1 ||
		filepath.Base(plan.natives[0].Path) != "stock-native.jar" {
		t.Fatalf("stock Java JAR and native archive must both be selected: %s, %v, %v", cp, plan.natives, err)
	}

	arm, replacements, err := manifest.runtimeLibraries("darwin", "arm64", platform{name: "osx", arch: "aarch64", bits: "64"})
	if err != nil || len(replacements) != 2 || len(arm) != 2 ||
		arm[0].Name != "org.lwjgl:lwjgl:3.3.1" || arm[1].Name != "org.lwjgl:lwjgl:3.3.1:natives-macos-arm64" {
		t.Fatalf("community Java JAR and native variant: %v, %v", arm, err)
	}
	if err := plan.macOSARM64Arguments(root, manifest); err != nil || len(plan.missingARM64Libraries) != 1 ||
		!strings.HasSuffix(plan.missingARM64Libraries[0].Path, "libglfw.dylib") {
		t.Fatalf("GLFW must be downloaded through the launch plan: %v, %v", plan.missingARM64Libraries, err)
	}
}
