// SPDX-License-Identifier: GPL-2.0-or-later
// SPDX-FileCopyrightText: 2021 Dominik Gedon <dgedon@suse.de>
// SPDX-FileCopyrightText: Copyright SUSE LLC

package cmd

import (
	"encoding/json"
	"fmt"
	cobbler "github.com/cobbler/cobblerclient"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"
)

func updateDistroFromFlags(cmd *cobra.Command, distro *cobbler.Distro) error {
	var inPlace bool
	var err error
	if cmd.Flags().Lookup("in-place") != nil {
		inPlace, err = cmd.Flags().GetBool("in-place")
		if err != nil {
			return err
		}
	}
	cmd.Flags().Visit(func(flag *pflag.Flag) {
		if err != nil {
			// If one of the previous flags has had an error just directly return.
			return
		}
		switch flag.Name {
		// The rename & copy operations are special operations as such we cannot blindly set this inside here.
		// Any rename & copy operation must be handled outside of this method.
		case "arch":
			var distroNewArch string
			distroNewArch, err = cmd.Flags().GetString("arch")
			if err != nil {
				return
			}
			distro.Arch = distroNewArch
		case "autoinstall-meta":
			fallthrough
		case "autoinstall-meta-json":
			fallthrough
		case "autoinstall-meta-inherit":
			if cmd.Flags().Lookup("autoinstall-meta-inherit").Changed {
				distro.AutoinstallMeta.Data = make(map[string]interface{})
				distro.AutoinstallMeta.IsInherited, err = cmd.Flags().GetBool("autoinstall-meta-inherit")
				if err != nil {
					return
				}
			} else {
				var distroNewAutoinstallMeta map[string]string
				distroNewAutoinstallMeta, err = cmd.Flags().GetStringToString("autoinstall-meta")
				if err != nil {
					return
				}
				newMeta := convertMapStringToMapInterface(distroNewAutoinstallMeta)
				if err = mergeJSONObjectFlag(cmd, "autoinstall-meta-json", newMeta); err != nil {
					return
				}
				if inPlace {
					err = Client.ModifyItemInPlace(
						"distro",
						distro.Name,
						"autoinstall_meta",
						newMeta,
					)
					if err != nil {
						return
					}
				} else {
					distro.AutoinstallMeta.IsInherited = false
					distro.AutoinstallMeta.Data = newMeta
				}
			}
		case "boot-loaders":
			fallthrough
		case "boot-loaders-inherit":
			var distroNewBootLoaders []string
			distroNewBootLoaders, err = cmd.Flags().GetStringSlice("boot-loaders")
			if err != nil {
				return
			}
			if cmd.Flags().Lookup("boot-loaders-inherit").Changed {
				distro.BootLoaders.Data = []string{}
				distro.BootLoaders.IsInherited, err = cmd.Flags().GetBool("boot-loaders-inherit")
				if err != nil {
					return
				}
			} else {
				distro.BootLoaders.IsInherited = false
				distro.BootLoaders.Data = distroNewBootLoaders
			}
		case "breed":
			var distroNewBreed string
			distroNewBreed, err = cmd.Flags().GetString("breed")
			if err != nil {
				return
			}
			distro.Breed = distroNewBreed
		case "comment":
			var distroNewComment string
			distroNewComment, err = cmd.Flags().GetString("comment")
			if err != nil {
				return
			}
			distro.Comment = distroNewComment
		case "initrd":
			var distroNewInitrd string
			distroNewInitrd, err = cmd.Flags().GetString("initrd")
			if err != nil {
				return
			}
			distro.Initrd = distroNewInitrd
		case "remote-boot-initrd":
			var distroNewRemoteBootInitrd string
			distroNewRemoteBootInitrd, err = cmd.Flags().GetString("remote-boot-initrd")
			if err != nil {
				return
			}
			distro.RemoteBootInitrd = distroNewRemoteBootInitrd
		case "kernel":
			var distroNewKernel string
			distroNewKernel, err = cmd.Flags().GetString("kernel")
			if err != nil {
				return
			}
			distro.Kernel = distroNewKernel
		case "remote-boot-kernel":
			var distroNewRemoteBootKernel string
			distroNewRemoteBootKernel, err = cmd.Flags().GetString("remote-boot-kernel")
			if err != nil {
				return
			}
			distro.RemoteBootKernel = distroNewRemoteBootKernel
		case "remote-boot-iso":
			var distroNewRemoteBootIso string
			distroNewRemoteBootIso, err = cmd.Flags().GetString("remote-boot-iso")
			if err != nil {
				return
			}
			distro.RemoteBootIso = distroNewRemoteBootIso
		case "kernel-options":
			fallthrough
		case "kernel-options-json":
			fallthrough
		case "kernel-options-inherit":
			if cmd.Flags().Lookup("kernel-options-inherit").Changed {
				distro.KernelOptions.Data = make(map[string]interface{})
				distro.KernelOptions.IsInherited, err = cmd.Flags().GetBool("kernel-options-inherit")
				if err != nil {
					return
				}
			} else {
				var newKernelOptions map[string]string
				newKernelOptions, err = cmd.Flags().GetStringToString("kernel-options")
				if err != nil {
					return
				}
				newOptions := convertMapStringToMapInterface(newKernelOptions)
				if err = mergeJSONObjectFlag(cmd, "kernel-options-json", newOptions); err != nil {
					return
				}
				if inPlace {
					err = Client.ModifyItemInPlace(
						"distro",
						distro.Name,
						"kernel_options",
						newOptions,
					)
					if err != nil {
						return
					}
				} else {
					distro.KernelOptions.IsInherited = false
					distro.KernelOptions.Data = newOptions
				}
			}
		case "kernel-options-post":
			fallthrough
		case "kernel-options-post-json":
			fallthrough
		case "kernel-options-post-inherit":
			if cmd.Flags().Lookup("kernel-options-post-inherit").Changed {
				distro.KernelOptionsPost.Data = make(map[string]interface{})
				distro.KernelOptionsPost.IsInherited, err = cmd.Flags().GetBool("kernel-options-post-inherit")
				if err != nil {
					return
				}
			} else {
				var newKernelOptionsPost map[string]string
				newKernelOptionsPost, err = cmd.Flags().GetStringToString("kernel-options-post")
				if err != nil {
					return
				}
				newOptionsPost := convertMapStringToMapInterface(newKernelOptionsPost)
				if err = mergeJSONObjectFlag(cmd, "kernel-options-post-json", newOptionsPost); err != nil {
					return
				}
				if inPlace {
					err = Client.ModifyItemInPlace(
						"distro",
						distro.Name,
						"kernel_options_post",
						newOptionsPost,
					)
					if err != nil {
						return
					}
				} else {
					distro.KernelOptionsPost.IsInherited = false
					distro.KernelOptionsPost.Data = newOptionsPost
				}
			}
		case "os-version":
			var distroNewOsVersion string
			distroNewOsVersion, err = cmd.Flags().GetString("os-version")
			if err != nil {
				return
			}
			distro.OSVersion = distroNewOsVersion
		case "owners":
			fallthrough
		case "owners-inherit":
			var distroNewOwners []string
			distroNewOwners, err = cmd.Flags().GetStringSlice("owners")
			if err != nil {
				return
			}
			if cmd.Flags().Lookup("owners-inherit").Changed {
				distro.Owners.Data = []string{}
				distro.Owners.IsInherited, err = cmd.Flags().GetBool("owners-inherit")
				if err != nil {
					return
				}
			} else {
				distro.Owners.IsInherited = false
				distro.Owners.Data = distroNewOwners
			}
		case "redhat-management-key":
			var distroNewRedhatManagementKey string
			distroNewRedhatManagementKey, err = cmd.Flags().GetString("redhat-management-key")
			if err != nil {
				return
			}
			distro.RedhatManagementKey = distroNewRedhatManagementKey
		case "source-tree-path":
			var distroNewSourceTreePath string
			distroNewSourceTreePath, err = cmd.Flags().GetString("source-tree-path")
			if err != nil {
				return
			}
			distro.SourceTreePath = distroNewSourceTreePath
		case "template-files":
			fallthrough
		case "template-files-json":
			var newTemplateFiles map[string]string
			newTemplateFiles, err = cmd.Flags().GetStringToString("template-files")
			if err != nil {
				return
			}
			if err = mergeJSONStringMapFlag(cmd, "template-files-json", newTemplateFiles); err != nil {
				return
			}
			if inPlace {
				err = Client.ModifyItemInPlace(
					"distro",
					distro.Name,
					"template_files",
					convertMapStringToMapInterface(newTemplateFiles),
				)
				if err != nil {
					return
				}
			} else {
				distro.TemplateFiles = newTemplateFiles
			}
		}
	})
	if inPlace {
		// Update distro in case we did modify the distro
		distro.Meta.IsDirty = true
	}
	// Don't blindly return nil because maybe one of the flags had an issue retrieving an argument.
	return err
}

