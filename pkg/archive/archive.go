// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Cisco Systems, Inc. and their affiliates

// Package archive provides a thread-safe zip archive writer.
package archive

import (
	"archive/zip"
	"os"
	"sync"
)

var zipMux sync.Mutex

// Writer is the archive writer interface.
type Writer interface {
	Add(name string, data []byte) error
	Close() error
}

// FileWriter is a file-based zip archive writer.
type FileWriter struct {
	file *os.File
	zw   *zip.Writer
}

// New creates a new FileWriter at the given path.
func New(path string) (Writer, error) {
	f, err := os.Create(path)
	if err != nil {
		return FileWriter{}, err
	}
	return FileWriter{
		file: f,
		zw:   zip.NewWriter(f),
	}, nil
}

// Add adds a named entry to the zip archive. Thread-safe.
func (a FileWriter) Add(name string, data []byte) error {
	zipMux.Lock()
	defer zipMux.Unlock()
	f, err := a.zw.Create(name)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return err
}

// Close flushes and closes the zip archive.
func (a FileWriter) Close() error {
	if err := a.zw.Close(); err != nil {
		return err
	}
	return a.file.Close()
}
