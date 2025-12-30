// Package build provides cross-platform build utilities and configuration.
package build

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// Platform represents a target platform for cross-compilation.
type Platform struct {
	OS   string
	Arch string
}

// String returns the platform as "OS/Arch" format.
func (p Platform) String() string {
	return fmt.Sprintf("%s/%s", p.OS, p.Arch)
}

// BinaryName returns the appropriate binary name for this platform.
func (p Platform) BinaryName(base string) string {
	if p.OS == "windows" {
		return base + "-" + p.OS + "-" + p.Arch + ".exe"
	}
	return base + "-" + p.OS + "-" + p.Arch
}

// SupportedPlatforms returns all supported build targets.
func SupportedPlatforms() []Platform {
	return []Platform{
		{OS: "linux", Arch: "amd64"},
		{OS: "linux", Arch: "arm64"},
		{OS: "darwin", Arch: "amd64"},
		{OS: "darwin", Arch: "arm64"},
		{OS: "windows", Arch: "amd64"},
		{OS: "windows", Arch: "arm64"},
	}
}

// CurrentPlatform returns the current runtime platform.
func CurrentPlatform() Platform {
	return Platform{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
	}
}

// CanBuildFor checks if Go can cross-compile for the given platform.
func CanBuildFor(p Platform) bool {
	for _, supported := range SupportedPlatforms() {
		if supported.OS == p.OS && supported.Arch == p.Arch {
			return true
		}
	}
	return false
}

// BuildConfig holds configuration for building the binary.
type BuildConfig struct {
	Version    string
	OutputDir  string
	MainPath   string
	StripDebug bool
}

// DefaultConfig returns a default build configuration.
func DefaultConfig() BuildConfig {
	return BuildConfig{
		Version:    "dev",
		OutputDir:  "bin",
		MainPath:   "./cmd/ce",
		StripDebug: true,
	}
}

// LDFlags returns the ldflags string for version injection.
func (c BuildConfig) LDFlags() string {
	flags := []string{
		fmt.Sprintf("-X main.version=%s", c.Version),
	}
	if c.StripDebug {
		flags = append(flags, "-s", "-w")
	}
	return strings.Join(flags, " ")
}

// BuildArgs returns the go build arguments for a platform.
func (c BuildConfig) BuildArgs(p Platform) []string {
	outputPath := fmt.Sprintf("%s/%s", c.OutputDir, p.BinaryName("ce"))
	return []string{
		"build",
		"-ldflags", c.LDFlags(),
		"-o", outputPath,
		c.MainPath,
	}
}

// GoVersion returns the current Go version.
func GoVersion() (string, error) {
	cmd := exec.Command("go", "version")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get go version: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}
