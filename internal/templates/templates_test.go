package templates

import (
	"strings"
	"testing"
)

func TestTemplatesEmbedded(t *testing.T) {
	// Test that all expected templates are embedded
	files, err := ListAll()
	if err != nil {
		t.Fatalf("ListAll() error = %v", err)
	}

	if len(files) == 0 {
		t.Fatal("No templates embedded")
	}

	// Check for required files
	expectedFiles := []string{
		"CLAUDE.md",
		"hooks/compile-context.sh",
		"hooks/log-event.sh",
		"hooks/memory-manager.sh",
		"hooks/artifact-manager.sh",
		"skills/feature-builder.md",
		"skills/code-reviewer.md",
		"subagents/explorer.json",
		"subagents/implementer.json",
	}

	fileMap := make(map[string]bool)
	for _, f := range files {
		fileMap[f] = true
	}

	for _, expected := range expectedFiles {
		if !fileMap[expected] {
			t.Errorf("Expected file %s not found in embedded templates", expected)
		}
	}

	t.Logf("Found %d embedded files", len(files))
}

func TestTemplateRead(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		contains string
		wantErr  bool
	}{
		{
			name:     "read CLAUDE.md",
			file:     "CLAUDE.md",
			contains: "Context Engineering",
			wantErr:  false,
		},
		{
			name:     "read compile-context.sh",
			file:     "hooks/compile-context.sh",
			contains: "#!/bin/bash",
			wantErr:  false,
		},
		{
			name:     "read feature-builder.md",
			file:     "skills/feature-builder.md",
			contains: "Feature Builder",
			wantErr:  false,
		},
		{
			name:     "read explorer.json",
			file:     "subagents/explorer.json",
			contains: "explorer",
			wantErr:  false,
		},
		{
			name:    "non-existent file",
			file:    "does-not-exist.txt",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := ReadFile(tt.file)
			if (err != nil) != tt.wantErr {
				t.Errorf("ReadFile(%s) error = %v, wantErr %v", tt.file, err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				content := string(data)
				if !strings.Contains(content, tt.contains) {
					t.Errorf("ReadFile(%s) = %q, want to contain %q", tt.file, content, tt.contains)
				}
			}
		})
	}
}

func TestFS(t *testing.T) {
	fsys, err := FS()
	if err != nil {
		t.Fatalf("FS() error = %v", err)
	}
	if fsys == nil {
		t.Fatal("FS() returned nil")
	}
}

func TestListCategory(t *testing.T) {
	tests := []struct {
		name     string
		category string
		minCount int
	}{
		{
			name:     "hooks category",
			category: CategoryHooks,
			minCount: 4,
		},
		{
			name:     "skills category",
			category: CategorySkills,
			minCount: 2,
		},
		{
			name:     "subagents category",
			category: CategorySubagents,
			minCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files, err := ListCategory(tt.category)
			if err != nil {
				t.Errorf("ListCategory(%s) error = %v", tt.category, err)
				return
			}
			if len(files) < tt.minCount {
				t.Errorf("ListCategory(%s) = %d files, want at least %d", tt.category, len(files), tt.minCount)
			}
		})
	}
}

func TestMustReadFile(t *testing.T) {
	// Test that MustReadFile works for existing files
	data := MustReadFile("CLAUDE.md")
	if len(data) == 0 {
		t.Error("MustReadFile(CLAUDE.md) returned empty data")
	}

	// Test that MustReadFile panics for non-existent files
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustReadFile did not panic for non-existent file")
		}
	}()
	MustReadFile("does-not-exist.txt")
}

func TestList(t *testing.T) {
	// Test pattern matching
	files, err := List("*.md")
	if err != nil {
		t.Fatalf("List(*.md) error = %v", err)
	}
	if len(files) < 1 {
		t.Error("List(*.md) should return at least one file")
	}

	// All returned files should end in .md
	for _, f := range files {
		if !strings.HasSuffix(f, ".md") {
			t.Errorf("List(*.md) returned non-.md file: %s", f)
		}
	}
}
