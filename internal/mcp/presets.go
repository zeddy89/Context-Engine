// Package mcp provides MCP (Model Context Protocol) server management.
package mcp

// ServerConfig defines the configuration for a single MCP server.
type ServerConfig struct {
	// Name is the server identifier used with `claude mcp add`.
	Name string
	// Command is the command to run the server (e.g., "npx", "uvx").
	Command string
	// Args are the arguments to pass to the command.
	Args []string
	// Description provides a brief explanation of what this server does.
	Description string
}

// Preset defines a collection of MCP servers for a specific use case.
type Preset struct {
	// Name is the preset identifier.
	Name string
	// Description explains what this preset is for.
	Description string
	// Servers is the list of MCP servers included in this preset.
	Servers []ServerConfig
}

// presets contains all available MCP presets.
var presets = map[string]Preset{
	"web": {
		Name:        "web",
		Description: "Web development (browser automation, HTTP fetching)",
		Servers: []ServerConfig{
			{
				Name:        "puppeteer",
				Command:     "npx",
				Args:        []string{"-y", "@anthropic/mcp-server-puppeteer"},
				Description: "Browser automation for web testing",
			},
			{
				Name:        "fetch",
				Command:     "uvx",
				Args:        []string{"mcp-server-fetch"},
				Description: "HTTP fetching and web scraping",
			},
		},
	},
	"fullstack": {
		Name:        "fullstack",
		Description: "Full-stack development (browser, database, HTTP)",
		Servers: []ServerConfig{
			{
				Name:        "puppeteer",
				Command:     "npx",
				Args:        []string{"-y", "@anthropic/mcp-server-puppeteer"},
				Description: "Browser automation for web testing",
			},
			{
				Name:        "postgres",
				Command:     "npx",
				Args:        []string{"-y", "@anthropic/mcp-server-postgres"},
				Description: "PostgreSQL database integration",
			},
			{
				Name:        "fetch",
				Command:     "uvx",
				Args:        []string{"mcp-server-fetch"},
				Description: "HTTP fetching and web scraping",
			},
		},
	},
	"data": {
		Name:        "fullstack",
		Description: "Data science (data analysis, jupyter notebooks)",
		Servers: []ServerConfig{
			{
				Name:        "filesystem",
				Command:     "npx",
				Args:        []string{"-y", "@anthropic/mcp-server-filesystem", "."},
				Description: "File system access for data files",
			},
			{
				Name:        "fetch",
				Command:     "uvx",
				Args:        []string{"mcp-server-fetch"},
				Description: "HTTP fetching for data retrieval",
			},
		},
	},
	"devops": {
		Name:        "devops",
		Description: "DevOps (Kubernetes, Docker, cloud operations)",
		Servers: []ServerConfig{
			{
				Name:        "kubernetes",
				Command:     "npx",
				Args:        []string{"-y", "mcp-server-kubernetes"},
				Description: "Kubernetes cluster management",
			},
			{
				Name:        "fetch",
				Command:     "uvx",
				Args:        []string{"mcp-server-fetch"},
				Description: "HTTP fetching for API interactions",
			},
		},
	},
	"rust": {
		Name:        "rust",
		Description: "Rust development (cargo, documentation)",
		Servers: []ServerConfig{
			{
				Name:        "filesystem",
				Command:     "npx",
				Args:        []string{"-y", "@anthropic/mcp-server-filesystem", "."},
				Description: "File system access for Rust projects",
			},
			{
				Name:        "fetch",
				Command:     "uvx",
				Args:        []string{"mcp-server-fetch"},
				Description: "HTTP fetching for crates.io and docs.rs",
			},
		},
	},
	"python": {
		Name:        "python",
		Description: "Python development (PyPI, pytest)",
		Servers: []ServerConfig{
			{
				Name:        "filesystem",
				Command:     "npx",
				Args:        []string{"-y", "@anthropic/mcp-server-filesystem", "."},
				Description: "File system access for Python projects",
			},
			{
				Name:        "fetch",
				Command:     "uvx",
				Args:        []string{"mcp-server-fetch"},
				Description: "HTTP fetching for PyPI and documentation",
			},
		},
	},
	"node": {
		Name:        "node",
		Description: "Node.js development (npm, node)",
		Servers: []ServerConfig{
			{
				Name:        "filesystem",
				Command:     "npx",
				Args:        []string{"-y", "@anthropic/mcp-server-filesystem", "."},
				Description: "File system access for Node.js projects",
			},
			{
				Name:        "fetch",
				Command:     "uvx",
				Args:        []string{"mcp-server-fetch"},
				Description: "HTTP fetching for npm and documentation",
			},
		},
	},
	"docs": {
		Name:        "docs",
		Description: "Documentation (context lookup, web fetching)",
		Servers: []ServerConfig{
			{
				Name:        "context7",
				Command:     "npx",
				Args:        []string{"-y", "@upstash/context7-mcp"},
				Description: "Context7 for up-to-date documentation",
			},
			{
				Name:        "fetch",
				Command:     "uvx",
				Args:        []string{"mcp-server-fetch"},
				Description: "HTTP fetching for online documentation",
			},
		},
	},
}

// GetPreset returns the preset configuration for the given name.
// Returns nil if the preset does not exist.
func GetPreset(name string) *Preset {
	preset, ok := presets[name]
	if !ok {
		return nil
	}
	return &preset
}

// ListPresets returns a list of all available preset names.
func ListPresets() []string {
	names := make([]string, 0, len(presets))
	for name := range presets {
		names = append(names, name)
	}
	return names
}

// GetAllPresets returns all preset definitions.
func GetAllPresets() map[string]Preset {
	// Return a copy to prevent modification
	result := make(map[string]Preset, len(presets))
	for k, v := range presets {
		result[k] = v
	}
	return result
}

// PresetExists returns true if a preset with the given name exists.
func PresetExists(name string) bool {
	_, ok := presets[name]
	return ok
}
