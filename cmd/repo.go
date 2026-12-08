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

func updateRepoFromFlags(cmd *cobra.Command, repo *cobbler.Repo) error {
	// This object doesn't have the in-place flag
	var err error
	cmd.Flags().Visit(func(flag *pflag.Flag) {
		if err != nil {
			// If one of the previous flags has had an error just directly return.
			return
		}
		switch flag.Name {
		case "comment":
			var repoNewComment string
			repoNewComment, err = cmd.Flags().GetString("comment")
			if err != nil {
				return
			}
			repo.Comment = repoNewComment
		case "parent":
			var repoNewParent string
			repoNewParent, err = cmd.Flags().GetString("parent")
			if err != nil {
				return
			}
			repo.Parent = repoNewParent
		case "arch":
			var repoNewArch string
			repoNewArch, err = cmd.Flags().GetString("arch")
			if err != nil {
				return
			}
			repo.Arch = repoNewArch
		case "breed":
			var repoNewBreed string
			repoNewBreed, err = cmd.Flags().GetString("breed")
			if err != nil {
				return
			}
			repo.Breed = repoNewBreed
		case "owners":
			fallthrough
		case "owners-inherit":
			if cmd.Flags().Lookup("owners-inherit").Changed {
				repo.Owners.Data = []string{}
				repo.Owners.IsInherited, err = cmd.Flags().GetBool("owners-inherit")
				if err != nil {
					return
				}
			} else {
				var repoNewOwners []string
				repoNewOwners, err = cmd.Flags().GetStringSlice("owners")
				if err != nil {
					return
				}
				repo.Owners.IsInherited = false
				repo.Owners.Data = repoNewOwners
			}
		case "apt-components":
			var repoNewAptComponents []string
			repoNewAptComponents, err = cmd.Flags().GetStringSlice("apt-components")
			if err != nil {
				return
			}
			repo.Apt.Components = repoNewAptComponents
		case "apt-dists":
			var repoNewAptDists []string
			repoNewAptDists, err = cmd.Flags().GetStringSlice("apt-dists")
			if err != nil {
				return
			}
			repo.Apt.Dists = repoNewAptDists
		case "createrepo-flags":
			fallthrough
		case "createrepo-flags-inherit":
			if cmd.Flags().Lookup("createrepo-flags-inherit").Changed {
				repo.CreateRepoFlags.Data = ""
				repo.CreateRepoFlags.IsInherited, err = cmd.Flags().GetBool("createrepo-flags-inherit")
				if err != nil {
					return
				}
			} else {
				var repoNewCreatrepoFlags string
				repoNewCreatrepoFlags, err = cmd.Flags().GetString("createrepo-flags")
				if err != nil {
					return
				}
				repo.CreateRepoFlags.IsInherited = false
				repo.CreateRepoFlags.Data = repoNewCreatrepoFlags
			}
		case "environment":
			var repoNewEnvironment map[string]string
			repoNewEnvironment, err = cmd.Flags().GetStringToString("environment")
			if err != nil {
				return
			}
			repo.Environment = repoNewEnvironment
		case "keep-updated":
			var repoNewKeepUpdated bool
			repoNewKeepUpdated, err = cmd.Flags().GetBool("keep-updated")
			if err != nil {
				return
			}
			repo.KeepUpdated = repoNewKeepUpdated
		case "mirror":
			var repoNewMirror string
			repoNewMirror, err = cmd.Flags().GetString("mirror")
			if err != nil {
				return
			}
			repo.Mirror = repoNewMirror
		case "mirror-locally":
			var repoNewMirrorLocally bool
			repoNewMirrorLocally, err = cmd.Flags().GetBool("mirror-locally")
			if err != nil {
				return
			}
			repo.MirrorLocally = repoNewMirrorLocally
		case "mirror-type":
			var repoNewMirrorType string
			repoNewMirrorType, err = cmd.Flags().GetString("mirror-type")
			if err != nil {
				return
			}
			repo.MirrorType = repoNewMirrorType
		case "priority":
			var repoNewPriority int
			repoNewPriority, err = cmd.Flags().GetInt("priority")
			if err != nil {
				return
			}
			repo.Priority = repoNewPriority
		case "proxy":
			fallthrough
		case "proxy-inherit":
			if cmd.Flags().Lookup("proxy-inherit").Changed {
				repo.Proxy.Data = ""
				repo.Proxy.IsInherited, err = cmd.Flags().GetBool("proxy-inherit")
				if err != nil {
					return
				}
			} else {
				var repoNewProxy string
				repoNewProxy, err = cmd.Flags().GetString("proxy")
				if err != nil {
					return
				}
				repo.Proxy.IsInherited = false
				repo.Proxy.Data = repoNewProxy
			}
		case "rpm-list":
			var repoNewRpmList []string
			repoNewRpmList, err = cmd.Flags().GetStringSlice("rpm-list")
			if err != nil {
				return
			}
			repo.RpmList = repoNewRpmList
		case "yumopts":
			var repoNewYumOpts map[string]string
			repoNewYumOpts, err = cmd.Flags().GetStringToString("yumopts")
			if err != nil {
				return
			}
			repo.YumOpts = repoNewYumOpts
		case "rsyncopts":
			var repoNewRsyncOpts map[string]string
			repoNewRsyncOpts, err = cmd.Flags().GetStringToString("rsyncopts")
			if err != nil {
				return
			}
			repo.RsyncOpts = repoNewRsyncOpts
		}
	})
	return err
}