// NewDistroCmd builds a new command that represents the distro action
func NewDistroCmd() (*cobra.Command, error) {
	distroCmd := &cobra.Command{
		Use:   "distro",
		Short: "Distribution management",
		Long: `Let you manage distributions.
See https://cobbler.readthedocs.io/en/latest/cobbler.html#cobbler-distro for more information.`,
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}
	distroAddCmd, err := NewDistroAddCmd()
	if err != nil {
		return nil, err
	}
	distroCmd.AddCommand(distroAddCmd)
	distroCopyCmd, err := NewDistroCopyCmd()
	if err != nil {
		return nil, err
	}
	distroCmd.AddCommand(distroCopyCmd)
	distroEditCmd, err := NewDistroEditCmd()
	if err != nil {
		return nil, err
	}
	distroCmd.AddCommand(distroEditCmd)
	distroFindCmd, err := NewDistroFindCmd()
	if err != nil {
		return nil, err
	}
	distroCmd.AddCommand(distroFindCmd)
	distroListCmd, err := NewDistroListCmd()
	if err != nil {
		return nil, err
	}
	distroCmd.AddCommand(distroListCmd)
	distroRemoveCmd, err := NewDistroRemoveCmd()
	if err != nil {
		return nil, err
	}
	distroCmd.AddCommand(distroRemoveCmd)
	distroRenameCmd, err := NewDistroRenameCmd()
	if err != nil {
		return nil, err
	}
	distroCmd.AddCommand(distroRenameCmd)
	distroReportCmd, err := NewDistroReportCmd()
	if err != nil {
		return nil, err
	}
	distroCmd.AddCommand(distroReportCmd)
	distroCmd.AddCommand(NewDistroExportCmd())
	return distroCmd, nil
}

