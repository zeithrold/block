package launcher

import "testing"

func TestWindowsARM64CommunityLibraries(t *testing.T) {
	for _, test := range []struct {
		version, oldVersion, newVersion string
		java                            int
	}{
		{"1.6.1", "2.9.0", "2.9.3-rc1", 8},
		{"1.7.3", "2.9.1-nightly-20131120", "2.9.3-rc1", 8},
		{"1.8", "2.9.1", "2.9.3-rc1", 8},
		{"1.13", "3.1.6", "3.3.2", 8},
		{"1.14.2", "3.2.1", "3.3.2", 8},
		{"1.17", "3.2.2", "3.3.2", 16},
		{"1.18.2", "3.2.2", "3.3.1", 17},
	} {
		t.Run(test.version, func(t *testing.T) {
			main := Library{Name: "org.lwjgl:lwjgl:" + test.oldVersion}
			native := Library{Name: main.Name, Natives: map[string]string{"windows": "natives-windows"}}
			if test.newVersion == "2.9.3-rc1" {
				main.Name = "org.lwjgl.lwjgl:lwjgl:" + test.oldVersion
				native.Name = "org.lwjgl.lwjgl:lwjgl-platform:" + test.oldVersion
			}
			narrator := Library{Name: "com.mojang:text2speech:1.11.3"}
			narratorNative := Library{Name: narrator.Name, Natives: native.Natives}
			manifest := Manifest{
				Type: "release", MainClass: "net.minecraft.client.main.Main",
				Block:     &CreatedGame{Minecraft: test.version, ModLoader: "none"},
				Libraries: []Library{main, native, narratorNative, narrator},
			}
			manifest.JavaVersion.Major = test.java
			if got := manifest.launchJavaMajor("windows", "arm64"); got != 17 {
				t.Fatalf("got Java %d, want Java 17", got)
			}
			target := platform{name: "windows", arch: "aarch64", bits: "64"}
			libraries, replacements, err := manifest.runtimeLibraries("windows", "arm64", target)
			if err != nil || len(libraries) != 3 || libraries[2].Name != narrator.Name {
				t.Fatalf("got %v with replacements %v, %v", libraries, replacements, err)
			}
			if test.newVersion == "2.9.3-rc1" {
				wantMain, replacementCount := main.Name, 1
				if test.oldVersion != "2.9.0" {
					wantMain = "org.lwjgl.lwjgl:lwjgl:2.9.4-nightly-20150209"
					replacementCount++
				}
				if len(replacements) != replacementCount || libraries[0].Name != wantMain ||
					libraries[1].Downloads.Classifiers[windowsARM64Native].SHA1 == "" {
					t.Fatalf("legacy recipe did not select the Java and native libraries: %v", libraries)
				}
			} else {
				wantMain := "org.lwjgl:lwjgl:" + test.newVersion
				wantNative := wantMain + ":" + windowsARM64Native
				if len(replacements) != 2 || libraries[0].Name != wantMain || libraries[1].Name != wantNative ||
					libraryKey(libraries[0].Name) == libraryKey(libraries[1].Name) {
					t.Fatalf("recipe must preserve both classpath entries: %v", libraries)
				}
			}
			manifest.Block.ModLoader = "forge:example"
			_, replacements, err = manifest.runtimeLibraries("windows", "arm64", target)
			if err != nil || len(replacements) != 0 || manifest.launchJavaMajor("windows", "arm64") != test.java {
				t.Fatalf("vanilla recipe applied to Forge: %v, %v", replacements, err)
			}
		})
	}
}

func TestWindowsARM64LegacyWrapper(t *testing.T) {
	manifest := Manifest{
		ID: "1.0", Type: "release", MainClass: mojangLaunchWrapper,
		LegacyArgs: "${auth_player_name} ${auth_session}",
		Libraries: []Library{
			{Name: "net.minecraft:launchwrapper:1.5"},
			{Name: "org.ow2.asm:asm-all:4.1"},
			{Name: "org.lwjgl.lwjgl:lwjgl:2.9.0"},
			{Name: "org.lwjgl.lwjgl:lwjgl-platform:2.9.0", Natives: map[string]string{"windows": "natives-windows"}},
		},
	}
	if got := manifest.launchJavaMajor("windows", "arm64"); got != 17 {
		t.Fatalf("got Java %d, want Java 17", got)
	}
	target := platform{name: "windows", arch: "aarch64", bits: "64"}
	libraries, replacements, err := manifest.runtimeLibraries("windows", "arm64", target)
	if err != nil || len(libraries) != 7 || len(replacements) != 6 {
		t.Fatalf("got %v with replacements %v, %v", libraries, replacements, err)
	}
	if libraries[2].Name != "org.mcphackers:launchwrapper:1.2.2" || libraries[2].Downloads.Artifact.SHA1 == "" {
		t.Fatalf("missing verified replacement wrapper: %v", libraries)
	}
	_, replacements, err = manifest.runtimeLibraries("windows", "amd64", target)
	if err != nil || len(replacements) != 0 || manifest.launchJavaMajor("windows", "amd64") != 8 {
		t.Fatalf("ARM64 wrapper applied to x64: %v, %v", replacements, err)
	}
}
