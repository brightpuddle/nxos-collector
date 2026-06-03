// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Cisco Systems, Inc. and their affiliates
// Licensed under the Apache License, Version 2.0

// Package log provides a zerolog-based logger for nxos-collector.
package log

import (
	"io"
	"os"
	"runtime"
	"testing"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
)

const logFile = "nxos-collector.log"

// Logger aliases zerolog.Logger.
type Logger = zerolog.Logger

var logger = New()

// Package-level convenience shortcuts.
var (
	Debug = logger.Debug
	Info  = logger.Info
	Warn  = logger.Warn
	Error = logger.Error
	Fatal = logger.Fatal
	Panic = logger.Panic
	With  = logger.With
)

// New creates a new multi-output logger (console + file).
func New() Logger {
	if testing.Testing() {
		return zerolog.Nop()
	}
	file, err := os.Create(logFile)
	if err != nil {
		return zerolog.New(zerolog.ConsoleWriter{
			Out:     os.Stderr,
			NoColor: runtime.GOOS == "windows",
		}).With().Timestamp().Logger()
	}
	return zerolog.New(zerolog.ConsoleWriter{
		Out:     io.MultiWriter(os.Stderr, file),
		NoColor: runtime.GOOS == "windows",
	}).With().Timestamp().Logger()
}

func init() {
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	zerolog.DurationFieldInteger = true
}

// SetLevel sets the global log level.
func SetLevel(level zerolog.Level) {
	zerolog.SetGlobalLevel(level)
}

// WithDevice returns a logger with device context.
func WithDevice(deviceName string) Logger {
	return logger.With().Str("device", deviceName).Logger()
}
