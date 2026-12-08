package cmd

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cobbler/cobblerclient"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// newFormatTestCmd returns a command that has the --format flag set to format and its stdout captured in the buffer.
func newFormatTestCmd(t *testing.T, format string) (*cobra.Command, *bytes.Buffer) {
	t.Helper()
	cmd := &cobra.Command{Use: "list"}
	addFormatFlag(cmd)
	if format != "" {
		cobblerclient.FailOnError(t, cmd.Flags().Set("format", format))
	}
	stdout := bytes.NewBufferString("")
	cmd.SetOut(stdout)
	return cmd, stdout
}

func Test_ListItems_Plain(t *testing.T) {
	// Arrange
	cmd, stdout := newFormatTestCmd(t, "")

	// Act
	err := listItems(cmd, "distros", []string{"b", "a"})

	// Assert
	cobblerclient.FailOnError(t, err)
	if stdout.String() != "distros:\n   a\n   b\n\n" {
		t.Fatalf("unexpected plain output: %q", stdout.String())
	}
}

func Test_ListItems_Structured(t *testing.T) {
	tests := []struct {
		name      string
		format    string
		items     []string
		unmarshal func([]byte, interface{}) error
		want      []string
	}{
		{"json", "json", []string{"b", "a"}, json.Unmarshal, []string{"a", "b"}},
		{"json uppercase", "JSON", []string{"a"}, json.Unmarshal, []string{"a"}},
		{"json empty", "json", nil, json.Unmarshal, []string{}},
		{"yaml", "yaml", []string{"b", "a"}, yaml.Unmarshal, []string{"a", "b"}},
		{"yaml uppercase", "YAML", []string{"a"}, yaml.Unmarshal, []string{"a"}},
		{"yaml empty", "yaml", nil, yaml.Unmarshal, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			cmd, stdout := newFormatTestCmd(t, tt.format)

			// Act
			err := listItems(cmd, "distros", tt.items)

			// Assert
			cobblerclient.FailOnError(t, err)
			got := []string{}
			cobblerclient.FailOnError(t, tt.unmarshal(stdout.Bytes(), &got))
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			if tt.items == nil && strings.Contains(stdout.String(), "null") {
				t.Fatalf("empty list rendered as null: %q", stdout.String())
			}
		})
	}
}

func Test_ListItems_InvalidFormat(t *testing.T) {
	// Arrange
	cmd, stdout := newFormatTestCmd(t, "xml")

	// Act
	err := listItems(cmd, "distros", []string{"a"})

	// Assert
	if err == nil {
		t.Fatal("expected an error for an invalid format")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected no output, got %q", stdout.String())
	}
}

// The format must be rejected before a connection to the server is attempted, so this needs no server.
func Test_ListCmd_InvalidFormat(t *testing.T) {
	commands := [][]string{
		{"list"},
		{"distro", "list"},
		{"profile", "list"},
		{"system", "list"},
		{"interface", "list"},
		{"repo", "list"},
		{"image", "list"},
		{"menu", "list"},
		{"template", "list"},
		{"distro-group", "list"},
		{"profile-group", "list"},
		{"system-group", "list"},
	}
	for _, args := range commands {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			// Arrange
			cobra.OnInitialize(initConfig, setupLogger)
			rootCmd := NewRootCmd()
			rootCmd.SetArgs(
				append([]string{"--config", "../testing/.cobbler.yaml"}, append(args, "--format", "xml")...),
			)
			rootCmd.SetOut(bytes.NewBufferString(""))
			rootCmd.SetErr(bytes.NewBufferString(""))

			// Act
			err := rootCmd.Execute()

			// Assert
			if err == nil || !strings.Contains(err.Error(), "invalid format") {
				t.Fatalf("expected an invalid format error, got %v", err)
			}
		})
	}
}
