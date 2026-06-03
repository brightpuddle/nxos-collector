// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Cisco Systems, Inc. and their affiliates

// Package discovery implements CDP/LLDP-based device discovery via BFS walk.
package discovery

import (
	"strings"
	"time"

	"github.com/brightpuddle/nxos-collector/pkg/config"
	"github.com/brightpuddle/nxos-collector/pkg/log"
	nxosssh "github.com/brightpuddle/nxos-collector/pkg/ssh"
)

// Neighbor represents a discovered CDP/LLDP neighbor.
type Neighbor struct {
	Hostname string
	IP       string
}

// Discoverer performs BFS device discovery from a seed device.
type Discoverer struct {
	Seen    map[string]bool
	Devices []config.Device
	Global  config.GlobalConfig
	MaxHops int
}

// New returns a Discoverer ready for use.
func New(global config.GlobalConfig, maxHops int) *Discoverer {
	return &Discoverer{
		Seen:    make(map[string]bool),
		Global:  global,
		MaxHops: maxHops,
	}
}

// Walk performs BFS discovery starting from seed, up to MaxHops.
func (d *Discoverer) Walk(seed config.Device) {
	d.walk(seed, 0)
}

func (d *Discoverer) walk(dev config.Device, hop int) {
	if hop > d.MaxHops {
		return
	}
	key := dev.Host
	if key == "" {
		key = dev.Name
	}
	if d.Seen[key] {
		return
	}
	d.Seen[key] = true

	client := &nxosssh.Client{
		Host:     dev.Host,
		Username: dev.Username,
		Password: dev.Password,
		Timeout:  time.Duration(d.Global.Timeout) * time.Second,
	}
	if err := client.Connect(); err != nil {
		log.Warn().Str("host", dev.Host).Err(err).Msg("SSH connect failed; skipping")
		return
	}
	defer client.Close()

	ver, err := client.Run("show version")
	if err != nil || !isNXOS(ver) {
		log.Warn().Str("host", dev.Host).Msg("Not an NXOS device; skipping")
		return
	}

	log.Info().Str("host", dev.Host).Int("hop", hop).Msg("Discovered NXOS device")
	d.Devices = append(d.Devices, dev)

	cdp, _ := client.Run("show cdp neighbors detail")
	for _, n := range ParseCDPNeighbors(cdp) {
		d.probe(n, hop+1)
	}

	lldp, _ := client.Run("show lldp neighbors detail")
	for _, n := range ParseLLDPNeighbors(lldp) {
		d.probe(n, hop+1)
	}
}

func (d *Discoverer) probe(n Neighbor, hop int) {
	host := n.IP
	if host == "" {
		host = n.Hostname
	}
	if host == "" || d.Seen[host] {
		return
	}
	next := config.Device{
		Name:     n.Hostname,
		Host:     host,
		Username: d.Global.Username,
		Password: d.Global.Password,
	}
	d.walk(next, hop)
}

// ParseCDPNeighbors extracts neighbors from "show cdp neighbors detail" output.
func ParseCDPNeighbors(output string) []Neighbor {
	var neighbors []Neighbor
	var current Neighbor
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Device ID:") {
			if current.IP != "" || current.Hostname != "" {
				neighbors = append(neighbors, current)
			}
			current = Neighbor{
				Hostname: strings.TrimSpace(strings.TrimPrefix(line, "Device ID:")),
			}
		} else if strings.HasPrefix(line, "IP address:") || strings.HasPrefix(line, "IPv4 Address:") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				current.IP = parts[2]
			}
		}
	}
	if current.IP != "" || current.Hostname != "" {
		neighbors = append(neighbors, current)
	}
	return neighbors
}

// ParseLLDPNeighbors extracts neighbors from "show lldp neighbors detail" output.
func ParseLLDPNeighbors(output string) []Neighbor {
	var neighbors []Neighbor
	var current Neighbor
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "System Name:") {
			if current.Hostname != "" {
				neighbors = append(neighbors, current)
			}
			current = Neighbor{
				Hostname: strings.TrimSpace(strings.TrimPrefix(line, "System Name:")),
			}
		} else if strings.HasPrefix(line, "Management Address:") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				current.IP = parts[2]
			}
		}
	}
	if current.Hostname != "" {
		neighbors = append(neighbors, current)
	}
	return neighbors
}

func isNXOS(output string) bool {
	return strings.Contains(strings.ToLower(output), "nx-os")
}
