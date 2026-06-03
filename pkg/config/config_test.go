package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/brightpuddle/nxos-collector/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeviceResolved(t *testing.T) {
	global := config.GlobalConfig{
		Username: "globaluser",
		Password: "globalpass",
		Timeout:  30,
	}
	dev := config.Device{Name: "leaf-01", Host: "10.0.0.1"}
	resolved := dev.Resolved(global)
	assert.Equal(t, "globaluser", resolved.Username)
	assert.Equal(t, "globalpass", resolved.Password)
}

func TestDeviceResolvedOverride(t *testing.T) {
	global := config.GlobalConfig{Username: "globaluser", Password: "globalpass"}
	dev := config.Device{
		Name:     "spine-01",
		Host:     "10.0.0.2",
		Username: "localuser",
		Password: "localpass",
	}
	resolved := dev.Resolved(global)
	assert.Equal(t, "localuser", resolved.Username)
	assert.Equal(t, "localpass", resolved.Password)
}

func TestGetTimeout(t *testing.T) {
	global := config.GlobalConfig{Timeout: 30}
	dev := config.Device{Name: "leaf-01", Host: "10.0.0.1"}
	assert.Equal(t, 30, dev.GetTimeout(global))

	override := 60
	dev.Timeout = &override
	assert.Equal(t, 60, dev.GetTimeout(global))
}

func TestConfigSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.yaml")
	cfg := &config.Config{
		Global: config.GlobalConfig{Timeout: 30, Concurrency: 5},
		Devices: []config.Device{
			{Name: "leaf-01", Host: "10.0.0.1", Username: "admin", Password: "pass"},
		},
	}
	require.NoError(t, cfg.Save(path))

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	var loaded config.Config
	require.NoError(t, yaml.Unmarshal(data, &loaded))
	assert.Len(t, loaded.Devices, 1)
	assert.Equal(t, "leaf-01", loaded.Devices[0].Name)
	assert.Equal(t, "10.0.0.1", loaded.Devices[0].Host)
}
