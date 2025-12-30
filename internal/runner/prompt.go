// Package runner provides session execution and prompt building for Claude Code.
package runner

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"

	"github.com/zeddy89/context-engine/internal/features"
)

// PromptBuilder builds prompts for Claude Code sessions.
type PromptBuilder struct {
	// ProjectName is the name of the project being built.
	ProjectName string

	// ProjectPath is the path to the project directory.
	ProjectPath string

	// Language is the programming language of the project.
	Language string
}

// NewPromptBuilder creates a new PromptBuilder with the given configuration.
func NewPromptBuilder(projectName, projectPath, language string) *PromptBuilder {
	return &PromptBuilder{
		ProjectName: projectName,
		ProjectPath: projectPath,
		Language:    language,
	}
}

// InitPrompt builds a prompt for the initialization session.
// This session creates feature_list.json, app_spec.md, and init.sh.
func (pb *PromptBuilder) InitPrompt(description string) string {
	var sb strings.Builder

	sb.WriteString("# Project Initialization Session\n\n")
	sb.WriteString(fmt.Sprintf("You are initializing a new project: **%s**\n\n", pb.ProjectName))
	sb.WriteString(fmt.Sprintf("**Language/Stack**: %s\n", pb.Language))
	sb.WriteString(fmt.Sprintf("**Description**: %s\n\n", description))

	sb.WriteString("## Your Tasks\n\n")
	sb.WriteString("1. Create `feature_list.json` with a comprehensive list of features needed to build this project\n")
	sb.WriteString("2. Create `specs/app_spec.md` with detailed technical specifications\n")
	sb.WriteString("3. Create `init.sh` with project initialization commands (dependencies, structure, etc.)\n\n")

	sb.WriteString("## Feature List Guidelines\n\n")
	sb.WriteString("- Each feature should be atomic and independently testable\n")
	sb.WriteString("- Include appropriate complexity levels: low, medium, high\n")
	sb.WriteString("- Define clear dependencies between features\n")
	sb.WriteString("- Include test names for each feature\n")
	sb.WriteString("- Order features by implementation priority\n\n")

	sb.WriteString("## Output Requirements\n\n")
	sb.WriteString("- All files should be well-structured and follow best practices\n")
	sb.WriteString("- The feature list should enable autonomous implementation\n")
	sb.WriteString("- The init.sh should be executable and idempotent\n")

	return sb.String()
}

// FeaturePrompt builds a prompt for implementing a specific feature.
func (pb *PromptBuilder) FeaturePrompt(f *features.Feature) string {
	complexity := features.DetectComplexity(f)

	var sb strings.Builder

	// Header with session info
	sb.WriteString(fmt.Sprintf("# Session: Implement Feature %s\n\n", f.ID))
	sb.WriteString(fmt.Sprintf("**Feature**: %s\n", f.Name))
	sb.WriteString(fmt.Sprintf("**Complexity**: %s\n", complexity))
	sb.WriteString(fmt.Sprintf("**Category**: %s\n\n", f.Category))

	// Feature description
	sb.WriteString("## Description\n\n")
	sb.WriteString(f.Description)
	sb.WriteString("\n\n")

	// Dependencies
	if len(f.Dependencies) > 0 {
		sb.WriteString("## Dependencies\n\n")
		sb.WriteString("The following features are already implemented:\n")
		for _, dep := range f.Dependencies {
			sb.WriteString(fmt.Sprintf("- %s\n", dep))
		}
		sb.WriteString("\n")
	}

	// Required tests
	if len(f.Tests) > 0 {
		sb.WriteString("## Required Tests\n\n")
		sb.WriteString("You must implement and pass these tests:\n")
		for _, test := range f.Tests {
			sb.WriteString(fmt.Sprintf("- `%s`\n", test))
		}
		sb.WriteString("\n")
	}

	// Add complexity-appropriate instructions
	sb.WriteString(pb.complexityInstructions(complexity))

	// Standard completion requirements
	sb.WriteString("## Completion Checklist\n\n")
	sb.WriteString("- [ ] Implementation complete\n")
	sb.WriteString("- [ ] All tests passing\n")
	sb.WriteString("- [ ] No regressions in existing tests\n")
	sb.WriteString("- [ ] Code follows project conventions\n")

	return sb.String()
}

