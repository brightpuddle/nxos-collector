// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Cisco Systems, Inc. and their affiliates

// Package ssh provides SSH-based CLI data collection from NXOS devices.
package ssh

import (
	"bytes"
	"fmt"
	"net"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

const maxReconnectAttempts = 3

// Client manages an SSH connection to an NXOS device.
type Client struct {
	Host     string
	Username string
	Password string
	Timeout  time.Duration

	conn *gossh.Client
}

// Connect establishes the SSH connection and runs terminal length 0.
func (c *Client) Connect() error {
	addr := net.JoinHostPort(c.Host, "22")
	cfg := &gossh.ClientConfig{
		User: c.Username,
		Auth: []gossh.AuthMethod{
			gossh.Password(c.Password),
		},
		HostKeyCallback: gossh.InsecureIgnoreHostKey(), //nolint:gosec
		Timeout:         c.Timeout,
	}
	conn, err := gossh.Dial("tcp", addr, cfg)
	if err != nil {
		return fmt.Errorf("SSH connect to %s: %w", addr, err)
	}
	c.conn = conn
	// Disable pagination immediately. Non-fatal if unsupported.
	_, _ = c.run("terminal length 0")
	return nil
}

// Run executes a command, reconnecting on failure up to maxReconnectAttempts.
func (c *Client) Run(cmd string) (string, error) {
	var (
		out string
		err error
	)
	for attempt := 0; attempt < maxReconnectAttempts; attempt++ {
		out, err = c.run(cmd)
		if err == nil {
			return out, nil
		}
		if rerr := c.reconnect(); rerr != nil {
			return "", fmt.Errorf("reconnect after run failure: %w", rerr)
		}
	}
	return "", fmt.Errorf("run %q after %d attempts: %w", cmd, maxReconnectAttempts, err)
}

func (c *Client) run(cmd string) (string, error) {
	if c.conn == nil {
		return "", fmt.Errorf("not connected")
	}
	session, err := c.conn.NewSession()
	if err != nil {
		return "", fmt.Errorf("new session: %w", err)
	}
	defer session.Close()

	var buf bytes.Buffer
	session.Stdout = &buf

	if err := session.Run(cmd); err != nil {
		return "", fmt.Errorf("run %q: %w", cmd, err)
	}
	return buf.String(), nil
}

func (c *Client) reconnect() error {
	if c.conn != nil {
		_ = c.conn.Close()
		c.conn = nil
	}
	addr := net.JoinHostPort(c.Host, "22")
	cfg := &gossh.ClientConfig{
		User: c.Username,
		Auth: []gossh.AuthMethod{
			gossh.Password(c.Password),
		},
		HostKeyCallback: gossh.InsecureIgnoreHostKey(), //nolint:gosec
		Timeout:         c.Timeout,
	}
	conn, err := gossh.Dial("tcp", addr, cfg)
	if err != nil {
		return fmt.Errorf("reconnect to %s: %w", addr, err)
	}
	c.conn = conn
	return nil
}

// Close tears down the SSH connection.
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
