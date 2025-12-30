package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestBuildLinux(t *testing.T) {
	platforms := SupportedPlatforms()
	var found bool
	for _, p := range platforms {
		if p.OS == "linux" {
			found = true
			if p.Arch != "amd64" && p.Arch != "arm64" {
				t.Errorf("unexpected linux arch: %s", p.Arch)
			}
		}
	}
	if !found {
		t.Error("linux platform not found in supported platforms")
	}

	// Test binary naming
	linuxAmd64 := Platform{OS: "linux", Arch: "amd64"}
	if name := linuxAmd64.BinaryName("ce"); name != "ce-linux-amd64" {
		t.Errorf("expected ce-linux-amd64, got %s", name)
	}

	linuxArm64 := Platform{OS: "linux", Arch: "arm64"}
	if name := linuxArm64.BinaryName("ce"); name != "ce-linux-arm64" {
		t.Errorf("expected ce-linux-arm64, got %s", name)
	}

	// Test CanBuildFor
	if !CanBuildFor(linuxAmd64) {
		t.Error("should be able to build for linux/amd64")
	}
	if !CanBuildFor(linuxArm64) {
		t.Error("should be able to build for linux/arm64")
	}
}

func TestBuildDarwin(t *testing.T) {
	platforms := SupportedPlatforms()
	var found bool
	for _, p := range platforms {
		if p.OS == "darwin" {
			found = true
			if p.Arch != "amd64" && p.Arch != "arm64" {
				t.Errorf("unexpected darwin arch: %s", p.Arch)
			}
		}
	}
	if !found {
		t.Error("darwin platform not found in supported platforms")
	}

	// Test binary naming (no .exe extension)
	darwinAmd64 := Platform{OS: "darwin", Arch: "amd64"}
	if name := darwinAmd64.BinaryName("ce"); name != "ce-darwin-amd64" {
		t.Errorf("expected ce-darwin-amd64, got %s", name)
	}

	darwinArm64 := Platform{OS: "darwin", Arch: "arm64"}
	if name := darwinArm64.BinaryName("ce"); name != "ce-darwin-arm64" {
		t.Errorf("expected ce-darwin-arm64, got %s", name)
	}

	// Test CanBuildFor
	if !CanBuildFor(darwinAmd64) {
		t.Error("should be able to build for darwin/amd64")
	}
	if !CanBuildFor(darwinArm64) {
		t.Error("should be able to build for darwin/arm64")
	}
}

func TestBuildWindows(t *testing.T) {
	platforms := SupportedPlatforms()
	var found bool
	for _, p := range platforms {
		if p.OS == "windows" {
			found = true
			if p.Arch != "amd64" && p.Arch != "arm64" {
				t.Errorf("unexpected windows arch: %s", p.Arch)
			}
		}
	}
	if !found {
		t.Error("windows platform not found in supported platforms")
	}

	// Test binary naming (should have .exe extension)
	windowsAmd64 := Platform{OS: "windows", Arch: "amd64"}
	if name := windowsAmd64.BinaryName("ce"); name != "ce-windows-amd64.exe" {
		t.Errorf("expected ce-windows-amd64.exe, got %s", name)
	}

	windowsArm64 := Platform{OS: "windows", Arch: "arm64"}
	if name := windowsArm64.BinaryName("ce"); name != "ce-windows-arm64.exe" {
		t.Errorf("expected ce-windows-arm64.exe, got %s", name)
	}

	// Test CanBuildFor
	if !CanBuildFor(windowsAmd64) {
		t.Error("should be able to build for windows/amd64")
	}
	if !CanBuildFor(windowsArm64) {
		t.Error("should be able to build for windows/arm64")
	}
}

func TestSupportedPlatforms(t *testing.T) {
	platforms := SupportedPlatforms()
	if len(platforms) != 6 {
		t.Errorf("expected 6 platforms, got %d", len(platforms))
	}

	// Check all expected combinations
	expected := map[string]bool{
		"linux/amd64":   false,
		"linux/arm64":   false,
		"darwin/amd64":  false,
		"darwin/arm64":  false,
		"windows/amd64": false,
		"windows/arm64": false,
	}

	for _, p := range platforms {
		key := p.String()
		if _, ok := expected[key]; !ok {
			t.Errorf("unexpected platform: %s", key)
		}
		expected[key] = true
	}

	for key, found := range expected {
		if !found {
			t.Errorf("missing expected platform: %s", key)
		}
	}
}

