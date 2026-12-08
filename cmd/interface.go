// SPDX-License-Identifier: GPL-2.0-or-later
// SPDX-FileCopyrightText: Copyright SUSE LLC

package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	cobbler "github.com/cobbler/cobblerclient"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"
)

// parseNetworkInterfaceType converts the CLI string form of an interface type
// (na, bond, bond_slave, bridge, ...) to the typed enum used by cobblerclient.
func parseNetworkInterfaceType(s string) (cobbler.NetworkInterfaceType, error) {
	switch strings.ToLower(s) {
	case "", "na":
		return cobbler.NetworkInterfaceTypeNA, nil
	case "bond":
		return cobbler.NetworkInterfaceTypeBond, nil
	case "bond_slave":
		return cobbler.NetworkInterfaceTypeBondSlave, nil
	case "bridge":
		return cobbler.NetworkInterfaceTypeBridge, nil
	case "bridge_slave":
		return cobbler.NetworkInterfaceTypeBridgeSlave, nil
	case "bonded_bridge_slave":
		return cobbler.NetworkInterfaceTypeBondedBridgeSlave, nil
	case "infiniband":
		return cobbler.NetworkInterfaceTypeInfiniband, nil
	}
	return cobbler.NetworkInterfaceTypeNA, fmt.Errorf("unknown interface type %q", s)
}

// updateNetworkInterfaceFromFlags applies any --flags the user supplied on the
// command line to iface. Flag names mirror NetworkInterface field names with
// IPv4/IPv6/DNS prefixes used for the nested value objects.
func updateNetworkInterfaceFromFlags(cmd *cobra.Command, iface *cobbler.NetworkInterface) error {
	var err error
	cmd.Flags().Visit(func(flag *pflag.Flag) {
		if err != nil {
			return
		}
		switch flag.Name {
		// Top-level link-layer
		case "mac-address":
			iface.MacAddress, err = cmd.Flags().GetString("mac-address")
		case "interface-type":
			var v string
			v, err = cmd.Flags().GetString("interface-type")
			if err != nil {
				return
			}
			iface.InterfaceType, err = parseNetworkInterfaceType(v)
		case "interface-master":
			iface.InterfaceMaster, err = cmd.Flags().GetString("interface-master")
		case "bonding-opts":
			iface.BondingOpts, err = cmd.Flags().GetString("bonding-opts")
		case "bridge-opts":
			iface.BridgeOpts, err = cmd.Flags().GetString("bridge-opts")
		case "connected-mode":
			iface.ConnectedMode, err = cmd.Flags().GetBool("connected-mode")
		case "management":
			iface.Management, err = cmd.Flags().GetBool("management")
		case "static":
			iface.Static, err = cmd.Flags().GetBool("static")
		case "dhcp-tag":
			iface.DHCPTag, err = cmd.Flags().GetString("dhcp-tag")
		case "mtu":
			iface.MTU, err = cmd.Flags().GetString("mtu")
		case "virt-bridge":
			fallthrough
		case "virt-bridge-inherit":
			if cmd.Flags().Lookup("virt-bridge-inherit") != nil &&
				cmd.Flags().Lookup("virt-bridge-inherit").Changed {
				iface.VirtBridge.Data = ""
				iface.VirtBridge.IsInherited, err = cmd.Flags().GetBool("virt-bridge-inherit")
			} else {
				iface.VirtBridge.IsInherited = false
				iface.VirtBridge.Data, err = cmd.Flags().GetString("virt-bridge")
			}
		// IPv4
		case "ipv4-address":
			iface.IPv4.Address, err = cmd.Flags().GetString("ipv4-address")
		case "ipv4-netmask":
			iface.IPv4.Netmask, err = cmd.Flags().GetString("ipv4-netmask")
		case "ipv4-gateway":
			iface.IPv4.DefaultGateway, err = cmd.Flags().GetString("ipv4-gateway")
		case "ipv4-static-routes":
			iface.IPv4.StaticRoutes, err = cmd.Flags().GetStringSlice("ipv4-static-routes")
		// IPv6
		case "ipv6-address":
			iface.IPv6.Address, err = cmd.Flags().GetString("ipv6-address")
		case "ipv6-prefix":
			iface.IPv6.Prefix, err = cmd.Flags().GetString("ipv6-prefix")
		case "ipv6-secondaries":
			iface.IPv6.Secondaries, err = cmd.Flags().GetStringSlice("ipv6-secondaries")
		case "ipv6-mtu":
			iface.IPv6.MTU, err = cmd.Flags().GetString("ipv6-mtu")
		case "ipv6-static-routes":
			iface.IPv6.StaticRoutes, err = cmd.Flags().GetStringSlice("ipv6-static-routes")
		case "ipv6-default-gateway":
			iface.IPv6.DefaultGateway, err = cmd.Flags().GetString("ipv6-default-gateway")
		// DNS
		case "dns-name":
			iface.DNS.Name, err = cmd.Flags().GetString("dns-name")
		case "dns-cnames":
			iface.DNS.CNames, err = cmd.Flags().GetStringSlice("dns-cnames")
		}
	})
	return err
}

