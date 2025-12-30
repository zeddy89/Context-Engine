package runner

import (
	"strings"
	"testing"

	"github.com/zeddy89/context-engine/internal/features"
)

func TestInitPrompt(t *testing.T) {
	pb := NewPromptBuilder("test-project", "/path/to/project", "go")

	prompt := pb.InitPrompt("A CLI tool for managing tasks")

	// Verify project name is included
	if !strings.Contains(prompt, "test-project") {
		t.Error("InitPrompt should contain project name")
	}

	// Verify language is included
	if !strings.Contains(prompt, "go") {
		t.Error("InitPrompt should contain language")
	}

	// Verify description is included
	if !strings.Contains(prompt, "CLI tool for managing tasks") {
		t.Error("InitPrompt should contain description")
	}

	// Verify required files are mentioned
	requiredFiles := []string{"feature_list.json", "app_spec.md", "init.sh"}
	for _, file := range requiredFiles {
		if !strings.Contains(prompt, file) {
			t.Errorf("InitPrompt should mention %s", file)
		}
	}

	// Verify guidelines are included
	if !strings.Contains(prompt, "Feature List Guidelines") {
		t.Error("InitPrompt should contain feature list guidelines")
	}
}

func TestFeaturePrompt(t *testing.T) {
	pb := NewPromptBuilder("test-project", "/path/to/project", "go")

	feature := &features.Feature{
		ID:           "F001",
		Name:         "Basic CLI",
		Description:  "Create a basic CLI framework",
		Category:     "core",
		Complexity:   features.ComplexityLow,
		Dependencies: []string{},
		Tests:        []string{"TestCLIRuns", "TestHelpFlag"},
	}

	prompt := pb.FeaturePrompt(feature)

	// Verify feature ID is included
	if !strings.Contains(prompt, "F001") {
		t.Error("FeaturePrompt should contain feature ID")
	}

	// Verify feature name is included
	if !strings.Contains(prompt, "Basic CLI") {
		t.Error("FeaturePrompt should contain feature name")
	}

	// Verify description is included
	if !strings.Contains(prompt, "basic CLI framework") {
		t.Error("FeaturePrompt should contain description")
	}

	// Verify complexity is included
	if !strings.Contains(prompt, "low") {
		t.Error("FeaturePrompt should contain complexity level")
	}

	// Verify tests are included
	if !strings.Contains(prompt, "TestCLIRuns") {
		t.Error("FeaturePrompt should list required tests")
	}
	if !strings.Contains(prompt, "TestHelpFlag") {
		t.Error("FeaturePrompt should list all required tests")
	}

	// Verify completion checklist is included
	if !strings.Contains(prompt, "Completion Checklist") {
		t.Error("FeaturePrompt should contain completion checklist")
	}
}

func TestFeaturePromptWithDependencies(t *testing.T) {
	pb := NewPromptBuilder("test-project", "/path/to/project", "go")

	feature := &features.Feature{
		ID:           "F005",
		Name:         "User Auth",
		Description:  "Implement user authentication",
		Category:     "auth",
		Complexity:   features.ComplexityMedium,
		Dependencies: []string{"F001", "F002", "F003"},
		Tests:        []string{"TestLogin", "TestLogout"},
	}

	prompt := pb.FeaturePrompt(feature)

	// Verify dependencies section is included
	if !strings.Contains(prompt, "Dependencies") {
		t.Error("FeaturePrompt should contain dependencies section when feature has dependencies")
	}

	// Verify all dependencies are listed
	for _, dep := range feature.Dependencies {
		if !strings.Contains(prompt, dep) {
			t.Errorf("FeaturePrompt should list dependency %s", dep)
		}
	}
}

