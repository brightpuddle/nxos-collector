// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Cisco Systems, Inc. and their affiliates

// nxos-collector collects configuration and operational data from NXOS devices.
package main

import (
	"fmt"
	"os"

	"github.com/rs/zerolog"
	"github.com/spf13/cobra"

	"github.com/brightpuddle/nxos-collector/pkg/log"
)

var (
	cfgFile string
	verbose bool
	output  string
)

var rootCmd = &cobra.Command{
	Use:   "nxos-collector",
	Short: "Collect configuration and operational data from NXOS devices",
	Long: `nxos-collector connects to Cisco NXOS devices via SSH and collects
show command output, saving it as a zip file for analysis by Cisco Services.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if verbose {
			log.SetLevel(zerolog.DebugLevel)
		}
	},
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "devices.yaml", "path to devices.yaml")
	rootCmd.PersistentFlags().BoolVar(&verbose, "verbose", false, "enable debug logging")
	rootCmd.PersistentFlags().StringVar(&output, "output", "nxos-collection.zip", "output zip filename")

	rootCmd.AddCommand(discoverCmd)
	rootCmd.AddCommand(collectCmd)
}
