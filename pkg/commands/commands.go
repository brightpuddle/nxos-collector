// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Cisco Systems, Inc. and their affiliates

// Package commands provides the embedded list of NXOS show commands to collect.
package commands

import (
	_ "embed"

	"gopkg.in/yaml.v3"
)

//go:embed commands.yaml
var commandsYAML []byte

// Command represents a single show command entry.
type Command struct {
	Name    string `yaml:"name"`
	Command string `yaml:"command"`
}

// List returns the canonical list of NXOS show commands.
func List() ([]Command, error) {
	var cmds []Command
	if err := yaml.Unmarshal(commandsYAML, &cmds); err != nil {
		return nil, err
	}
	return cmds, nil
}