// addInterfaceFlagSet registers the full set of interface configuration flags
// onto a subcommand.
func addInterfaceFlagSet(cmd *cobra.Command) {
	addStringFlags(cmd, interfaceStringFlagMetadata)
	addBoolFlags(cmd, interfaceBoolFlagMetadata)
	addStringSliceFlags(cmd, interfaceStringSliceFlagMetadata)
}

// resolveSystemUid looks up the UID of a system, given either --system-uid or
// --system-name. Returns an error if neither is set.
func resolveSystemUid(cmd *cobra.Command) (string, error) {
	systemUid, err := cmd.Flags().GetString("system-uid")
	if err != nil {
		return "", err
	}
	if systemUid != "" {
		return systemUid, nil
	}
	systemName, err := cmd.Flags().GetString("system-name")
	if err != nil {
		return "", err
	}
	if systemName == "" {
		return "", fmt.Errorf("one of --system-name or --system-uid is required")
	}
	return Client.GetSystemHandle(systemName)
}

// NewInterfaceCommand builds the `cobbler interface` command and its subtree.
func NewInterfaceCommand() (*cobra.Command, error) {
	interfaceCmd := &cobra.Command{
		Use:   "interface",
		Short: "Manage network interfaces",
		Long:  `Manage network interfaces as first-class Cobbler 4.0.0 items.`,
	}
	interfaceCmd.AddCommand(NewInterfaceAddCommand())
	interfaceCmd.AddCommand(NewInterfaceCopyCommand())
	interfaceCmd.AddCommand(NewInterfaceEditCommand())
	interfaceCmd.AddCommand(NewInterfaceFindCommand())
	interfaceCmd.AddCommand(NewInterfaceListCommand())
	interfaceCmd.AddCommand(NewInterfaceRemoveCommand())
	interfaceCmd.AddCommand(NewInterfaceRenameCommand())
	interfaceCmd.AddCommand(NewInterfaceReportCommand())
	interfaceCmd.AddCommand(NewInterfaceExportCmd())
	return interfaceCmd, nil
}

func NewInterfaceAddCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add",
		Short: "add a network interface",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := generateCobblerClient(); err != nil {
				return err
			}
			name, err := cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			if name == "" {
				return fmt.Errorf("--name is required")
			}
			systemUid, err := resolveSystemUid(cmd)
			if err != nil {
				return err
			}
			iface := cobbler.NewNetworkInterface()
			iface.Name = name
			iface.SystemUid = systemUid
			if err := updateNetworkInterfaceFromFlags(cmd, &iface); err != nil {
				return err
			}
			var created *cobbler.NetworkInterface
			err = withTransaction(func() error {
				var txErr error
				created, txErr = Client.CreateNetworkInterface(systemUid, iface)
				return txErr
			})
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Network interface %s created\n", created.Name)
			return nil
		},
	}
	cmd.Flags().String("name", "", "the network interface name")
	cmd.Flags().String("system-name", "", "the parent system name (resolved to UID)")
	cmd.Flags().String("system-uid", "", "the parent system UID")
	addInterfaceFlagSet(cmd)
	return cmd
}

func NewInterfaceEditCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "edit",
		Short: "edit a network interface",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := generateCobblerClient(); err != nil {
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
			resolvedUID, err := resolveUID(&Client, "network_interface", name, uid)
			if err != nil {
				return err
			}
			iface, err := Client.GetNetworkInterface(resolvedUID, false, false)
			if err != nil {
				return err
			}
			if err := updateNetworkInterfaceFromFlags(cmd, iface); err != nil {
				return err
			}
			return withTransaction(func() error {
				return Client.UpdateNetworkInterface(iface)
			})
		},
	}
	cmd.Flags().String("name", "", "the network interface name")
	addInterfaceFlagSet(cmd)
	addUIDFlag(cmd, "network interface")
	return cmd
}

func NewInterfaceCopyCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "copy",
		Short: "copy a network interface",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := generateCobblerClient(); err != nil {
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
			newName, err := cmd.Flags().GetString("newname")
			if err != nil {
				return err
			}
			handle, err := resolveUID(&Client, "network_interface", name, uid)
			if err != nil {
				return err
			}
			return withTransaction(func() error {
				if err := Client.CopyNetworkInterface(handle, newName); err != nil {
					return err
				}
				// Clear identity-bound fields on the copy by default; users can
				// re-set them via --mac-address / --ipv4-address / --ipv6-address.
				newHandle, err := Client.GetNetworkInterfaceHandle(newName)
				if err != nil {
					return err
				}
				// Safe despite NetworkInterface names only being unique per-system:
				// within this transaction, get_item_handle checks pending items by
				// name first with no ambiguity check, before the collection-wide
				// lookup that would otherwise fail if newName collides elsewhere.
				fresh, err := Client.GetNetworkInterface(newHandle, false, false)
				if err != nil {
					return err
				}
				fresh.MacAddress = ""
				fresh.IPv4.Address = ""
				fresh.IPv6.Address = ""
				if err := updateNetworkInterfaceFromFlags(cmd, fresh); err != nil {
					return err
				}
				return Client.UpdateNetworkInterface(fresh)
			})
		},
	}
	cmd.Flags().String("name", "", "the network interface to copy")
	cmd.Flags().String("newname", "", "the new interface name")
	addInterfaceFlagSet(cmd)
	addUIDFlag(cmd, "network interface")
	return cmd
}

func NewInterfaceRenameCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rename",
		Short: "rename a network interface",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := generateCobblerClient(); err != nil {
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
			newName, err := cmd.Flags().GetString("newname")
			if err != nil {
				return err
			}
			handle, err := resolveUID(&Client, "network_interface", name, uid)
			if err != nil {
				return err
			}
			return withTransaction(func() error {
				return Client.RenameNetworkInterface(handle, newName)
			})
		},
	}
	cmd.Flags().String("name", "", "the network interface to rename")
	cmd.Flags().String("newname", "", "the new interface name")
	addUIDFlag(cmd, "network interface")
	return cmd
}

// NOTE: unlike every other item type's remove command, the network interface remove below
// is deliberately NOT wrapped in withTransaction. This is out of scope for this task (which
// only covers add/edit/copy/rename); see the task brief for NetworkInterface's add/edit/
// copy/rename cleanup for background on the now-fixed server-side crash this guarded against
// for mutating calls. Whether remove_item/delete is similarly safe under a transaction for a
// non-InheritableItem type like NetworkInterface was not verified here.
func NewInterfaceRemoveCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove",
		Short: "remove a network interface",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := generateCobblerClient(); err != nil {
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
			resolvedUID, err := resolveUID(&Client, "network_interface", name, uid)
			if err != nil {
				return err
			}
			return Client.DeleteNetworkInterface(resolvedUID)
		},
	}
	cmd.Flags().String("name", "", "the network interface to remove")
	addUIDFlag(cmd, "network interface")
	return cmd
}

func NewInterfaceFindCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "find",
		Short: "find network interfaces",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := generateCobblerClient(); err != nil {
				return err
			}
			return FindItemNames(cmd, args, "network_interface")
		},
	}
	addInterfaceFlagSet(cmd)
	cmd.Flags().String("name", "", "match by interface name")
	cmd.Flags().String("system-name", "", "filter by parent system name")
	cmd.Flags().String("system-uid", "", "filter by parent system UID")
	addPaginationFlags(cmd)
	return cmd
}

// interfaceNamesBySystem returns the names of all network interfaces grouped by the name of their parent system.
// The interface names of each system are sorted.
func interfaceNamesBySystem() (map[string][]string, error) {
	interfaces, err := Client.GetNetworkInterfaces()
	if err != nil {
		return nil, err
	}
	// iface.SystemName is never populated here: cobbler/items/network_interface.py's
	// system_name is a derived read-only property (computed on access from system_uid),
	// not a backed attribute, so BaseItem.to_dict() never includes it in the unresolved
	// get_network_interfaces response - confirmed via a raw XML-RPC call in every
	// flattened/resolved combination. Resolve each interface's real parent system name
	// client-side via system_uid instead, which is always present.
	systems, err := Client.GetSystems()
	if err != nil {
		return nil, err
	}
	systemNameByUid := make(map[string]string, len(systems))
	for _, system := range systems {
		systemNameByUid[system.Uid] = system.Name
	}
	grouped := make(map[string][]string)
	for _, iface := range interfaces {
		systemName, ok := systemNameByUid[iface.SystemUid]
		if !ok {
			systemName = iface.SystemUid
		}
		grouped[systemName] = append(grouped[systemName], iface.Name)
	}
	for _, ifaceNames := range grouped {
		sort.Strings(ifaceNames)
	}
	return grouped, nil
}

func NewInterfaceListCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "list network interfaces grouped by system",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := generateCobblerClient(); err != nil {
				return err
			}
			format, err := getListFormat(cmd)
			if err != nil {
				return err
			}
			grouped, err := interfaceNamesBySystem()
			if err != nil {
				return err
			}
			if format != formatPlain {
				return writeStructured(cmd, format, grouped)
			}
			listInterfaces(cmd, "", grouped)
			return nil
		},
	}
	addFormatFlag(cmd)
	return cmd
}

func NewInterfaceReportCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "report",
		Short: "show network interface details",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := generateCobblerClient(); err != nil {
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
			systemName, err := cmd.Flags().GetString("system-name")
			if err != nil {
				return err
			}

			// Network interface names are only unique per-system, not globally (the same
			// name, e.g. "eth0", can legitimately exist on multiple systems) - see ledger
			// entry 2.7. Filtering/disambiguating by system is done via system_uid, not the
			// server's "system_name" criterion: cobbler/items/network_interface.py's
			// system_name is a derived read-only property with no backing attribute, so
			// BaseItem.to_dict() never includes it (confirmed via a raw XML-RPC call in every
			// flattened/resolved combination) - find_network_interface's find_match() compares
			// against to_dict() data, so a "system_name" criterion never matches anything.
			var interfaces []*cobbler.NetworkInterface
			switch {
			case name != "" && uid == "" && systemName != "":
				systemUid, err := Client.GetSystemHandle(systemName)
				if err != nil {
					return err
				}
				matches, err := Client.FindNetworkInterface(map[string]interface{}{
					"name":       name,
					"system_uid": systemUid,
				}, false)
				if err != nil {
					return err
				}
				switch len(matches) {
				case 0:
					return fmt.Errorf("no network interface named %q found on system %q", name, systemName)
				case 1:
					interfaces = matches
				default:
					return fmt.Errorf("multiple network interfaces named %q found on system %q", name, systemName)
				}
			case name != "" || uid != "":
				resolvedUID, err := resolveUID(&Client, "network_interface", name, uid)
				if err != nil {
					if errors.Is(err, errItemAmbiguous) {
						return fmt.Errorf(
							"multiple interfaces named %q exist across different systems; pass --system-name to "+
								"disambiguate (or --uid)",
							name,
						)
					}
					return err
				}
				iface, err := Client.GetNetworkInterface(resolvedUID, false, false)
				if err != nil {
					return err
				}
				interfaces = []*cobbler.NetworkInterface{iface}
			case systemName != "":
				systemUid, err := Client.GetSystemHandle(systemName)
				if err != nil {
					return err
				}
				interfaces, err = Client.FindNetworkInterface(map[string]interface{}{
					"system_uid": systemUid,
				}, false)
				if err != nil {
					return err
				}
			default:
				interfaces, err = Client.GetNetworkInterfaces()
				if err != nil {
					return err
				}
			}
			for _, iface := range interfaces {
				printStructured(cmd, iface)
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "")
			}
			return nil
		},
	}
	cmd.Flags().String("name", "", "the network interface name")
	cmd.Flags().
		String("system-name", "", "filter by parent system name; disambiguates --name when the same interface "+
			"name exists on multiple systems")
	addUIDFlag(cmd, "network interface")
	return cmd
}

func NewInterfaceExportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "export",
		Short: "export network interfaces",
		PreRunE: func(cmd *cobra.Command, args []string) error {
			format, err := cmd.Flags().GetString("format")
			if err != nil {
				return err
			}
			if format != "json" && format != "yaml" {
				return fmt.Errorf("format must be json or yaml")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := generateCobblerClient(); err != nil {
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
			systemName, err := cmd.Flags().GetString("system-name")
			if err != nil {
				return err
			}
			format, err := cmd.Flags().GetString("format")
			if err != nil {
				return err
			}

			var interfaces []*cobbler.NetworkInterface
			switch {
			case name != "" || uid != "":
				resolvedUID, err := resolveUID(&Client, "network_interface", name, uid)
				if err != nil {
					return err
				}
				iface, err := Client.GetNetworkInterface(resolvedUID, false, false)
				if err != nil {
					return err
				}
				interfaces = []*cobbler.NetworkInterface{iface}
			case systemName != "":
				interfaces, err = Client.FindNetworkInterface(map[string]interface{}{
					"system_name": systemName,
				}, false)
				if err != nil {
					return err
				}
			default:
				interfaces, err = Client.GetNetworkInterfaces()
				if err != nil {
					return err
				}
			}

			for _, iface := range interfaces {
				switch format {
				case "json":
					out, err := json.Marshal(iface)
					if err != nil {
						return err
					}
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(out))
				case "yaml":
					out, err := yaml.Marshal(iface)
					if err != nil {
						return err
					}
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), "---")
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(out))
				}
			}
			return nil
		},
	}
	cmd.Flags().String("name", "", "the network interface name")
	cmd.Flags().String("system-name", "", "filter by parent system name")
	cmd.Flags().
		String(
			exportStringMetadata["format"].Name,
			exportStringMetadata["format"].DefaultValue,
			exportStringMetadata["format"].Usage,
		)
	addUIDFlag(cmd, "network interface")
	return cmd
}