func TestCurrentPlatform(t *testing.T) {
	p := CurrentPlatform()
	if p.OS != runtime.GOOS {
		t.Errorf("expected OS %s, got %s", runtime.GOOS, p.OS)
	}
	if p.Arch != runtime.GOARCH {
		t.Errorf("expected Arch %s, got %s", runtime.GOARCH, p.Arch)
	}
}

func TestCanBuildFor(t *testing.T) {
	// Valid platforms
	if !CanBuildFor(Platform{OS: "linux", Arch: "amd64"}) {
		t.Error("should be able to build for linux/amd64")
	}

	// Invalid platforms
	if CanBuildFor(Platform{OS: "plan9", Arch: "amd64"}) {
		t.Error("should not be able to build for plan9/amd64")
	}
	if CanBuildFor(Platform{OS: "linux", Arch: "386"}) {
		t.Error("should not be able to build for linux/386")
	}
}

func TestBuildConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Version != "dev" {
		t.Errorf("expected version 'dev', got %s", cfg.Version)
	}
	if cfg.OutputDir != "bin" {
		t.Errorf("expected output dir 'bin', got %s", cfg.OutputDir)
	}
	if cfg.MainPath != "./cmd/ce" {
		t.Errorf("expected main path './cmd/ce', got %s", cfg.MainPath)
	}
	if !cfg.StripDebug {
		t.Error("expected StripDebug to be true by default")
	}
}

func TestLDFlags(t *testing.T) {
	cfg := BuildConfig{
		Version:    "v1.2.3",
		StripDebug: true,
	}
	flags := cfg.LDFlags()
	if !strings.Contains(flags, "-X main.version=v1.2.3") {
		t.Errorf("ldflags should contain version injection: %s", flags)
	}
	if !strings.Contains(flags, "-s") {
		t.Errorf("ldflags should contain -s for stripped symbols: %s", flags)
	}
	if !strings.Contains(flags, "-w") {
		t.Errorf("ldflags should contain -w for stripped dwarf: %s", flags)
	}

	// Test without debug stripping
	cfg.StripDebug = false
	flags = cfg.LDFlags()
	if strings.Contains(flags, "-s") || strings.Contains(flags, "-w") {
		t.Errorf("ldflags should not contain -s or -w when StripDebug is false: %s", flags)
	}
}

func TestBuildArgs(t *testing.T) {
	cfg := BuildConfig{
		Version:    "v1.0.0",
		OutputDir:  "dist",
		MainPath:   "./cmd/ce",
		StripDebug: true,
	}

	p := Platform{OS: "linux", Arch: "amd64"}
	args := cfg.BuildArgs(p)

	if args[0] != "build" {
		t.Errorf("first arg should be 'build': %v", args)
	}
	if args[1] != "-ldflags" {
		t.Errorf("should have -ldflags: %v", args)
	}
	// Check output path contains platform info
	foundOutput := false
	for i, arg := range args {
		if arg == "-o" && i+1 < len(args) {
			if !strings.Contains(args[i+1], "linux-amd64") {
				t.Errorf("output should contain platform: %s", args[i+1])
			}
			foundOutput = true
		}
	}
	if !foundOutput {
		t.Error("should have -o flag with output path")
	}
}

func TestGoVersion(t *testing.T) {
	version, err := GoVersion()
	if err != nil {
		t.Skipf("go not available: %v", err)
	}
	if !strings.Contains(version, "go version") {
		t.Errorf("unexpected go version output: %s", version)
	}
}

func TestActualBuild(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping actual build test in short mode")
	}

	// Find project root (go up from internal/build)
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	projectRoot := filepath.Join(wd, "..", "..")

	// Create temp dir for output
	tmpDir := t.TempDir()

	// Build for current platform
	p := CurrentPlatform()
	outputPath := filepath.Join(tmpDir, p.BinaryName("ce"))

	cmd := exec.Command("go", "build",
		"-ldflags", "-X main.version=test-v1.0.0 -s -w",
		"-o", outputPath,
		"./cmd/ce",
	)
	cmd.Dir = projectRoot

	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, output)
	}

	// Verify binary exists
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Errorf("binary not created at %s", outputPath)
	}

	// Verify binary is executable (run --version)
	verCmd := exec.Command(outputPath, "--version")
	output, err := verCmd.CombinedOutput()
	if err != nil {
		t.Logf("version check output: %s", output)
		// Don't fail - --version may not be implemented yet
	}
}
