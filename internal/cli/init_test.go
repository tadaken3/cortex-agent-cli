package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"coragent/internal/agent"

	"gopkg.in/yaml.v3"
)

// ---------------------------------------------------------------------------
// buildInitSpec
// ---------------------------------------------------------------------------

func TestBuildInitSpec(t *testing.T) {
	tests := []struct {
		name     string
		params   initParams
		wantName string
		wantTool bool
		toolType string
		toolName string
		wantRes  bool
		resKey   string
	}{
		{
			name:     "no tool",
			params:   initParams{Name: "my-agent"},
			wantName: "my-agent",
			wantTool: false,
		},
		{
			name:     "with comment",
			params:   initParams{Name: "my-agent", Comment: "A helpful agent"},
			wantName: "my-agent",
			wantTool: false,
		},
		{
			name:     "analyst tool",
			params:   initParams{Name: "sql-agent", ToolType: "cortex_analyst_text_to_sql", ToolName: "my_analyst"},
			wantName: "sql-agent",
			wantTool: true,
			toolType: "cortex_analyst_text_to_sql",
			toolName: "my_analyst",
			wantRes:  true,
			resKey:   "semantic_view",
		},
		{
			name:     "search tool",
			params:   initParams{Name: "search-agent", ToolType: "cortex_search", ToolName: "docs_search"},
			wantName: "search-agent",
			wantTool: true,
			toolType: "cortex_search",
			toolName: "docs_search",
			wantRes:  true,
			resKey:   "search_service",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := buildInitSpec(tt.params)

			if spec.Name != tt.wantName {
				t.Errorf("Name = %q, want %q", spec.Name, tt.wantName)
			}
			if spec.Comment != tt.params.Comment {
				t.Errorf("Comment = %q, want %q", spec.Comment, tt.params.Comment)
			}
			if spec.Models == nil || spec.Models.Orchestration != "auto" {
				t.Error("Models.Orchestration should be \"auto\"")
			}
			if spec.Instructions == nil || spec.Instructions.Response != "You are a helpful assistant.\n" {
				t.Errorf("Instructions.Response = %q, want default", spec.Instructions.Response)
			}

			if tt.wantTool {
				if len(spec.Tools) != 1 {
					t.Fatalf("Tools count = %d, want 1", len(spec.Tools))
				}
				ts := spec.Tools[0].ToolSpec
				if ts["type"] != tt.toolType {
					t.Errorf("ToolSpec type = %v, want %q", ts["type"], tt.toolType)
				}
				if ts["name"] != tt.toolName {
					t.Errorf("ToolSpec name = %v, want %q", ts["name"], tt.toolName)
				}
			} else {
				if len(spec.Tools) != 0 {
					t.Errorf("Tools count = %d, want 0", len(spec.Tools))
				}
			}

			if tt.wantRes {
				res, ok := spec.ToolResources[tt.toolName]
				if !ok {
					t.Fatalf("ToolResources[%q] not found", tt.toolName)
				}
				if _, ok := res[tt.resKey]; !ok {
					t.Errorf("ToolResources[%q] missing key %q", tt.toolName, tt.resKey)
				}
			} else {
				if len(spec.ToolResources) != 0 {
					t.Errorf("ToolResources should be empty, got %v", spec.ToolResources)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// encodeInitSpec
// ---------------------------------------------------------------------------

func TestEncodeInitSpec(t *testing.T) {
	spec := agent.AgentSpec{
		Name: "test-agent",
		Models: &agent.Models{
			Orchestration: "auto",
		},
		Instructions: &agent.Instructions{
			Response: "You are a helpful assistant.\n",
		},
		Tools: []agent.Tool{
			{ToolSpec: map[string]any{
				"type": "cortex_search",
				"name": "docs_search",
			}},
		},
		ToolResources: agent.ToolResources{
			"docs_search": {"search_service": "DATABASE.SCHEMA.SERVICE_NAME"},
		},
	}

	data, err := encodeInitSpec(spec)
	if err != nil {
		t.Fatal(err)
	}
	output := string(data)

	// Should contain key sections
	for _, want := range []string{"name: test-agent", "orchestration: auto", "cortex_search", "docs_search", "search_service"} {
		if !strings.Contains(output, want) {
			t.Errorf("output missing %q:\n%s", want, output)
		}
	}
}

func TestEncodeInitSpec_MultilineInstructions(t *testing.T) {
	spec := agent.AgentSpec{
		Name: "test-agent",
		Instructions: &agent.Instructions{
			Response: "You are a helpful assistant.\n",
		},
	}

	data, err := encodeInitSpec(spec)
	if err != nil {
		t.Fatal(err)
	}
	output := string(data)

	if !strings.Contains(output, "response: |") {
		t.Errorf("expected literal block style for multiline instructions, got:\n%s", output)
	}
}

func TestEncodeInitSpec_NoTool(t *testing.T) {
	spec := agent.AgentSpec{
		Name: "bare-agent",
		Models: &agent.Models{
			Orchestration: "auto",
		},
		Instructions: &agent.Instructions{
			Response: "You are a helpful assistant.\n",
		},
	}

	data, err := encodeInitSpec(spec)
	if err != nil {
		t.Fatal(err)
	}
	output := string(data)

	if strings.Contains(output, "tools:") {
		t.Errorf("output should not contain tools section:\n%s", output)
	}
	if strings.Contains(output, "tool_resources:") {
		t.Errorf("output should not contain tool_resources section:\n%s", output)
	}
}

func TestEncodeInitSpec_RoundTrip(t *testing.T) {
	spec := agent.AgentSpec{
		Name:    "roundtrip-agent",
		Comment: "test comment",
		Models:  &agent.Models{Orchestration: "auto"},
		Instructions: &agent.Instructions{
			Response: "You are a helpful assistant.\n",
		},
		Tools: []agent.Tool{
			{ToolSpec: map[string]any{
				"type": "cortex_search",
				"name": "my_search",
			}},
		},
		ToolResources: agent.ToolResources{
			"my_search": {"search_service": "DB.SC.SVC"},
		},
	}

	data, err := encodeInitSpec(spec)
	if err != nil {
		t.Fatal(err)
	}

	var parsed agent.AgentSpec
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("round-trip unmarshal failed: %v\nYAML:\n%s", err, string(data))
	}
	if parsed.Name != "roundtrip-agent" {
		t.Errorf("round-trip Name = %q, want %q", parsed.Name, "roundtrip-agent")
	}
}

// ---------------------------------------------------------------------------
// defaultOutPath / validateAgentName / parseToolSelection
// ---------------------------------------------------------------------------

func TestDefaultOutPath(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"my-agent", "my-agent.yaml"},
		{"foo", "foo.yaml"},
	}
	for _, tt := range tests {
		got := defaultOutPath(tt.name)
		if got != tt.want {
			t.Errorf("defaultOutPath(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestValidateAgentName(t *testing.T) {
	if err := validateAgentName("valid-name"); err != nil {
		t.Errorf("unexpected error for valid name: %v", err)
	}
	if err := validateAgentName(""); err == nil {
		t.Error("expected error for empty name")
	}
	if err := validateAgentName("   "); err == nil {
		t.Error("expected error for whitespace-only name")
	}
}

func TestParseToolSelection(t *testing.T) {
	tests := []struct {
		input    string
		wantType string
		wantOK   bool
	}{
		{"1", "cortex_analyst_text_to_sql", true},
		{"2", "cortex_search", true},
		{"3", "", true},
		{"", "", true},
		{"4", "", false},
		{"abc", "", false},
	}
	for _, tt := range tests {
		gotType, gotOK := parseToolSelection(tt.input)
		if gotType != tt.wantType || gotOK != tt.wantOK {
			t.Errorf("parseToolSelection(%q) = (%q, %v), want (%q, %v)",
				tt.input, gotType, gotOK, tt.wantType, tt.wantOK)
		}
	}
}

// ---------------------------------------------------------------------------
// newInitCmd (integration-style tests via flags)
// ---------------------------------------------------------------------------

func TestInitCmd_WithFlags(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "test.yaml")

	opts := &RootOptions{}
	cmd := newInitCmd(opts)
	cmd.SetArgs([]string{"--name", "flag-agent", "--comment", "from flags", "--out", outPath})

	var buf bytes.Buffer
	cmd.SetOut(&buf)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error: %v", err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}

	var spec agent.AgentSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if spec.Name != "flag-agent" {
		t.Errorf("Name = %q, want %q", spec.Name, "flag-agent")
	}
	if spec.Comment != "from flags" {
		t.Errorf("Comment = %q, want %q", spec.Comment, "from flags")
	}

	if !strings.Contains(buf.String(), "created") {
		t.Errorf("output should contain 'created', got: %s", buf.String())
	}
}

func TestInitCmd_DefaultOutPath(t *testing.T) {
	dir := t.TempDir()
	origDir, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(origDir)

	opts := &RootOptions{}
	cmd := newInitCmd(opts)
	cmd.SetArgs([]string{"--name", "my-agent", "--comment", ""})

	var buf bytes.Buffer
	cmd.SetOut(&buf)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error: %v", err)
	}

	expected := filepath.Join(dir, "my-agent.yaml")
	if _, err := os.Stat(expected); os.IsNotExist(err) {
		t.Errorf("expected file %q to be created", expected)
	}
}

func TestInitCmd_OverwriteProtection(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "exists.yaml")
	os.WriteFile(existing, []byte("existing"), 0o644)

	opts := &RootOptions{}
	cmd := newInitCmd(opts)
	cmd.SetArgs([]string{"--name", "exists", "--comment", "", "--out", existing})

	var buf bytes.Buffer
	cmd.SetOut(&buf)

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for existing file, got nil")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Errorf("error should mention 'already exists', got: %v", err)
	}
}

func TestInitCmd_ValidYAMLOutput(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "valid.yaml")

	opts := &RootOptions{}
	cmd := newInitCmd(opts)
	cmd.SetArgs([]string{"--name", "yaml-agent", "--comment", "test", "--out", outPath})

	var buf bytes.Buffer
	cmd.SetOut(&buf)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error: %v", err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}

	var spec agent.AgentSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		t.Fatalf("generated YAML is invalid: %v\n%s", err, string(data))
	}

	if spec.Name != "yaml-agent" {
		t.Errorf("Name = %q, want %q", spec.Name, "yaml-agent")
	}
	if spec.Models == nil || spec.Models.Orchestration != "auto" {
		t.Error("Models.Orchestration should be 'auto'")
	}
	if spec.Instructions == nil || spec.Instructions.Response == "" {
		t.Error("Instructions.Response should not be empty")
	}
}

func TestInitCmd_EmptyCommentFlag(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "nocomment.yaml")

	opts := &RootOptions{}
	cmd := newInitCmd(opts)
	cmd.SetArgs([]string{"--name", "nc-agent", "--comment", "", "--out", outPath})

	var buf bytes.Buffer
	cmd.SetOut(&buf)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error: %v", err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(data), "comment:") {
		t.Errorf("output should not contain comment when explicitly empty:\n%s", string(data))
	}
}

func TestInitCmd_MissingName(t *testing.T) {
	opts := &RootOptions{}
	cmd := newInitCmd(opts)
	cmd.SetArgs([]string{})

	var buf bytes.Buffer
	cmd.SetOut(&buf)

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error when name not provided via flag and no stdin")
	}
}
