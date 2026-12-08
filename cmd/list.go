// SPDX-License-Identifier: GPL-2.0-or-later
// SPDX-FileCopyrightText: 2021 Dominik Gedon <dgedon@suse.de>
// SPDX-FileCopyrightText: Copyright SUSE LLC

package cmd

import (
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
	"sort"
	"strings"
)

const (
	formatPlain = "plain"
	formatJSON  = "json"
	formatYAML  = "yaml"
)

// addFormatFlag registers the --format flag of the list commands and validates its value before the command runs, so
// an invalid value fails without contacting the server.
func addFormatFlag(cmd *cobra.Command) {
	cmd.Flags().String("format", formatPlain, `the output format, must be one of "plain", "JSON" or "YAML"`)
	_ = cmd.RegisterFlagCompletionFunc(
		"format",
		func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
			return []string{formatPlain, formatJSON, formatYAML}, cobra.ShellCompDirectiveNoFileComp
		},
	)
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		_, err := getListFormat(cmd)
		return err
	}
}

// getListFormat returns the normalized value of the --format flag of cmd.
func getListFormat(cmd *cobra.Command) (string, error) {
	value, err := cmd.Flags().GetString("format")
	if err != nil {
		return "", err
	}
	format := strings.ToLower(value)
	switch format {
	case formatPlain, formatJSON, formatYAML:
		return format, nil
	}
	return "", fmt.Errorf("invalid format %q, must be one of \"plain\", \"json\" or \"yaml\"", value)
}

// writeStructured writes v to stdout as JSON (indented) or YAML.
func writeStructured(cmd *cobra.Command, format string, v interface{}) error {
	var out []byte
	var err error
	switch format {
	case formatJSON:
		out, err = json.MarshalIndent(v, "", "  ")
		out = append(out, '\n')
	case formatYAML:
		out, err = yaml.Marshal(v)
	default:
		err = fmt.Errorf("unsupported structured format %q", format)
	}
	if err != nil {
		return err
	}
	_, err = cmd.OutOrStdout().Write(out)
	return err
}

// sortedNames returns a sorted copy of names which is never nil, so that empty lists render as [] and not as null.
func sortedNames(names []string) []string {
	sorted := make([]string, len(names))
	copy(sorted, names)
	sort.Strings(sorted)
	return sorted
}

// NewListCmd represents the list command
func NewListCmd() *cobra.Command {
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List configuration",
		Long: "Lists all configuration which Cobbler can obtain from the saved data. There are also report " +
			"subcommands for\n" +
			"most of the other Cobbler commands (currently: distro, profile, system, repo, image, menu).\n" +
			"Identical to 'cobbler report'.\n" +
			"\n" +
			"The output format can be selected with --format (plain, json or yaml).",

		RunE: func(cmd *cobra.Command, args []string) error {
			format, err := getListFormat(cmd)
			if err != nil {
				return err
			}
			err = generateCobblerClient()
			if err != nil {
				return err
			}

			// The order of the sections is the order of the plain output.
			sections := []struct {
				name  string
				fetch func() ([]string, error)
			}{
				{"distros", Client.ListDistroNames},
				{"profiles", Client.ListProfileNames},
				{"systems", Client.ListSystemNames},
				{"repos", Client.ListRepoNames},
				{"images", Client.ListImageNames},
				{"menus", Client.ListMenuNames},
				{"templates", Client.ListTemplateNames},
				{"distro_groups", Client.ListDistroGroupNames},
				{"profile_groups", Client.ListProfileGroupNames},
				{"system_groups", Client.ListSystemGroupNames},
			}
			names := make(map[string][]string, len(sections))
			for _, section := range sections {
				sectionNames, err := section.fetch()
				if err != nil {
					return err
				}
				names[section.name] = sortedNames(sectionNames)
			}
			interfacesBySystem, err := interfaceNamesBySystem()
			if err != nil {
				return err
			}

			if format != formatPlain {
				result := make(map[string]interface{}, len(sections)+1)
				for name, sectionNames := range names {
					result[name] = sectionNames
				}
				result["interfaces"] = interfacesBySystem
				return writeStructured(cmd, format, result)
			}
			for _, section := range sections {
				if err := listItems(cmd, section.name, names[section.name]); err != nil {
					return err
				}
			}
			listInterfaces(cmd, "interfaces", interfacesBySystem)
			return nil
		},
	}
	addFormatFlag(listCmd)
	return listCmd
}

// listInterfaces prints interface names grouped by system. A non-empty heading is printed first and the groups
// are indented below it, which is how the global list command embeds the interfaces.
func listInterfaces(cmd *cobra.Command, heading string, grouped map[string][]string) {
	indent := ""
	if heading != "" {
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s:\n", heading)
		indent = "   "
	}
	systemNames := make([]string, 0, len(grouped))
	for systemName := range grouped {
		systemNames = append(systemNames, systemName)
	}
	sort.Strings(systemNames)
	for _, systemName := range systemNames {
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s%s:\n", indent, systemName)
		for _, n := range grouped[systemName] {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s    %s\n", indent, n)
		}
	}
	if heading != "" {
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "")
	}
}

// listItems prints the sorted names of one item type in the format selected by the --format flag of cmd. Plain output
// has the heading what, JSON and YAML output is a list of the names only.
func listItems(cmd *cobra.Command, what string, items []string) error {
	format, err := getListFormat(cmd)
	if err != nil {
		return err
	}
	items = sortedNames(items)
	if format != formatPlain {
		return writeStructured(cmd, format, items)
	}
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s:\n", what)
	for _, item := range items {
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "   %s\n", item)
	}
	_, _ = fmt.Fprintln(cmd.OutOrStdout(), "")
	return nil
}
