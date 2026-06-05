// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Cisco Systems, Inc. and their affiliates

package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/brightpuddle/nxos-collector/pkg/config"
	"github.com/brightpuddle/nxos-collector/pkg/discovery"
	"github.com/brightpuddle/nxos-collector/pkg/log"
)

var (
	discoverMaxHops int
	discoverDryRun  bool
)

var discoverCmd = &cobra.Command{
	Use:   "discover",
	Short: "Discover NXOS devices via CDP/LLDP from a seed device",
	Long: `discover connects to the first device in devices.yaml (seed) and walks
the network via CDP and LLDP neighbor advertisements, probing each neighbor to
determine if it is an NXOS device. Discovered devices are written back to
devices.yaml unless --dry-run is specified.`,
	RunE: runDiscover,
}

func init() {
	discoverCmd.Flags().IntVar(&discoverMaxHops, "max-hops", 10, "maximum BFS hops from seed")
	discoverCmd.Flags().BoolVar(&discoverDryRun, "dry-run", false, "print discovered devices without writing to devices.yaml")
}

func runDiscover(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(cfgFile)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if len(cfg.Devices) == 0 {
		return fmt.Errorf("no devices in %s; add a seed device first", cfgFile)
	}

	seed := cfg.Devices[0].Resolved(cfg.Global)
	log.Info().Str("host", seed.Host).Msg("Starting discovery from seed")

	d := discovery.New(cfg.Global, discoverMaxHops)
	d.Walk(seed)

	log.Info().Int("discovered", len(d.Devices)).Msg("Discovery complete")

	if discoverDryRun {
		for _, dev := range d.Devices {
			fmt.Printf("  %s (%s)\n", dev.Name, dev.Host)
		}
		return nil
	}

	// Merge discovered devices (dedup by host).
	existing := make(map[string]bool)
	for _, dev := range cfg.Devices {
		existing[dev.Host] = true
	}
	added := 0
	for _, dev := range d.Devices {
		if !existing[dev.Host] {
			cfg.Devices = append(cfg.Devices, dev)
			existing[dev.Host] = true
			added++
		}
	}

	if err := cfg.Save(cfgFile); err != nil {
		return fmt.Errorf("save config: %w", err)
	}
	log.Info().Int("added", added).Str("file", cfgFile).Msg("Updated devices file")
	return nil
}