// NewRepoCmd builds a new command that represents the repo action
func NewRepoCmd() (*cobra.Command, error) {
	repoCmd := &cobra.Command{
		Use:   "repo",
		Short: "Repository management",
		Long: `Let you manage repositories.
See https://cobbler.readthedocs.io/en/latest/cobbler.html#cobbler-repo for more information.`,
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}
	repoCmd.AddCommand(NewRepoAddCmd())
	repoCmd.AddCommand(NewRepoAutoAddCmd())
	repoCmd.AddCommand(NewRepoCopyCmd())
	repoCmd.AddCommand(NewRepoEditCmd())
	repoCmd.AddCommand(NewRepoFindCmd())
	repoCmd.AddCommand(NewRepoListCmd())
	repoCmd.AddCommand(NewRepoRemoveCmd())
	repoCmd.AddCommand(NewRepoRenameCmd())
	repoCmd.AddCommand(NewRepoReportCmd())
	repoCmd.AddCommand(NewRepoExportCmd())
	return repoCmd, nil
}

func NewRepoAddCmd() *cobra.Command {
	repoAddCmd := &cobra.Command{
		Use:   "add",
		Short: "add repository",
		Long:  `Adds a repository.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			newRepo := cobbler.NewRepo()

			// internal fields (ctime, mtime, depth, uid, tree-build-time) cannot be modified
			newRepo.Name, err = cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			// Update repo in-memory
			err = updateRepoFromFlags(cmd, &newRepo)
			if err != nil {
				return err
			}
			// Now create via XML-RPC
			var repo *cobbler.Repo
			err = withTransaction(func() error {
				var txErr error
				repo, txErr = Client.CreateRepo(newRepo)
				return txErr
			})
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Repo %s created\n", repo.Name)
			return nil
		},
	}
	addCommonArgs(repoAddCmd)
	addStringFlags(repoAddCmd, repoStringFlagMetadata)
	addBoolFlags(repoAddCmd, repoBoolFlagMetadata)
	addIntFlags(repoAddCmd, repoIntFlagMetadata)
	addStringSliceFlags(repoAddCmd, repoStringSliceFlagMetadata)
	addMapFlags(repoAddCmd, repoMapFlagMetadata)
	return repoAddCmd
}

func NewRepoAutoAddCmd() *cobra.Command {
	repoAutoAddCmd := &cobra.Command{
		Use:   "autoadd",
		Short: "add repository automatically",
		Long:  `Automatically adds a repository.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			_, err = Client.AutoAddRepos()
			return err
		},
	}
	return repoAutoAddCmd
}