func NewDistroAddCmd() (*cobra.Command, error) {
	distroAddCmd := &cobra.Command{
		Use:   "add",
		Short: "add distribution",
		Long:  `Adds a distribution.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}
			newDistro := cobbler.NewDistro()

			// internal fields (ctime, mtime, depth, uid, source-repos, tree-build-time) cannot be modified
			newDistro.Name, err = cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			// Update distro in-memory
			err = updateDistroFromFlags(cmd, &newDistro)
			if err != nil {
				return err
			}
			// Now create the distro via XML-RPC
			var distro *cobbler.Distro
			err = withTransaction(func() error {
				var txErr error
				distro, txErr = Client.CreateDistro(newDistro)
				return txErr
			})
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Distro %s created\n", distro.Name)
			return nil
		},
	}
	addCommonArgs(distroAddCmd)
	addStringFlags(distroAddCmd, distroStringFlagMetadata)
	addStringSliceFlags(distroAddCmd, distroStringSliceFlagMetadata)
	addMapFlags(distroAddCmd, distroMapFlagMetadata)
	// Required Flags
	err := distroAddCmd.MarkFlagRequired("name")
	if err != nil {
		return nil, err
	}
	return distroAddCmd, nil
}

func NewDistroCopyCmd() (*cobra.Command, error) {
	distroCopyCmd := &cobra.Command{
		Use:   "copy",
		Short: "copy distribution",
		Long:  `Copies a distribution.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}
			dname, err := cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			duid, err := cmd.Flags().GetString("uid")
			if err != nil {
				return err
			}
			distroNewName, err := cmd.Flags().GetString("newname")
			if err != nil {
				return err
			}

			dhandle, err := resolveUID(&Client, "distro", dname, duid)
			if err != nil {
				return err
			}
			return withTransaction(func() error {
				if err := Client.CopyDistro(dhandle, distroNewName); err != nil {
					return err
				}
				newDistroHandle, err := Client.GetDistroHandle(distroNewName)
				if err != nil {
					return err
				}
				newDistro, err := Client.GetDistro(newDistroHandle, false, false)
				if err != nil {
					return err
				}
				// Update distro in-memory
				if err := updateDistroFromFlags(cmd, newDistro); err != nil {
					return err
				}
				// Update the distro via XML-RPC
				return Client.UpdateDistro(newDistro)
			})
		},
	}
	addCommonArgs(distroCopyCmd)
	addStringFlags(distroCopyCmd, distroStringFlagMetadata)
	addStringSliceFlags(distroCopyCmd, distroStringSliceFlagMetadata)
	addMapFlags(distroCopyCmd, distroMapFlagMetadata)
	distroCopyCmd.Flags().String("newname", "", "the new distro name")
	distroCopyCmd.Flags().Bool("in-place", false, "edit items in kopts or autoinstall without clearing the other items")
	addUIDFlag(distroCopyCmd, "distro")
	return distroCopyCmd, nil
}