func TestHighComplexityPrompt(t *testing.T) {
	pb := NewPromptBuilder("test-project", "/path/to/project", "go")

	feature := &features.Feature{
		ID:           "F019",
		Name:         "Autonomous Loop",
		Description:  "Run autonomous loop for feature implementation with orchestration",
		Category:     "runner",
		Complexity:   features.ComplexityHigh,
		Dependencies: []string{"F001", "F002", "F003", "F004", "F005"},
		Tests:        []string{"TestLoopRuns", "TestLoopStops", "TestLoopRecovery"},
	}

	prompt := pb.FeaturePrompt(feature)

	// Verify high complexity is indicated
	if !strings.Contains(prompt, "high") {
		t.Error("HighComplexityPrompt should indicate high complexity")
	}

	// Verify high complexity instructions are included
	if !strings.Contains(prompt, "High Complexity") {
		t.Error("HighComplexityPrompt should contain high complexity guidelines")
	}

	// Verify subagent instructions are included
	if !strings.Contains(prompt, "Subagent Strategy") {
		t.Error("HighComplexityPrompt should contain subagent strategy")
	}

	// Verify specific subagent mentions
	subagents := []string{"@explorer", "@code-reviewer", "@test-runner"}
	for _, sa := range subagents {
		if !strings.Contains(prompt, sa) {
			t.Errorf("HighComplexityPrompt should mention subagent %s", sa)
		}
	}

	// Verify risk mitigation is included
	if !strings.Contains(prompt, "Risk Mitigation") {
		t.Error("HighComplexityPrompt should contain risk mitigation section")
	}

	// Verify incremental approach is suggested
	if !strings.Contains(prompt, "Incremental") {
		t.Error("HighComplexityPrompt should suggest incremental implementation")
	}
}

func TestMediumComplexityPrompt(t *testing.T) {
	pb := NewPromptBuilder("test-project", "/path/to/project", "go")

	feature := &features.Feature{
		ID:          "F010",
		Name:        "Config Parser",
		Description: "Parse and validate configuration files",
		Category:    "config",
		Complexity:  features.ComplexityMedium,
		Tests:       []string{"TestParse", "TestValidate"},
	}

	prompt := pb.FeaturePrompt(feature)

	// Verify medium complexity instructions are included
	if !strings.Contains(prompt, "Medium Complexity") {
		t.Error("MediumComplexityPrompt should contain medium complexity guidelines")
	}

	// Verify planning step is included
	if !strings.Contains(prompt, "Plan") {
		t.Error("MediumComplexityPrompt should suggest planning")
	}

	// Verify explorer subagent is mentioned
	if !strings.Contains(prompt, "explorer") {
		t.Error("MediumComplexityPrompt should mention explorer subagent")
	}
}

func TestLowComplexityPrompt(t *testing.T) {
	pb := NewPromptBuilder("test-project", "/path/to/project", "go")

	feature := &features.Feature{
		ID:          "F001",
		Name:        "Version Flag",
		Description: "Add --version flag to CLI",
		Category:    "cli",
		Complexity:  features.ComplexityLow,
		Tests:       []string{"TestVersionFlag"},
	}

	prompt := pb.FeaturePrompt(feature)

	// Verify low complexity instructions are included
	if !strings.Contains(prompt, "Low Complexity") {
		t.Error("LowComplexityPrompt should contain low complexity guidelines")
	}

	// Verify straightforward approach is suggested
	if !strings.Contains(prompt, "straightforward") {
		t.Error("LowComplexityPrompt should indicate straightforward implementation")
	}

	// Verify no over-engineering is mentioned
	if !strings.Contains(prompt, "over-engineering") {
		t.Error("LowComplexityPrompt should warn against over-engineering")
	}
}

func TestPromptTemplate(t *testing.T) {
	tmpl, err := NewPromptTemplate("test", "Hello {{.ProjectName}}!")
	if err != nil {
		t.Fatalf("Failed to create template: %v", err)
	}

	result, err := tmpl.Render(PromptData{ProjectName: "MyProject"})
	if err != nil {
		t.Fatalf("Failed to render template: %v", err)
	}

	expected := "Hello MyProject!"
	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}
}

