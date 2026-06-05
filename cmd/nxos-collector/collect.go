// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Cisco Systems, Inc. and their affiliates

package main

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"

	"github.com/brightpuddle/nxos-collector/pkg/archive"
	"github.com/brightpuddle/nxos-collector/pkg/commands"
	"github.com/brightpuddle/nxos-collector/pkg/config"
	"github.com/brightpuddle/nxos-collector/pkg/log"
	nxosssh "github.com/brightpuddle/nxos-collector/pkg/ssh"
)

var (
	collectDevice  string
	collectCommand string
)

var collectCmd = &cobra.Command{
	Use:   "collect",
	Short: "Collect show command data from NXOS devices",
	Long: `collect connects to each device in devices.yaml via SSH and runs the
canonical list of NXOS show commands, saving the output as JSON in a zip file.`,
	RunE: runCollect,
}

func init() {
	collectCmd.Flags().StringVar(&collectDevice, "device", "", "collect from a single device by name or IP")
	collectCmd.Flags().StringVar(&collectCommand, "command", "", "run a single command only (for debugging)")
}

// DeviceResult is the JSON structure written per device.
type DeviceResult struct {
	Device   DeviceMeta        `json:"device"`
	Commands map[string]string `json:"commands"`
}

// DeviceMeta holds device identity metadata.
type DeviceMeta struct {
	Name        string `json:"name"`
	Host        string `json:"host"`
	CollectedAt string `json:"collected_at"`
}

func runCollect(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(cfgFile)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	cmds, err := commands.List()
	if err != nil {
		return fmt.Errorf("load commands: %w", err)
	}
	if collectCommand != "" {
		cmds = []commands.Command{{Name: "debug", Command: collectCommand}}
	}

	arc, err := archive.New(output)
	if err != nil {
		return fmt.Errorf("create archive %s: %w", output, err)
	}
	defer arc.Close()

	sem := make(chan struct{}, cfg.Global.Concurrency)
	var g errgroup.Group
	var mu sync.Mutex
	var failed []string

	for _, dev := range cfg.Devices {
		dev := dev.Resolved(cfg.Global)
		if collectDevice != "" && dev.Name != collectDevice && dev.Host != collectDevice {
			continue
		}
		sem <- struct{}{}
		g.Go(func() error {
			defer func() { <-sem }()
			if err := collectOneDevice(dev, cfg.Global, cmds, arc); err != nil {
				log.Error().Str("device", dev.Name).Err(err).Msg("Collection failed")
				mu.Lock()
				failed = append(failed, dev.Name)
				mu.Unlock()
			}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return err
	}

	log.Info().Str("output", output).Msg("Collection complete")
	if len(failed) > 0 {
		log.Warn().Strs("failed", failed).Msg("Some devices failed")
	}
	if !cfg.Global.Confirm {
		fmt.Println("Press Enter to exit.")
		fmt.Scanln()
	}
	return nil
}

func collectOneDevice(dev config.Device, global config.GlobalConfig, cmds []commands.Command, arc archive.Writer) error {
	logger := log.WithDevice(dev.Name)
	logger.Info().Str("host", dev.Host).Msg("Connecting")

	timeout := time.Duration(dev.GetTimeout(global)) * time.Second
	client := &nxosssh.Client{
		Host:     dev.Host,
		Username: dev.Username,
		Password: dev.Password,
		Timeout:  timeout,
	}
	if err := client.Connect(); err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer client.Close()

	result := DeviceResult{
		Device: DeviceMeta{
			Name:        dev.Name,
			Host:        dev.Host,
			CollectedAt: time.Now().UTC().Format(time.RFC3339),
		},
		Commands: make(map[string]string),
	}

	for _, cmd := range cmds {
		logger.Debug().Str("command", cmd.Command).Msg("Running")
		out, err := client.Run(cmd.Command)
		if err != nil {
			logger.Warn().Str("command", cmd.Command).Err(err).Msg("Command failed")
			continue
		}
		result.Commands[cmd.Name] = out
	}

	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal result: %w", err)
	}
	return arc.Add(dev.Name+".json", data)
}