// complexityInstructions returns instructions based on complexity level.
func (pb *PromptBuilder) complexityInstructions(complexity features.Complexity) string {
	switch complexity {
	case features.ComplexityLow:
		return pb.lowComplexityInstructions()
	case features.ComplexityMedium:
		return pb.mediumComplexityInstructions()
	case features.ComplexityHigh:
		return pb.highComplexityInstructions()
	default:
		return pb.mediumComplexityInstructions()
	}
}

// lowComplexityInstructions returns instructions for low complexity features.
func (pb *PromptBuilder) lowComplexityInstructions() string {
	return `## Implementation Guidelines (Low Complexity)

This is a straightforward feature. Focus on:
- Direct implementation without over-engineering
- Simple, readable code
- Basic test coverage

**Approach**: Implement directly without extensive planning.

`
}

// mediumComplexityInstructions returns instructions for medium complexity features.
func (pb *PromptBuilder) mediumComplexityInstructions() string {
	return `## Implementation Guidelines (Medium Complexity)

This feature requires careful implementation. Follow these steps:

1. **Explore**: Understand the existing codebase patterns
2. **Plan**: Outline your implementation approach
3. **Implement**: Write clean, well-structured code
4. **Test**: Ensure comprehensive test coverage
5. **Verify**: Run the full test suite

**Subagent Usage**: Use the explorer subagent to understand codebase structure before implementing.

`
}

// highComplexityInstructions returns instructions for high complexity features.
func (pb *PromptBuilder) highComplexityInstructions() string {
	return `## Implementation Guidelines (High Complexity)

This is a complex feature requiring careful orchestration. Follow these steps:

1. **Deep Exploration**: Thoroughly understand all related code
2. **Architecture Planning**: Design the solution before coding
3. **Incremental Implementation**: Build in small, testable increments
4. **Continuous Testing**: Test after each increment
5. **Code Review**: Review your own code for issues
6. **Integration Testing**: Verify all components work together

**Subagent Strategy**:
- Use @explorer to understand the codebase architecture
- Use @code-reviewer to review your implementation
- Use @test-runner to verify all tests pass

**Risk Mitigation**:
- Commit after each successful increment
- If stuck for more than 15 minutes, reassess approach
- Document any architectural decisions

`
}

// PromptTemplate represents a reusable prompt template.
type PromptTemplate struct {
	Name     string
	Template *template.Template
}

// PromptData contains data for rendering prompt templates.
type PromptData struct {
	ProjectName  string
	ProjectPath  string
	Language     string
	Feature      *features.Feature
	Complexity   features.Complexity
	Dependencies []string
	Tests        []string
	Description  string
}

// NewPromptTemplate creates a new prompt template from a string.
func NewPromptTemplate(name, tmpl string) (*PromptTemplate, error) {
	t, err := template.New(name).Parse(tmpl)
	if err != nil {
		return nil, fmt.Errorf("parsing template %s: %w", name, err)
	}
	return &PromptTemplate{
		Name:     name,
		Template: t,
	}, nil
}

// Render renders the template with the given data.
func (pt *PromptTemplate) Render(data PromptData) (string, error) {
	var buf bytes.Buffer
	if err := pt.Template.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("executing template %s: %w", pt.Name, err)
	}
	return buf.String(), nil
}

// BuildFeaturePromptData creates PromptData from a feature.
func BuildFeaturePromptData(pb *PromptBuilder, f *features.Feature) PromptData {
	return PromptData{
		ProjectName:  pb.ProjectName,
		ProjectPath:  pb.ProjectPath,
		Language:     pb.Language,
		Feature:      f,
		Complexity:   features.DetectComplexity(f),
		Dependencies: f.Dependencies,
		Tests:        f.Tests,
		Description:  f.Description,
	}
}

// DefaultFeatureTemplate is the default template for feature prompts.
const DefaultFeatureTemplate = `# Session: Implement Feature {{.Feature.ID}}

**Feature**: {{.Feature.Name}}
**Complexity**: {{.Complexity}}
**Category**: {{.Feature.Category}}

## Description

{{.Description}}

{{if .Dependencies}}
## Dependencies

The following features are already implemented:
{{range .Dependencies}}- {{.}}
{{end}}
{{end}}

{{if .Tests}}
## Required Tests

You must implement and pass these tests:
{{range .Tests}}- ` + "`{{.}}`" + `
{{end}}
{{end}}

## Completion Checklist

- [ ] Implementation complete
- [ ] All tests passing
- [ ] No regressions in existing tests
- [ ] Code follows project conventions
`
