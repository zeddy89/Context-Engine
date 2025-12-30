// Package templates provides embedded template files for project scaffolding.
// Uses go:embed to bundle CLAUDE.md, hook scripts, subagent definitions,
// and skill templates into the binary.
package templates

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
)

//go:embed files/*
var embedded embed.FS

// FS returns the embedded filesystem rooted at "files".
func FS() (fs.FS, error) {
	return fs.Sub(embedded, "files")
}

// ReadFile reads a file from the embedded templates.
// The path should be relative to the files directory (e.g., "CLAUDE.md" or "hooks/compile-context.sh").
func ReadFile(name string) ([]byte, error) {
	return embedded.ReadFile(path.Join("files", name))
}

// List returns all files in the embedded templates matching the given pattern.
// Pattern uses filepath.Match syntax.
func List(pattern string) ([]string, error) {
	fsys, err := FS()
	if err != nil {
		return nil, err
	}

	var matches []string
	err = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		matched, err := path.Match(pattern, p)
		if err != nil {
			return err
		}
		if matched {
			matches = append(matches, p)
		}
		// Also check if the pattern matches the base name
		if !matched {
			matched, _ = path.Match(pattern, path.Base(p))
			if matched {
				matches = append(matches, p)
			}
		}
		return nil
	})
	return matches, err
}

// ListAll returns all embedded files.
func ListAll() ([]string, error) {
	fsys, err := FS()
	if err != nil {
		return nil, err
	}

	var files []string
	err = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, p)
		}
		return nil
	})
	return files, err
}

// MustReadFile reads a file and panics if it doesn't exist.
// Use this only for files that are guaranteed to exist in the embedded FS.
func MustReadFile(name string) []byte {
	data, err := ReadFile(name)
	if err != nil {
		panic(fmt.Sprintf("templates: required file missing: %s: %v", name, err))
	}
	return data
}

// Categories of templates.
const (
	CategoryHooks         = "hooks"
	CategorySkills        = "skills"
	CategorySubagents     = "subagents"
	CategoryClaudeCommands = "claude-commands"
	CategoryClaudeSkills   = "claude-skills"
)

// ListCategory returns all files in a given category (subdirectory).
func ListCategory(category string) ([]string, error) {
	fsys, err := FS()
	if err != nil {
		return nil, err
	}

	var files []string
	categoryPath := category
	err = fs.WalkDir(fsys, categoryPath, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			// Category doesn't exist
			if p == categoryPath {
				return nil
			}
			return err
		}
		if !d.IsDir() {
			files = append(files, p)
		}
		return nil
	})
	return files, err
}
