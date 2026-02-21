package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateCmd_ValidFile(t *testing.T) {
	dir := t.TempDir()
	yamlContent := `
name: test-agent
comment: A test agent
`
	path := filepath.Join(dir, "agent.yaml")
	if err := os.WriteFile(path, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	opts := &RootOptions{}
	cmd := newValidateCmd(opts)
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{path})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "ok:") {
		t.Errorf("expected output to contain 'ok:', got: %q", out)
	}
	if !strings.Contains(out, path) {
		t.Errorf("expected output to contain file path %q, got: %q", path, out)
	}
}

func TestValidateCmd_MultipleFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"agent1.yaml", "agent2.yaml"} {
		content := "name: " + strings.TrimSuffix(name, ".yaml") + "\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	opts := &RootOptions{}
	cmd := newValidateCmd(opts)
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{dir})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	out := buf.String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Errorf("expected 2 ok lines, got %d: %q", len(lines), out)
	}
	for _, line := range lines {
		if !strings.HasPrefix(line, "ok: ") {
			t.Errorf("expected line to start with 'ok: ', got: %q", line)
		}
	}
}

func TestValidateCmd_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(path, []byte("name: [invalid yaml"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := &RootOptions{}
	cmd := newValidateCmd(opts)
	cmd.SetArgs([]string{path})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for invalid YAML, got nil")
	}
}

func TestValidateCmd_NonExistentPath(t *testing.T) {
	opts := &RootOptions{}
	cmd := newValidateCmd(opts)
	cmd.SetArgs([]string{"/nonexistent/path/agent.yaml"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for nonexistent path, got nil")
	}
}

func TestValidateCmd_MissingName(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "no-name.yaml")
	if err := os.WriteFile(path, []byte("comment: no name field\n"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := &RootOptions{}
	cmd := newValidateCmd(opts)
	cmd.SetArgs([]string{path})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing name, got nil")
	}
	if !strings.Contains(err.Error(), "name") {
		t.Errorf("expected error about 'name', got: %v", err)
	}
}

func TestValidateCmd_UnknownField(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "unknown.yaml")
	content := `
name: test-agent
unknown_field: should cause error
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	opts := &RootOptions{}
	cmd := newValidateCmd(opts)
	cmd.SetArgs([]string{path})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for unknown field, got nil")
	}
}

func TestValidateCmd_DefaultPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "agent.yaml")
	if err := os.WriteFile(path, []byte("name: default-agent\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Change to temp dir so default "." picks up the file
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig)

	opts := &RootOptions{}
	cmd := newValidateCmd(opts)
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "ok:") {
		t.Errorf("expected output to contain 'ok:', got: %q", out)
	}
}

func TestValidateCmd_EmptyDirectory(t *testing.T) {
	dir := t.TempDir()

	opts := &RootOptions{}
	cmd := newValidateCmd(opts)
	cmd.SetArgs([]string{dir})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for empty directory, got nil")
	}
}

func TestValidateCmd_Recursive(t *testing.T) {
	dir := t.TempDir()
	subdir := filepath.Join(dir, "sub")
	if err := os.MkdirAll(subdir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "root.yaml"), []byte("name: root-agent\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subdir, "child.yaml"), []byte("name: child-agent\n"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := &RootOptions{}
	cmd := newValidateCmd(opts)
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{dir, "-R"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	out := buf.String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Errorf("expected 2 ok lines (recursive), got %d: %q", len(lines), out)
	}
}

func TestValidateCmd_NonRecursiveIgnoresSubdirs(t *testing.T) {
	dir := t.TempDir()
	subdir := filepath.Join(dir, "sub")
	if err := os.MkdirAll(subdir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "root.yaml"), []byte("name: root-agent\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subdir, "child.yaml"), []byte("name: child-agent\n"), 0644); err != nil {
		t.Fatal(err)
	}

	opts := &RootOptions{}
	cmd := newValidateCmd(opts)
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{dir})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	out := buf.String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 1 {
		t.Errorf("expected 1 ok line (non-recursive), got %d: %q", len(lines), out)
	}
}

func TestValidateCmd_WithEnvVars(t *testing.T) {
	dir := t.TempDir()
	content := `
vars:
  dev:
    DB_NAME: DEV_DB
  default:
    DB_NAME: DEFAULT_DB

name: env-agent
deploy:
  database: ${ vars.DB_NAME }
  schema: MY_SCHEMA
`
	path := filepath.Join(dir, "agent.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	opts := &RootOptions{Env: "dev"}
	cmd := newValidateCmd(opts)
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{path})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected no error with env vars, got: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "ok:") {
		t.Errorf("expected output to contain 'ok:', got: %q", out)
	}
}

func TestValidateCmd_InvalidGrantPrivilege(t *testing.T) {
	dir := t.TempDir()
	content := `
name: grant-agent
deploy:
  database: MY_DB
  schema: MY_SCHEMA
  grant:
    account_roles:
      - role: ANALYST
        privileges:
          - INVALID_PRIV
`
	path := filepath.Join(dir, "agent.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	opts := &RootOptions{}
	cmd := newValidateCmd(opts)
	cmd.SetArgs([]string{path})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for invalid grant privilege, got nil")
	}
	if !strings.Contains(err.Error(), "invalid privilege") {
		t.Errorf("expected error about 'invalid privilege', got: %v", err)
	}
}