func NewRepoCopyCmd() *cobra.Command {
	repoCopyCmd := &cobra.Command{
		Use:   "copy",
		Short: "copy repository",
		Long:  `Copies a repository.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			repoName, err := cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			repoUID, err := cmd.Flags().GetString("uid")
			if err != nil {
				return err
			}
			repoNewName, err := cmd.Flags().GetString("newname")
			if err != nil {
				return err
			}

			repoHandle, err := resolveUID(&Client, "repo", repoName, repoUID)
			if err != nil {
				return err
			}
			return withTransaction(func() error {
				if err := Client.CopyRepo(repoHandle, repoNewName); err != nil {
					return err
				}
				copiedRepoHandle, err := Client.GetRepoHandle(repoNewName)
				if err != nil {
					return err
				}
				copiedRepo, err := Client.GetRepo(copiedRepoHandle, false, false)
				if err != nil {
					return err
				}
				if err := updateRepoFromFlags(cmd, copiedRepo); err != nil {
					return err
				}
				return Client.UpdateRepo(copiedRepo)
			})
		},
	}
	addCommonArgs(repoCopyCmd)
	addStringFlags(repoCopyCmd, repoStringFlagMetadata)
	addBoolFlags(repoCopyCmd, repoBoolFlagMetadata)
	addIntFlags(repoCopyCmd, repoIntFlagMetadata)
	addStringSliceFlags(repoCopyCmd, repoStringSliceFlagMetadata)
	addMapFlags(repoCopyCmd, repoMapFlagMetadata)
	repoCopyCmd.Flags().String("newname", "", "the new repo name")
	repoCopyCmd.Flags().Bool("in-place", false, "edit items in kopts or autoinstall without clearing the other items")
	addUIDFlag(repoCopyCmd, "repo")
	return repoCopyCmd
}

func NewRepoEditCmd() *cobra.Command {
	repoEditCmd := &cobra.Command{
		Use:   "edit",
		Short: "edit repository",
		Long:  `Edits a repository.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			// find repo through its name/uid
			rname, err := cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			ruid, err := cmd.Flags().GetString("uid")
			if err != nil {
				return err
			}
			resolvedUID, err := resolveUID(&Client, "repo", rname, ruid)
			if err != nil {
				return err
			}
			// Get repo from API
			updateRepo, err := Client.GetRepo(resolvedUID, false, false)
			if err != nil {
				return err
			}
			// Update repo in-memory
			err = updateRepoFromFlags(cmd, updateRepo)
			if err != nil {
				return err
			}
			// Update repo via XML-RPC
			return withTransaction(func() error {
				return Client.UpdateRepo(updateRepo)
			})
		},
	}
	addCommonArgs(repoEditCmd)
	addStringFlags(repoEditCmd, repoStringFlagMetadata)
	addBoolFlags(repoEditCmd, repoBoolFlagMetadata)
	addIntFlags(repoEditCmd, repoIntFlagMetadata)
	addStringSliceFlags(repoEditCmd, repoStringSliceFlagMetadata)
	addMapFlags(repoEditCmd, repoMapFlagMetadata)
	repoEditCmd.Flags().Bool("in-place", false, "edit items in kopts or autoinstall without clearing the other items")
	addUIDFlag(repoEditCmd, "repo")
	return repoEditCmd
}

func NewRepoFindCmd() *cobra.Command {
	repoFindCmd := &cobra.Command{
		Use:   "find",
		Short: "find repository",
		Long:  `Finds a given repository.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			return FindItemNames(cmd, args, "repo")
		},
	}
	addCommonArgs(repoFindCmd)
	addStringFlags(repoFindCmd, repoStringFlagMetadata)
	addBoolFlags(repoFindCmd, repoBoolFlagMetadata)
	addIntFlags(repoFindCmd, repoIntFlagMetadata)
	addStringSliceFlags(repoFindCmd, repoStringSliceFlagMetadata)
	addMapFlags(repoFindCmd, repoMapFlagMetadata)
	addStringFlags(repoFindCmd, findStringFlagMetadata)
	addIntFlags(repoFindCmd, findIntFlagMetadata)
	addFloatFlags(repoFindCmd, findFloatFlagMetadata)
	addPaginationFlags(repoFindCmd)
	return repoFindCmd
}

func NewRepoListCmd() *cobra.Command {
	repoListCmd := &cobra.Command{
		Use:   "list",
		Short: "list all repositorys",
		Long:  `Lists all available repositories.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			repoNames, err := Client.ListRepoNames()
			if err != nil {
				return err
			}
			return listItems(cmd, "repos", repoNames)
		},
	}
	addFormatFlag(repoListCmd)
	return repoListCmd
}

