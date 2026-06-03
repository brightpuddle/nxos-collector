package discovery_test

import (
	"testing"

	"github.com/brightpuddle/nxos-collector/pkg/discovery"
	"github.com/stretchr/testify/assert"
)

func TestParseCDPNeighbors(t *testing.T) {
	input := `Device ID: spine-01
  IP address: 10.0.0.100
  Platform: N9K-C9336C-FX2
  Interface: Ethernet1/1
Device ID: leaf-02
  IP address: 10.0.0.2
`
	neighbors := discovery.ParseCDPNeighbors(input)
	assert.Len(t, neighbors, 2)
	assert.Equal(t, "spine-01", neighbors[0].Hostname)
	assert.Equal(t, "10.0.0.100", neighbors[0].IP)
	assert.Equal(t, "leaf-02", neighbors[1].Hostname)
	assert.Equal(t, "10.0.0.2", neighbors[1].IP)
}

func TestParseCDPNeighborsEmpty(t *testing.T) {
	neighbors := discovery.ParseCDPNeighbors("")
	assert.Empty(t, neighbors)
}

func TestParseLLDPNeighbors(t *testing.T) {
	input := `Local Port: Ethernet1/1
System Name: spine-01
Management Address: 10.0.0.100

Local Port: Ethernet1/2
System Name: leaf-02
Management Address: 10.0.0.2
`
	neighbors := discovery.ParseLLDPNeighbors(input)
	assert.NotEmpty(t, neighbors)
	assert.Equal(t, "spine-01", neighbors[0].Hostname)
}

func TestParseLLDPNeighborsEmpty(t *testing.T) {
	neighbors := discovery.ParseLLDPNeighbors("")
	assert.Empty(t, neighbors)
}
