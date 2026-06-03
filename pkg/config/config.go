// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Cisco Systems, Inc. and their affiliates

// Package config handles YAML configuration loading and credential resolution.
package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"

	"golang.org/x/term"
	"gopkg.in/yaml.v3"
)

// GlobalConfig holds defaults applied to all devices.
type GlobalConfig struct {
	Username    string `yaml:"username"`
	Password    string `yaml:"password"`
	Timeout     int    `yaml:"timeout"`
	Concurrency int    `yaml:"concurrency"`
	Verbose     bool   `yaml:"verbose"`
	Confirm     bool   `yaml:"confirm"`
}

// Device holds per-device configuration.
type Device struct {
	Name     string `yaml:"name"`
	Host     string `yaml:"host"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Timeout  *int   `yaml:"timeout,omitempty"`
}

// Config is the root configuration structure.
type Config struct {
	Global  GlobalConfig `yaml:"global"`
	Devices []Device     `yaml:"devices"`
}

// Load reads, parses, and resolves credentials for the given YAML file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	cfg.applyDefaults()
	if err := cfg.resolveCredentials(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Save writes the current config back to a YAML file.
func (c *Config) Save(path string) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	return os.WriteFile(path, data, 0o600)
}

func (c *Config) applyDefaults() {
	if c.Global.Timeout == 0 {
		c.Global.Timeout = 30
	}
	if c.Global.Concurrency == 0 {
		c.Global.Concurrency = 5
	}
}

// GetTimeout returns the effective timeout for a device.
func (d *Device) GetTimeout(global GlobalConfig) int {
	if d.Timeout != nil {
		return *d.Timeout
	}
	return global.Timeout
}

// Resolved returns a Device with global credentials applied where missing.
func (d Device) Resolved(global GlobalConfig) Device {
	if d.Username == "" {
		d.Username = global.Username
	}
	if d.Password == "" {
		d.Password = global.Password
	}
	return d
}

func (c *Config) resolveCredentials() error {
	if len(c.Devices) == 0 {
		return fmt.Errorf("no devices defined in config")
	}
	for i := range c.Devices {
		if c.Devices[i].Host == "" {
			c.Devices[i].Host = prompt(fmt.Sprintf("Host for device %q: ", c.Devices[i].Name))
		}
	}
	if !c.hasAnyUsername() {
		c.Global.Username = prompt("SSH username (applies to all devices): ")
		c.Global.Password = promptPassword(fmt.Sprintf("SSH password for %s: ", c.Global.Username))
	}
	for i := range c.Devices {
		if c.Devices[i].Username == "" {
			c.Devices[i].Username = c.Global.Username
		}
		if c.Devices[i].Username == "" {
			c.Devices[i].Username = prompt(fmt.Sprintf("SSH username for %s: ", c.Devices[i].Name))
		}
	}
	pwByUser := map[string]string{}
	if c.Global.Username != "" && c.Global.Password != "" {
		pwByUser[c.Global.Username] = c.Global.Password
	}
	for i := range c.Devices {
		u := c.Devices[i].Username
		if u == "" || c.Devices[i].Password == "" {
			continue
		}
		if _, ok := pwByUser[u]; !ok {
			pwByUser[u] = c.Devices[i].Password
		}
	}
	for i := range c.Devices {
		u := c.Devices[i].Username
		if u == "" || c.Devices[i].Password != "" {
			continue
		}
		if pw, ok := pwByUser[u]; ok {
			c.Devices[i].Password = pw
			continue
		}
		pw := promptPassword(fmt.Sprintf("SSH password for %s (%s): ", u, c.Devices[i].Name))
		pwByUser[u] = pw
		c.Devices[i].Password = pw
	}
	return nil
}

func (c *Config) hasAnyUsername() bool {
	if c.Global.Username != "" {
		return true
	}
	for _, d := range c.Devices {
		if d.Username != "" {
			return true
		}
	}
	return false
}

func prompt(msg string) string {
	r := bufio.NewReader(os.Stdin)
	fmt.Print(msg)
	s, _ := r.ReadString('\n')
	return strings.TrimRight(s, "\r\n")
}

func promptPassword(msg string) string {
	fmt.Print(msg)
	pw, _ := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	return string(pw)
}
