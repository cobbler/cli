// SPDX-License-Identifier: GPL-2.0-or-later
// SPDX-FileCopyrightText: 2021 Dominik Gedon <dgedon@suse.de>
// SPDX-FileCopyrightText: Copyright SUSE LLC

package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"sort"
)

// NewListCmd represents the list command
func NewListCmd() *cobra.Command {
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List configuration",
		Long: `Lists all configuration which Cobbler can obtain from the saved data. There are also report subcommands for
most of the other Cobbler commands (currently: distro, profile, system, repo, image, menu).
Identical to 'cobbler report'`,

		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			distroNames, err := Client.ListDistroNames()
			if err != nil {
				return err
			}
			profileNames, err := Client.ListProfileNames()
			if err != nil {
				return err
			}
			systemNames, err := Client.ListSystemNames()
			if err != nil {
				return err
			}
			repoNames, err := Client.ListRepoNames()
			if err != nil {
				return err
			}
			imageNames, err := Client.ListImageNames()
			if err != nil {
				return err
			}
			menuNames, err := Client.ListMenuNames()
			if err != nil {
				return err
			}
			templateNames, err := Client.ListTemplateNames()
			if err != nil {
				return err
			}
			distroGroupNames, err := Client.ListDistroGroupNames()
			if err != nil {
				return err
			}
			profileGroupNames, err := Client.ListProfileGroupNames()
			if err != nil {
				return err
			}
			systemGroupNames, err := Client.ListSystemGroupNames()
			if err != nil {
				return err
			}
			interfacesBySystem, err := interfaceNamesBySystem()
			if err != nil {
				return err
			}
			listItems(cmd, "distros", distroNames)
			listItems(cmd, "profiles", profileNames)
			listItems(cmd, "systems", systemNames)
			listItems(cmd, "repos", repoNames)
			listItems(cmd, "images", imageNames)
			listItems(cmd, "menus", menuNames)
			listItems(cmd, "templates", templateNames)
			listItems(cmd, "distro_groups", distroGroupNames)
			listItems(cmd, "profile_groups", profileGroupNames)
			listItems(cmd, "system_groups", systemGroupNames)
			listInterfaces(cmd, "interfaces", interfacesBySystem)
			return nil
		},
	}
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

func listItems(cmd *cobra.Command, what string, items []string) {
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s:\n", what)
	sort.Strings(items)
	for _, item := range items {
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "   %s\n", item)
	}
	_, _ = fmt.Fprintln(cmd.OutOrStdout(), "")
}
