// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Cisco Systems, Inc. and their affiliates

// Package parser converts NXOS show command text output to Go structures.
package parser

import (
	"strings"
)

// ParseKeyValue parses "Key: Value" lines into a map.
// Lines not matching the pattern are skipped. Empty output returns empty map.
func ParseKeyValue(output string) map[string]string {
	result := make(map[string]string)
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "-") {
			continue
		}
		idx := strings.Index(line, ":")
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if key != "" {
			result[key] = val
		}
	}
	return result
}

// ParseTable parses a column-aligned table into a slice of maps.
// The first non-separator content line is treated as the header.
func ParseTable(output string) []map[string]string {
	lines := strings.Split(output, "\n")
	var headers []string
	var rows []map[string]string

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		// Skip separator lines (all dashes/equals/spaces).
		stripped := strings.TrimSpace(strings.Trim(line, "-=+| "))
		if stripped == "" {
			continue
		}
		if len(headers) == 0 {
			headers = strings.Fields(line)
			continue
		}
		fields := strings.Fields(line)
		row := make(map[string]string)
		for i, h := range headers {
			if i < len(fields) {
				row[h] = fields[i]
			}
		}
		if len(row) > 0 {
			rows = append(rows, row)
		}
	}
	return rows
}

// ParseBlocks splits output into blocks separated by blank lines.
// Each block is parsed as key-value pairs; header lines go under "_header".
func ParseBlocks(output string) []map[string]string {
	var blocks []map[string]string
	var current map[string]string

	for _, line := range strings.Split(output, "\n") {
		stripped := strings.TrimSpace(line)
		if stripped == "" {
			if current != nil && len(current) > 0 {
				blocks = append(blocks, current)
				current = nil
			}
			continue
		}
		if current == nil {
			current = make(map[string]string)
		}
		idx := strings.Index(stripped, ":")
		if idx > 0 {
			key := strings.TrimSpace(stripped[:idx])
			val := strings.TrimSpace(stripped[idx+1:])
			current[key] = val
		} else {
			current["_header"] = stripped
		}
	}
	if current != nil && len(current) > 0 {
		blocks = append(blocks, current)
	}
	return blocks
}

// IsEmpty returns true when output is blank or contains common NXOS error indicators.
func IsEmpty(output string) bool {
	s := strings.TrimSpace(output)
	if s == "" {
		return true
	}
	lower := strings.ToLower(s)
	for _, marker := range []string{
		"feature not enabled",
		"invalid command",
		"incomplete command",
		"not supported",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}
