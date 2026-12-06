package launcher

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// InstallLibraries returns the host's library candidates for this manifest.
// The launcher applies the same native recipes when it constructs a classpath.
func (m Manifest) InstallLibraries() ([]Library, error) {
	libraries, _, err := m.runtimeLibraries(runtime.GOOS, runtime.GOARCH, host(hostJava()))
	if err == nil && runtime.GOOS == "darwin" && runtime.GOARCH == "arm64" {
		// Make both Java architectures available to the same installation.
		intel, _, err := m.macOSLibraries("amd64")
		return append(libraries, intel...), err
	}
	return libraries, err
}

func (m Manifest) runtimeLibraries(goos, arch string, target platform) (libraries, replacements []Library, err error) {
	if goos == "darwin" {
		return m.macOSLibraries(arch)
	}
	if arch != "arm64" || m.Type != "release" {
		return m.Libraries, nil, nil
	}
	switch goos {
	case "linux":
		recipes, err := loadLinuxARM64Recipes()
		if err != nil {
			return nil, nil, fmt.Errorf("read built-in Linux ARM64 library recipes: %w", err)
		}
		return recipes.apply(m.Libraries, target)
	case "windows":
		if m.windowsARM64CommunityRecipe() {
			return m.windowsARM64Libraries()
		}
	}
	return m.Libraries, nil, nil
}

type Library struct {
	Name      string `json:"name"`
	URL       string `json:"url,omitempty"`
	Rules     []rule `json:"rules,omitempty"`
	Downloads struct {
		Artifact    *Artifact           `json:"artifact,omitempty"`
		Classifiers map[string]Artifact `json:"classifiers,omitempty"`
	} `json:"downloads"`
	Natives map[string]string `json:"natives,omitempty"`
	Extract struct {
		Exclude []string `json:"exclude,omitempty"`
	} `json:"extract"`
}

func (l Library) HasMainArtifact() bool {
	return l.Downloads.Artifact != nil || len(l.Natives) == 0 || l.Downloads.Classifiers == nil
}

type nativeArchive struct {
	Path    string
	Exclude []string
}

func (p *Plan) libraries(root *os.Root, libraries []Library, platform platform, client string) (string, error) {
	var paths []string
	seen := make(map[string]bool)
	type selection struct {
		name         string
		main, native bool
	}
	selected := make(map[string]selection)
	for _, lib := range libraries {
		ok, err := allowed(lib.Rules, platform)
		if err != nil {
			return "", fmt.Errorf("library %s: %w", lib.Name, err)
		}
		key := libraryKey(lib.Name)
		pick := selected[key]
		if !ok || pick.name != "" && pick.name != lib.Name {
			continue
		}
		pick.name = lib.Name
		// Earlier LWJGL manifests list the Java JAR and native archive in
		// separate records with identical coordinates.
		if !pick.main && lib.HasMainArtifact() {
			entry := Artifact{}
			if lib.Downloads.Artifact != nil {
				entry = *lib.Downloads.Artifact
			}
			relative, err := p.libraryPath(root, lib.Name, "", entry)
			if err != nil {
				return "", err
			}
			if !seen[relative] {
				paths = append(paths, filepath.Join(p.workspace.root, relative))
				seen[relative] = true
			}
			pick.main = true
		}
		if native := lib.Natives[platform.name]; native != "" && !pick.native {
			native = strings.ReplaceAll(native, "${arch}", platform.bits)
			entry := lib.Downloads.Classifiers[native]
			relative, err := p.libraryPath(root, lib.Name, native, entry)
			if err != nil {
				return "", err
			}
			p.natives = append(p.natives, nativeArchive{Path: relative, Exclude: lib.Extract.Exclude})
			pick.native = true
		}
		selected[key] = pick
	}
	paths = append(paths, filepath.Join(p.workspace.root, client))
	return strings.Join(paths, string(os.PathListSeparator)), nil
}

