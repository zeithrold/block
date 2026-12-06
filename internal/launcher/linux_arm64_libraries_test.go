package launcher

import (
	"slices"
	"strings"
	"testing"
)

func TestLinuxARM64ReleaseLibraries(t *testing.T) {
	target := platform{name: "linux", arch: "aarch64", bits: "64"}
	for _, test := range []struct {
		name, library, want, archive string
	}{
		{"1.0", "org.lwjgl.lwjgl:lwjgl:2.9.0", "org.lwjgl.lwjgl:lwjgl:2.9.4-nightly-20150209", ""},
		{"1.12.2", "org.lwjgl.lwjgl:lwjgl-platform:2.9.4-nightly-20150209", "org.lwjgl.lwjgl:lwjgl-platform:2.9.4-nightly-20150209", linuxARM64Native},
		{"1.13", "org.lwjgl:lwjgl:3.1.6", "org.lwjgl:lwjgl:3.2.2-gman64.1", linuxARM64Native},
		{"1.18.2", "org.lwjgl:lwjgl-tinyfd:3.2.2", "org.lwjgl:lwjgl-tinyfd:3.2.2-gman64.1", linuxARM64Native},
		{"1.19", "org.lwjgl:lwjgl-jemalloc:3.3.1:natives-linux", "org.lwjgl:lwjgl-jemalloc:3.3.1:natives-linux-arm64", ""},
		{"26.3", "org.lwjgl:lwjgl-freetype:3.4.3-mojang-2.15.0:natives-linux", "org.lwjgl:lwjgl-freetype:3.4.3-mojang-2.15.0:natives-linux-arm64", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			other := Library{Name: "net.example:dependency:1"}
			original := []Library{{Name: test.library}, other}
			manifest := Manifest{Type: "release", Libraries: original}
			libraries, replacements, err := manifest.runtimeLibraries("linux", "arm64", target)
			if err != nil {
				t.Fatal(err)
			}
			if len(libraries) != 2 || libraries[1].Name != other.Name || len(replacements) != 1 {
				t.Fatalf("got %v with replacements %v", libraries, replacements)
			}
			lib := libraries[0]
			if lib.Name != test.want || lib.Natives["linux"] != test.archive || original[0].Name != test.library {
				t.Fatalf("got %v from %v", lib, original)
			}
			if test.archive != "" {
				native := lib.Downloads.Classifiers[test.archive]
				if native.Size <= 0 || !assetHash.MatchString(native.SHA1) || !strings.HasPrefix(native.URL, "https://") {
					t.Fatalf("incomplete native artifact %v", native)
				}
			}
			for _, osArch := range [][2]string{{"linux", "amd64"}, {"darwin", "arm64"}, {"windows", "arm64"}} {
				got, patched, err := manifest.runtimeLibraries(osArch[0], osArch[1], target)
				if err != nil || len(patched) != 0 || !slices.EqualFunc(got, original, func(a, b Library) bool { return a.Name == b.Name }) {
					t.Fatalf("%v unexpectedly patched with %v, %v", osArch, patched, err)
				}
			}
		})
	}
}

func TestLinuxARM64UsesManifestNativeWhenProvided(t *testing.T) {
	target := platform{name: "linux", arch: "aarch64", bits: "64"}
	manifest := Manifest{Type: "release", Libraries: []Library{
		{Name: "org.lwjgl:lwjgl:3.9.0:natives-linux"},
		{Name: "org.lwjgl:lwjgl:3.9.0:natives-linux-arm64"},
	}}
	libraries, replacements, err := manifest.runtimeLibraries("linux", "arm64", target)
	if err != nil || len(replacements) != 0 || len(libraries) != 1 || libraries[0].Name != manifest.Libraries[1].Name {
		t.Fatalf("got %v, %v, %v", libraries, replacements, err)
	}
	manifest.Libraries = manifest.Libraries[:1]
	if _, _, err := manifest.runtimeLibraries("linux", "arm64", target); err == nil {
		t.Fatal("accepted a Linux native without an ARM64 recipe")
	}
}

func TestLinuxARM64KeepsJavaAPIsForOptionalLibraries(t *testing.T) {
	narrator := Library{Name: "com.mojang:text2speech:1.10.3", Natives: map[string]string{"linux": linuxNative}}
	narrator.Downloads.Artifact = &Artifact{Path: "text2speech.jar"}
	narrator.Downloads.Classifiers = map[string]Artifact{linuxNative: {Path: "narrator-x64.jar"}}
	profiler := Library{Name: "com.mojang:jtracy:1.14.38"}
	manifest := Manifest{Type: "release", Libraries: []Library{
		narrator, profiler,
		{Name: profiler.Name + ":" + linuxNative},
	}}
	target := platform{name: "linux", arch: "aarch64", bits: "64"}
	libraries, replacements, err := manifest.runtimeLibraries("linux", "arm64", target)
	if err != nil || len(replacements) != 0 || len(libraries) != 2 {
		t.Fatalf("got %v, %v, %v", libraries, replacements, err)
	}
	if libraries[0].Downloads.Artifact != narrator.Downloads.Artifact || libraries[0].Natives != nil ||
		libraries[0].Downloads.Classifiers != nil || libraries[1].Name != profiler.Name {
		t.Fatalf("did not preserve the Java APIs: %v", libraries)
	}
}
