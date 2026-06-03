package parser_test

import (
	"testing"

	"github.com/brightpuddle/nxos-collector/pkg/parser"
	"github.com/stretchr/testify/assert"
)

func TestParseKeyValue(t *testing.T) {
	input := `BIOS: version 08.39
NXOS: version 9.3(7)
Memory: 32768 kB
`
	result := parser.ParseKeyValue(input)
	assert.Equal(t, "version 08.39", result["BIOS"])
	assert.Equal(t, "version 9.3(7)", result["NXOS"])
	assert.Equal(t, "32768 kB", result["Memory"])
}

func TestParseKeyValueEmpty(t *testing.T) {
	result := parser.ParseKeyValue("")
	assert.Empty(t, result)
}

func TestParseKeyValueNoColon(t *testing.T) {
	result := parser.ParseKeyValue("just a line with no colon")
	assert.Empty(t, result)
}

func TestIsEmpty(t *testing.T) {
	assert.True(t, parser.IsEmpty(""))
	assert.True(t, parser.IsEmpty("   "))
	assert.True(t, parser.IsEmpty("Feature not enabled"))
	assert.True(t, parser.IsEmpty("Invalid command at this location"))
	assert.False(t, parser.IsEmpty("Cisco Nexus Operating System (NX-OS) Software"))
}

func TestParseTable(t *testing.T) {
	input := `VLAN Name             Status    Ports
---- ----------------- --------- ------
1    default           active
10   mgmt              active    Eth1/1
`
	rows := parser.ParseTable(input)
	assert.NotEmpty(t, rows)
	assert.Equal(t, "1", rows[0]["VLAN"])
	assert.Equal(t, "default", rows[0]["Name"])
}

func TestParseTableEmpty(t *testing.T) {
	rows := parser.ParseTable("")
	assert.Empty(t, rows)
}

func TestParseBlocks(t *testing.T) {
	input := `Interface: Ethernet1/1
  Description: uplink
  Admin State: up

Interface: Ethernet1/2
  Description: server
  Admin State: down
`
	blocks := parser.ParseBlocks(input)
	assert.Len(t, blocks, 2)
}

func TestParseBlocksEmpty(t *testing.T) {
	blocks := parser.ParseBlocks("")
	assert.Empty(t, blocks)
}