func NewDistroEditCmd() (*cobra.Command, error) {
	distroEditCmd := &cobra.Command{
		Use:   "edit",
		Short: "edit distribution",
		Long:  `Edits a distribution.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			// find distro through its name/uid
			dname, err := cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			duid, err := cmd.Flags().GetString("uid")
			if err != nil {
				return err
			}
			resolvedUID, err := resolveUID(&Client, "distro", dname, duid)
			if err != nil {
				return err
			}
			// Get distro from the API
			updateDistro, err := Client.GetDistro(resolvedUID, false, false)
			if err != nil {
				return err
			}
			// Update distro in-memory
			err = updateDistroFromFlags(cmd, updateDistro)
			if err != nil {
				return err
			}
			if updateDistro.Meta.IsDirty {
				updateDistro, err = Client.GetDistro(
					updateDistro.Uid,
					updateDistro.Meta.IsFlattened,
					updateDistro.Meta.IsResolved,
				)
				if err != nil {
					return err
				}
			}
			// Now update distro via XML-RPC
			return withTransaction(func() error {
				return Client.UpdateDistro(updateDistro)
			})
		},
	}
	addCommonArgs(distroEditCmd)
	addStringFlags(distroEditCmd, distroStringFlagMetadata)
	addStringSliceFlags(distroEditCmd, distroStringSliceFlagMetadata)
	addMapFlags(distroEditCmd, distroMapFlagMetadata)
	distroEditCmd.Flags().Bool("in-place", false, "edit items in kopts or autoinstall without clearing the other items")
	addUIDFlag(distroEditCmd, "distro")
	return distroEditCmd, nil
}

func NewDistroFindCmd() (*cobra.Command, error) {
	distroFindCmd := &cobra.Command{
		Use:   "find",
		Short: "find distribution",
		Long:  `Finds a given distribution.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}
			return FindItemNames(cmd, args, "distro")
		},
	}
	addCommonArgs(distroFindCmd)
	addStringFlags(distroFindCmd, distroStringFlagMetadata)
	addStringSliceFlags(distroFindCmd, distroStringSliceFlagMetadata)
	addMapFlags(distroFindCmd, distroMapFlagMetadata)
	addStringFlags(distroFindCmd, findStringFlagMetadata)
	addIntFlags(distroFindCmd, findIntFlagMetadata)
	addFloatFlags(distroFindCmd, findFloatFlagMetadata)
	distroFindCmd.Flags().String("source-repos", "", "source repositories")
	distroFindCmd.Flags().String("tree-build-time", "", "tree build time")
	addPaginationFlags(distroFindCmd)
	return distroFindCmd, nil
}

func NewDistroListCmd() (*cobra.Command, error) {
	distroListCmd := &cobra.Command{
		Use:   "list",
		Short: "list all distributions",
		Long:  `Lists all available distributions.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}
			distroNames, err := Client.ListDistroNames()
			if err != nil {
				return err
			}
			return listItems(cmd, "distros", distroNames)
		},
	}
	addFormatFlag(distroListCmd)
	return distroListCmd, nil
}

func NewDistroRemoveCmd() (*cobra.Command, error) {
	distroRemoveCmd := &cobra.Command{
		Use:   "remove",
		Short: "remove distribution",
		Long:  `Removes a given distribution.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			dname, err := cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			duid, err := cmd.Flags().GetString("uid")
			if err != nil {
				return err
			}
			recursiveDelete, err := cmd.Flags().GetBool("recursive")
			if err != nil {
				return err
			}
			resolvedUID, err := resolveUID(&Client, "distro", dname, duid)
			if err != nil {
				return err
			}
			return withTransaction(func() error {
				return Client.DeleteDistroRecursive(resolvedUID, recursiveDelete)
			})
		},
	}
	distroRemoveCmd.Flags().String("name", "", "the distro name")
	distroRemoveCmd.Flags().Bool("recursive", false, "also delete child objects")
	addUIDFlag(distroRemoveCmd, "distro")
	return distroRemoveCmd, nil
}