func NewRepoRemoveCmd() *cobra.Command {
	repoRemoveCmd := &cobra.Command{
		Use:   "remove",
		Short: "remove repository",
		Long:  `Removes a given repository.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			return withTransaction(func() error {
				return RemoveItemRecursive(cmd, args, "repo")
			})
		},
	}
	repoRemoveCmd.Flags().String("name", "", "the repo name")
	repoRemoveCmd.Flags().Bool("recursive", false, "also delete child objects")
	addUIDFlag(repoRemoveCmd, "repo")
	return repoRemoveCmd
}

func NewRepoRenameCmd() *cobra.Command {
	repoRenameCmd := &cobra.Command{
		Use:   "rename",
		Short: "rename repository",
		Long:  `Renames a given repository.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := generateCobblerClient()
			if err != nil {
				return err
			}

			// Get special name/uid and newname flags
			repoName, err := cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			repoUID, err := cmd.Flags().GetString("uid")
			if err != nil {
				return err
			}
			repoNewName, err := cmd.Flags().GetString("newname")
			if err != nil {
				return err
			}
			// Get repo handle from the API
			repoHandle, err := resolveUID(&Client, "repo", repoName, repoUID)
			if err != nil {
				return err
			}
			return withTransaction(func() error {
				// Rename the repo server side
				if err := Client.RenameRepo(repoHandle, repoNewName); err != nil {
					return err
				}
				// Get the renamed repository from the API
				newRepositoryHandle, err := Client.GetRepoHandle(repoNewName)
				if err != nil {
					return err
				}
				newRepository, err := Client.GetRepo(newRepositoryHandle, false, false)
				if err != nil {
					return err
				}
				// Update the repo in-memory
				if err := updateRepoFromFlags(cmd, newRepository); err != nil {
					return err
				}
				// Update the repo via XML-RPC
				return Client.UpdateRepo(newRepository)
			})
		},
	}
	addCommonArgs(repoRenameCmd)
	addStringFlags(repoRenameCmd, repoStringFlagMetadata)
	addBoolFlags(repoRenameCmd, repoBoolFlagMetadata)
	addIntFlags(repoRenameCmd, repoIntFlagMetadata)
	addStringSliceFlags(repoRenameCmd, repoStringSliceFlagMetadata)
	addMapFlags(repoRenameCmd, repoMapFlagMetadata)
	repoRenameCmd.Flags().String("newname", "", "the new repo name")
	repoRenameCmd.Flags().Bool("in-place", false, "edit items in kopts or autoinstall without clearing the other items")
	addUIDFlag(repoRenameCmd, "repo")
	return repoRenameCmd
}

func reportRepos(cmd *cobra.Command, repos []*cobbler.Repo) error {
	for _, repo := range repos {
		printStructured(cmd, repo)
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "")
	}
	return nil
}

func NewRepoReportCmd() *cobra.Command {
	repoReportCmd := &cobra.Command{
		Use:   "report",
		Short: "list all repositorys in detail",
		Long:  `Shows detailed information about all repositories.`,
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
			var repos []*cobbler.Repo
			if name == "" && uid == "" {
				repos, err = Client.GetRepos()
				if err != nil {
					return err
				}
			} else {
				resolvedUID, err := resolveUID(&Client, "repo", name, uid)
				if err != nil {
					return err
				}
				repo, err := Client.GetRepo(resolvedUID, false, false)
				if err != nil {
					return err
				}
				repos = []*cobbler.Repo{repo}
			}
			return reportRepos(cmd, repos)
		},
	}
	repoReportCmd.Flags().String("name", "", "the repo name")
	addUIDFlag(repoReportCmd, "repo")
	return repoReportCmd
}

func NewRepoExportCmd() *cobra.Command {
	repoExportCmd := &cobra.Command{
		Use:   "export",
		Short: "export repositories",
		Long:  `Export repositories.`,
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

			var repos []*cobbler.Repo
			if name == "" && uid == "" {
				repos, err = Client.GetRepos()
				if err != nil {
					return err
				}
			} else {
				resolvedUID, err := resolveUID(&Client, "repo", name, uid)
				if err != nil {
					return err
				}
				repo, err := Client.GetRepo(resolvedUID, false, false)
				if err != nil {
					return err
				}
				repos = []*cobbler.Repo{repo}
			}

			for _, repo := range repos {
				if formatOption == "json" {
					jsonDocument, err := json.Marshal(repo)
					if err != nil {
						return err
					}
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(jsonDocument))
				}
				if formatOption == "yaml" {
					yamlDocument, err := yaml.Marshal(repo)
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
	repoExportCmd.Flags().String("name", "", "the repository name")
	repoExportCmd.Flags().
		String(
			exportStringMetadata["format"].Name,
			exportStringMetadata["format"].DefaultValue,
			exportStringMetadata["format"].Usage,
		)
	addUIDFlag(repoExportCmd, "repo")
	return repoExportCmd
}
