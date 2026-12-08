package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/cobbler/cobblerclient"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
	"io"
	"strings"
	"testing"
)

func Test_ListCmd(t *testing.T) {
	// Arrange
	cobra.OnInitialize(initConfig, setupLogger)
	rootCmd := NewRootCmd()
	rootCmd.SetArgs([]string{"--config", "../testing/.cobbler.yaml", "list"})
	stdout := bytes.NewBufferString("")
	stderr := bytes.NewBufferString("")
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	// Act
	err := rootCmd.Execute()

	// Assert
	cobblerclient.FailOnError(t, err)
	FailOnNonEmptyStream(t, stderr)
	stdoutBytes, err := io.ReadAll(stdout)
	if err != nil {
		t.Fatal(err)
	}
	stdoutString := string(stdoutBytes)
	for _, heading := range []string{
		"distros:", "profiles:", "systems:", "repos:", "images:", "menus:", "templates:",
		"distro_groups:", "profile_groups:", "system_groups:", "interfaces:",
	} {
		if !strings.Contains(stdoutString, heading) {
			fmt.Println(stdoutString)
			t.Fatalf("no heading for %s present", heading)
		}
	}
}

func Test_ListCmd_Formats(t *testing.T) {
	sections := []string{
		"distros", "profiles", "systems", "repos", "images", "menus", "templates",
		"distro_groups", "profile_groups", "system_groups", "interfaces",
	}
	for _, format := range []string{"json", "yaml"} {
		t.Run(format, func(t *testing.T) {
			// Arrange
			cobra.OnInitialize(initConfig, setupLogger)
			rootCmd := NewRootCmd()
			rootCmd.SetArgs([]string{"--config", "../testing/.cobbler.yaml", "list", "--format", format})
			stdout := bytes.NewBufferString("")
			stderr := bytes.NewBufferString("")
			rootCmd.SetOut(stdout)
			rootCmd.SetErr(stderr)

			// Act
			err := rootCmd.Execute()

			// Assert
			cobblerclient.FailOnError(t, err)
			FailOnNonEmptyStream(t, stderr)
			result := map[string]interface{}{}
			if format == "json" {
				err = json.Unmarshal(stdout.Bytes(), &result)
			} else {
				err = yaml.Unmarshal(stdout.Bytes(), &result)
			}
			cobblerclient.FailOnError(t, err)
			for _, section := range sections {
				if _, ok := result[section]; !ok {
					t.Fatalf("section %s missing in %s output", section, format)
				}
			}
		})
	}
}

func Test_DistroListCmd_Format(t *testing.T) {
	// Arrange
	cobra.OnInitialize(initConfig, setupLogger)
	rootCmd := NewRootCmd()
	rootCmd.SetArgs([]string{"--config", "../testing/.cobbler.yaml", "distro", "list", "--format", "json"})
	stdout := bytes.NewBufferString("")
	stderr := bytes.NewBufferString("")
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	// Act
	err := rootCmd.Execute()

	// Assert
	cobblerclient.FailOnError(t, err)
	FailOnNonEmptyStream(t, stderr)
	var names []string
	cobblerclient.FailOnError(t, json.Unmarshal(stdout.Bytes(), &names))
}

func Test_InterfaceListCmd_Format(t *testing.T) {
	// Arrange
	cobra.OnInitialize(initConfig, setupLogger)
	rootCmd := NewRootCmd()
	rootCmd.SetArgs([]string{"--config", "../testing/.cobbler.yaml", "interface", "list", "--format", "json"})
	stdout := bytes.NewBufferString("")
	stderr := bytes.NewBufferString("")
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	// Act
	err := rootCmd.Execute()

	// Assert
	cobblerclient.FailOnError(t, err)
	FailOnNonEmptyStream(t, stderr)
	var grouped map[string][]string
	cobblerclient.FailOnError(t, json.Unmarshal(stdout.Bytes(), &grouped))
}
