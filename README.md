# nxos-collector

Collects configuration and operational data from Cisco NXOS devices via SSH.
Output is a zip file containing JSON-encoded device data for analysis by Cisco Services.

This is a public, open-source tool that customers and Cisco Services can trust to
run on their networks. No data is sent anywhere automatically — the output zip must
be manually shared.

---

## Prerequisites

- Network access to NXOS devices (SSH port 22)
- SSH credentials (username/password) for each device
- Go 1.25+ (to build from source) or a pre-built binary from [Releases](https://github.com/brightpuddle/nxos-collector/releases)

---

## Installation

**Download binary (recommended):**
```
https://github.com/brightpuddle/nxos-collector/releases
```

**Build from source:**
```
go install github.com/brightpuddle/nxos-collector/cmd/nxos-collector@latest
```

---

## Quick Start

```bash
# 1. Copy the example config
cp devices-example.yaml devices.yaml

# 2. Edit devices.yaml — add your device IPs and credentials

# 3. Collect
./nxos-collector collect
```

Output: `nxos-collection.zip` containing one JSON file per device.

---

## devices.yaml

```yaml
global:
  username: "admin"    # prompted if empty
  password: ""         # prompted if empty
  timeout: 30          # SSH timeout in seconds
  concurrency: 5       # parallel connections
  verbose: false
  confirm: false       # set true to skip "press enter to exit"

devices:
  - name: "leaf-01"
    host: "10.0.0.1"
    # Inherits global username/password

  - name: "spine-01"
    host: "10.0.0.2"
    username: "admin-spine"   # per-device override
    # password prompted once per unique username
```

`devices.yaml` is gitignored by default. Never commit it to a public repo.

---

## discover Mode

Walk the network from a seed device using CDP and LLDP, probing each neighbor
to verify it is an NXOS device.

```bash
# Discover and write results to devices.yaml
./nxos-collector discover

# Preview discovered devices without writing
./nxos-collector discover --dry-run

# Limit BFS depth
./nxos-collector discover --max-hops 3
```

The first device in `devices.yaml` is used as the seed.

---

## collect Mode

Run all show commands against each device in `devices.yaml`.

```bash
# Collect all devices
./nxos-collector collect

# Collect a single device
./nxos-collector collect --device leaf-01

# Run a single command (for debugging)
./nxos-collector collect --device leaf-01 --command "show version"
```

---

## Global Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--config` | `devices.yaml` | Path to config file |
| `--output` | `nxos-collection.zip` | Output zip filename |
| `--verbose` | `false` | Enable debug logging |

---

## Output Format

Each device produces `{device-name}.json` inside the zip:

```json
{
  "device": {
    "name": "leaf-01",
    "host": "10.0.0.1",
    "collected_at": "2026-01-01T00:00:00Z"
  },
  "commands": {
    "version": "...",
    "running_config": "...",
    "interfaces": "...",
    "vlan": "...",
    "..."
  }
}
```

---

## Troubleshooting

**SSH timeout:** Increase `timeout` in `devices.yaml` global section.

**Auth failure:** Verify username/password. Passwords are prompted if left blank in config.

**Pagination / truncated output:** `terminal length 0` is run automatically on connect.

**Feature not enabled (e.g., NVE on non-VXLAN device):** Normal — those commands
return empty output and are included as empty strings.

**Log file:** `nxos-collector.log` is written in the current directory.

---

## Security

- Credentials in `devices.yaml` are stored as plaintext. For sensitive environments,
  leave `password` blank and enter it at the prompt instead.
- `devices.yaml` is gitignored by default.
- SSH host key verification is intentionally skipped (`InsecureIgnoreHostKey`).
  Customer networks typically lack known_hosts entries for managed devices.
  This matches the behavior of other Cisco collector tools.
- The output zip contains device configuration data. Treat it as sensitive.
  Do not commit it to public repos or share it beyond Cisco Services.
- No data is transmitted automatically. The zip must be manually provided to Cisco.