func TestPromptTemplateWithFeature(t *testing.T) {
	tmpl, err := NewPromptTemplate("feature", DefaultFeatureTemplate)
	if err != nil {
		t.Fatalf("Failed to create template: %v", err)
	}

	feature := &features.Feature{
		ID:           "F001",
		Name:         "Test Feature",
		Description:  "A test feature",
		Category:     "test",
		Complexity:   features.ComplexityLow,
		Dependencies: []string{"F000"},
		Tests:        []string{"TestSomething"},
	}

	pb := NewPromptBuilder("test-project", "/path", "go")
	data := BuildFeaturePromptData(pb, feature)

	result, err := tmpl.Render(data)
	if err != nil {
		t.Fatalf("Failed to render template: %v", err)
	}

	// Verify basic content
	if !strings.Contains(result, "F001") {
		t.Error("Template should render feature ID")
	}
	if !strings.Contains(result, "Test Feature") {
		t.Error("Template should render feature name")
	}
	if !strings.Contains(result, "F000") {
		t.Error("Template should render dependencies")
	}
	if !strings.Contains(result, "TestSomething") {
		t.Error("Template should render tests")
	}
}

func TestBuildFeaturePromptData(t *testing.T) {
	pb := NewPromptBuilder("my-project", "/home/user/project", "python")

	feature := &features.Feature{
		ID:           "F005",
		Name:         "Data Parser",
		Description:  "Parse data files with validation",
		Category:     "data",
		Complexity:   features.ComplexityMedium,
		Dependencies: []string{"F001", "F002"},
		Tests:        []string{"TestParse", "TestValidate"},
	}

	data := BuildFeaturePromptData(pb, feature)

	if data.ProjectName != "my-project" {
		t.Errorf("Expected ProjectName 'my-project', got %q", data.ProjectName)
	}
	if data.ProjectPath != "/home/user/project" {
		t.Errorf("Expected ProjectPath '/home/user/project', got %q", data.ProjectPath)
	}
	if data.Language != "python" {
		t.Errorf("Expected Language 'python', got %q", data.Language)
	}
	if data.Feature != feature {
		t.Error("Expected Feature to be the same pointer")
	}
	if data.Complexity != features.ComplexityMedium {
		t.Errorf("Expected Complexity 'medium', got %q", data.Complexity)
	}
	if len(data.Dependencies) != 2 {
		t.Errorf("Expected 2 dependencies, got %d", len(data.Dependencies))
	}
	if len(data.Tests) != 2 {
		t.Errorf("Expected 2 tests, got %d", len(data.Tests))
	}
}

func TestNewPromptBuilder(t *testing.T) {
	pb := NewPromptBuilder("my-app", "/path/to/app", "rust")

	if pb.ProjectName != "my-app" {
		t.Errorf("Expected ProjectName 'my-app', got %q", pb.ProjectName)
	}
	if pb.ProjectPath != "/path/to/app" {
		t.Errorf("Expected ProjectPath '/path/to/app', got %q", pb.ProjectPath)
	}
	if pb.Language != "rust" {
		t.Errorf("Expected Language 'rust', got %q", pb.Language)
	}
}

func TestInvalidTemplate(t *testing.T) {
	_, err := NewPromptTemplate("invalid", "{{.Invalid")
	if err == nil {
		t.Error("Expected error for invalid template syntax")
	}
}

func TestFeaturePromptWithNoTests(t *testing.T) {
	pb := NewPromptBuilder("test-project", "/path", "go")

	feature := &features.Feature{
		ID:          "F001",
		Name:        "Simple Feature",
		Description: "A simple feature without tests",
		Category:    "core",
		Complexity:  features.ComplexityLow,
		Tests:       []string{},
	}

	prompt := pb.FeaturePrompt(feature)

	// Should not have a tests section when there are no tests
	// But should still have the completion checklist
	if !strings.Contains(prompt, "Completion Checklist") {
		t.Error("FeaturePrompt should always have completion checklist")
	}
}

func TestFeaturePromptWithNoDependencies(t *testing.T) {
	pb := NewPromptBuilder("test-project", "/path", "go")

	feature := &features.Feature{
		ID:           "F001",
		Name:         "First Feature",
		Description:  "The first feature with no dependencies",
		Category:     "core",
		Complexity:   features.ComplexityLow,
		Dependencies: []string{},
		Tests:        []string{"TestFirst"},
	}

	prompt := pb.FeaturePrompt(feature)

	// The prompt structure should still be valid
	if !strings.Contains(prompt, "F001") {
		t.Error("FeaturePrompt should contain feature ID")
	}
	if !strings.Contains(prompt, "TestFirst") {
		t.Error("FeaturePrompt should contain test names")
	}
}
