package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"coragent/internal/agent"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

type initParams struct {
	Name     string
	Comment  string
	ToolType string // "cortex_analyst_text_to_sql", "cortex_search", or ""
	ToolName string
}

// buildInitSpec constructs an AgentSpec from the given initParams.
func buildInitSpec(p initParams) agent.AgentSpec {
	spec := agent.AgentSpec{
		Name:    p.Name,
		Comment: p.Comment,
		Models:  &agent.Models{Orchestration: "auto"},
		Instructions: &agent.Instructions{
			Response: "You are a helpful assistant.\n",
		},
	}

	if p.ToolType != "" && p.ToolName != "" {
		spec.Tools = []agent.Tool{
			{ToolSpec: map[string]any{
				"type": p.ToolType,
				"name": p.ToolName,
			}},
		}
		spec.ToolResources = agent.ToolResources{
			p.ToolName: toolResourcePlaceholder(p.ToolType),
		}
	}

	return spec
}

// toolResourcePlaceholder returns a placeholder resource config for the given tool type.
func toolResourcePlaceholder(toolType string) map[string]any {
	switch toolType {
	case "cortex_analyst_text_to_sql":
		return map[string]any{"semantic_view": "DATABASE.SCHEMA.SEMANTIC_VIEW_NAME"}
	case "cortex_search":
		return map[string]any{"search_service": "DATABASE.SCHEMA.SERVICE_NAME"}
	default:
		return map[string]any{}
	}
}

// encodeInitSpec encodes an AgentSpec to YAML bytes with literal block style for multiline values.
func encodeInitSpec(spec agent.AgentSpec) ([]byte, error) {
	var doc yaml.Node
	if err := doc.Encode(spec); err != nil {
		return nil, fmt.Errorf("marshal YAML: %w", err)
	}
	setLiteralStyleForMultiline(&doc)

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, fmt.Errorf("marshal YAML: %w", err)
	}
	enc.Close()
	return buf.Bytes(), nil
}

// defaultOutPath returns the default output file path for the given agent name.
func defaultOutPath(name string) string {
	return name + ".yaml"
}

// validateAgentName checks that the agent name is non-empty.
func validateAgentName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("agent name must not be empty")
	}
	return nil
}

// parseToolSelection maps user input to a tool type string.
// Returns the tool type and whether the input was valid.
func parseToolSelection(input string) (string, bool) {
	switch input {
	case "1":
		return "cortex_analyst_text_to_sql", true
	case "2":
		return "cortex_search", true
	case "3", "":
		return "", true
	default:
		return "", false
	}
}

func newInitCmd(opts *RootOptions) *cobra.Command {
	var (
		flagName    string
		flagComment string
		flagOut     string
	)

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create a new agent YAML file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			p := initParams{}

			// --- Name ---
			if cmd.Flags().Changed("name") {
				p.Name = flagName
			} else {
				name, err := readLine("Agent name: ")
				if err != nil {
					if errors.Is(err, errInterrupted) {
						return nil
					}
					return err
				}
				p.Name = name
			}
			if err := validateAgentName(p.Name); err != nil {
				return err
			}

			// --- Comment ---
			if cmd.Flags().Changed("comment") {
				p.Comment = flagComment
			} else {
				comment, err := readLine("Comment (optional): ")
				if err != nil {
					if errors.Is(err, errInterrupted) {
						return nil
					}
					return err
				}
				p.Comment = comment
			}

			// --- Tool type ---
			if !cmd.Flags().Changed("name") {
				fmt.Fprintln(os.Stderr, "Tool type:")
				fmt.Fprintln(os.Stderr, "  [1] cortex_analyst_text_to_sql")
				fmt.Fprintln(os.Stderr, "  [2] cortex_search")
				fmt.Fprintln(os.Stderr, "  [3] none")

				for {
					sel, err := readLine("Select tool [1-3]: ")
					if err != nil {
						if errors.Is(err, errInterrupted) {
							return nil
						}
						return err
					}
					toolType, ok := parseToolSelection(sel)
					if !ok {
						fmt.Fprintln(os.Stderr, "Invalid selection. Please enter 1, 2, or 3.")
						continue
					}
					p.ToolType = toolType
					break
				}

				// --- Tool name ---
				if p.ToolType != "" {
					name, err := readLine("Tool name: ")
					if err != nil {
						if errors.Is(err, errInterrupted) {
							return nil
						}
						return err
					}
					if strings.TrimSpace(name) == "" {
						return errors.New("tool name must not be empty")
					}
					p.ToolName = name
				}
			}

			// --- Build and encode ---
			spec := buildInitSpec(p)
			data, err := encodeInitSpec(spec)
			if err != nil {
				return err
			}

			// --- Output path ---
			outPath := flagOut
			if outPath == "" {
				outPath = defaultOutPath(p.Name)
			}

			// --- Overwrite protection ---
			if _, err := os.Stat(outPath); err == nil {
				return fmt.Errorf("%s already exists", outPath)
			}

			if err := os.WriteFile(outPath, data, 0o644); err != nil {
				return fmt.Errorf("write %q: %w", outPath, err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "created %s\n", outPath)
			return nil
		},
	}

	cmd.Flags().StringVarP(&flagName, "name", "n", "", "Agent name")
	cmd.Flags().StringVar(&flagComment, "comment", "", "Agent comment")
	cmd.Flags().StringVarP(&flagOut, "out", "o", "", "Output file path (default: <agent-name>.yaml)")

	return cmd
}