func NewDistroRenameCmd() (*cobra.Command, error) {
	distroRenameCmd := &cobra.Command{
		Use:   "rename",
		Short: "rename distribution",
		Long:  `Renames a given distribution.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			// Get the name/uid and newname flags
			distroName, err := cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			distroUID, err := cmd.Flags().GetString("uid")
			if err != nil {
				return err
			}
			distroNewName, err := cmd.Flags().GetString("newname")
			if err != nil {
				return err
			}

			// Get the distro API handle
			distroHandle, err := resolveUID(&Client, "distro", distroName, distroUID)
			if err != nil {
				return err
			}
			return withTransaction(func() error {
				// Perform the rename operation server-side
				if err := Client.RenameDistro(distroHandle, distroNewName); err != nil {
					return err
				}
				// Retrieve the renamed distro from the API
				newDistroHandle, err := Client.GetDistroHandle(distroNewName)
				if err != nil {
					return err
				}
				newDistro, err := Client.GetDistro(newDistroHandle, false, false)
				if err != nil {
					return err
				}
				// Now edit the distro in-memory
				if err := updateDistroFromFlags(cmd, newDistro); err != nil {
					return err
				}
				// Now update the distro via XML-RPC
				return Client.UpdateDistro(newDistro)
			})
		},
	}
	addCommonArgs(distroRenameCmd)
	addStringFlags(distroRenameCmd, distroStringFlagMetadata)
	addStringSliceFlags(distroRenameCmd, distroStringSliceFlagMetadata)
	addMapFlags(distroRenameCmd, distroMapFlagMetadata)
	distroRenameCmd.Flags().String("newname", "", "the new distro name")
	distroRenameCmd.Flags().
		Bool("in-place", false, "edit items in kopts or autoinstall without clearing the other items")
	addUIDFlag(distroRenameCmd, "distro")
	return distroRenameCmd, nil
}

func reportDistros(cmd *cobra.Command, distros []*cobbler.Distro) error {
	for _, distro := range distros {
		printStructured(cmd, distro)
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "")
	}
	return nil
}

func NewDistroReportCmd() (*cobra.Command, error) {
	distroReportCmd := &cobra.Command{
		Use:   "report",
		Short: "list all distributions in detail",
		Long:  `Shows detailed information about all distributions.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			name, err := cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			uid, err := cmd.Flags().GetString("uid")
			if err != nil {
				return err
			}
			var distros []*cobbler.Distro
			if name == "" && uid == "" {
				distros, err = Client.GetDistros()
				if err != nil {
					return err
				}
			} else {
				resolvedUID, err := resolveUID(&Client, "distro", name, uid)
				if err != nil {
					return err
				}
				distro, err := Client.GetDistro(resolvedUID, false, false)
				if err != nil {
					return err
				}
				distros = []*cobbler.Distro{distro}
			}
			return reportDistros(cmd, distros)
		},
	}
	distroReportCmd.Flags().String("name", "", "the distro name")
	addUIDFlag(distroReportCmd, "distro")
	return distroReportCmd, nil
}

func NewDistroExportCmd() *cobra.Command {
	distroExportCmd := &cobra.Command{
		Use:   "export",
		Short: "export distributions",
		Long:  `Export distributions.`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			formatOption, err := cmd.Flags().GetString("format")
			if err != nil {
				return err
			}
			if formatOption != "json" && formatOption != "yaml" {
				return fmt.Errorf("format must be json or yaml")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			name, err := cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			uid, err := cmd.Flags().GetString("uid")
			if err != nil {
				return err
			}
			formatOption, err := cmd.Flags().GetString("format")
			if err != nil {
				return err
			}

			var distros []*cobbler.Distro
			if name == "" && uid == "" {
				distros, err = Client.GetDistros()
				if err != nil {
					return err
				}
			} else {
				resolvedUID, err := resolveUID(&Client, "distro", name, uid)
				if err != nil {
					return err
				}
				distro, err := Client.GetDistro(resolvedUID, false, false)
				if err != nil {
					return err
				}
				distros = []*cobbler.Distro{distro}
			}

			for _, distro := range distros {
				if formatOption == "json" {
					jsonDocument, err := json.Marshal(distro)
					if err != nil {
						return err
					}
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(jsonDocument))
				}
				if formatOption == "yaml" {
					yamlDocument, err := yaml.Marshal(distro)
					if err != nil {
						return err
					}
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), "---")
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(yamlDocument))
				}
			}
			return nil
		},
	}
	distroExportCmd.Flags().String("name", "", "the distro name")
	distroExportCmd.Flags().
		String(
			exportStringMetadata["format"].Name,
			exportStringMetadata["format"].DefaultValue,
			exportStringMetadata["format"].Usage,
		)
	addUIDFlag(distroExportCmd, "distro")
	return distroExportCmd
}
