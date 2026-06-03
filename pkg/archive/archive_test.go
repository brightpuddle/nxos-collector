package archive_test

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/brightpuddle/nxos-collector/pkg/archive"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArchiveWriteAndRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.zip")
	w, err := archive.New(path)
	require.NoError(t, err)

	require.NoError(t, w.Add("device1.json", []byte(`{"device":"device1"}`)))
	require.NoError(t, w.Add("device2.json", []byte(`{"device":"device2"}`)))
	require.NoError(t, w.Close())

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	assert.Len(t, zr.File, 2)

	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	assert.True(t, names["device1.json"])
	assert.True(t, names["device2.json"])
}

func TestArchiveEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.zip")
	w, err := archive.New(path)
	require.NoError(t, err)
	require.NoError(t, w.Close())

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	assert.Len(t, zr.File, 0)
}