func (p *Plan) libraryPath(root *os.Root, name, classifier string, entry Artifact) (string, error) {
	relative, err := LibraryPath(name, classifier, entry)
	if err != nil {
		return "", err
	}
	return relative, p.needFile(root, relative)
}

func LibraryPath(name, classifier string, entry Artifact) (string, error) {
	relative := entry.Path
	if relative == "" {
		var err error
		relative, err = MavenPath(name, classifier)
		if err != nil {
			return "", err
		}
	}
	if !fs.ValidPath(relative) || relative == "." || strings.ContainsAny(relative, "\\:") {
		return "", fmt.Errorf("invalid path %q for library %s", relative, name)
	}
	return filepath.Join("libraries", filepath.FromSlash(relative)), nil
}

func libraryKey(name string) string {
	coordinates, extension, _ := strings.Cut(name, "@")
	parts := strings.Split(coordinates, ":")
	if len(parts) < 3 {
		return name
	}
	if extension == "" {
		extension = "jar"
	}
	return strings.Join(append(parts[:2:2], parts[3:]...), ":") + "@" + extension
}

func MavenPath(name, classifier string) (string, error) {
	coordinates, extension, _ := strings.Cut(name, "@")
	if extension == "" {
		extension = "jar"
	}
	parts := strings.Split(coordinates, ":")
	if len(parts) < 3 || len(parts) > 4 {
		return "", fmt.Errorf("invalid library coordinates %q", name)
	}
	if len(parts) == 4 && classifier == "" {
		classifier = parts[3]
	}
	for _, part := range append(append([]string{}, parts...), extension) {
		if !mavenPart.MatchString(part) || part == "." || part == ".." {
			return "", fmt.Errorf("invalid library coordinates %q", name)
		}
	}
	group := strings.Split(parts[0], ".")
	for _, part := range group {
		if part == "" {
			return "", fmt.Errorf("invalid library coordinates %q", name)
		}
	}
	filename := parts[1] + "-" + parts[2]
	if classifier != "" {
		if !mavenPart.MatchString(classifier) {
			return "", fmt.Errorf("invalid library classifier %q", classifier)
		}
		filename += "-" + classifier
	}
	return path.Join(strings.Join(group, "/"), parts[1], parts[2], filename+"."+extension), nil
}

var mavenPart = regexp.MustCompile(`^[A-Za-z0-9_.+-]+$`)

// InstallArtifacts prepares the host's candidates, including libraries with
// JVM-specific architecture or OS-version rules that launch evaluates later.
func (l Library) InstallArtifacts(defaultRepository string) ([]Artifact, error) {
	current := runtime.GOOS
	if current == "darwin" {
		current = "osx"
	}
	if len(l.Rules) > 0 {
		match := false
		for _, rule := range l.Rules {
			if rule.Action == "allow" && (rule.OS.Name == "" || rule.OS.Name == current) && featuresMatch(rule.Features) {
				match = true
			}
		}
		if !match {
			return nil, nil
		}
	}
	var files []Artifact
	add := func(classifier string, file Artifact) error {
		local, err := LibraryPath(l.Name, classifier, file)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel("libraries", local)
		if err != nil {
			return err
		}
		if file.URL == "" {
			repo := l.URL
			if repo == "" {
				repo = defaultRepository
			}
			if repo != "" {
				file.URL = strings.TrimRight(repo, "/") + "/" + filepath.ToSlash(rel)
			}
		}
		file.Path = local
		files = append(files, file)
		return nil
	}
	if l.HasMainArtifact() {
		file := Artifact{}
		if l.Downloads.Artifact != nil {
			file = *l.Downloads.Artifact
		}
		if err := add("", file); err != nil {
			return nil, err
		}
	}
	if native := l.Natives[current]; native != "" {
		bits := "64"
		if runtime.GOARCH == "386" || runtime.GOARCH == "arm" {
			bits = "32"
		}
		native = strings.ReplaceAll(native, "${arch}", bits)
		if err := add(native, l.Downloads.Classifiers[native]); err != nil {
			return nil, err
		}
	}
	return files, nil
}
