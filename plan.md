# nxos-collector: Implementation Plan

## Overview

`nxos-collector` is a Go-based CLI tool that collects configuration and
operational data from Cisco NXOS devices via SSH. It is the collection
counterpart to `ndfc-migrator`, designed to run at customer sites (or by Cisco
Services). The output is a zip file containing JSON-encoded device data, which
is shared with Cisco for analysis.

Architecture mirrors `aci-collector` and `ndfc-collector`: a public, open-source
binary that customers can trust to run on their networks.

---

## Repository

- **Repo:** `github.com/brightpuddle/nxos-collector` (public, OSS)
- **Module:** `github.com/brightpuddle/nxos-collector`
- **Language:** Go 1.25+
- **Binary:** `nxos-collector`

---

## Directory Structure

```
nxos-collector/
├── cmd/
│   └── nxos-collector/
│       ├── main.go          # Entry point, Cobra root + subcommands
│       ├── discover.go      # discover subcommand
│       └── collect.go       # collect subcommand
├── pkg/
│   ├── config/
│   │   └── config.go        # YAML config struct + load/merge logic
│   ├── ssh/
│   │   └── ssh.go           # SSH dial, session management, command runner
│   ├── device/
│   │   └── device.go        # Device struct, NXOS show command parser
│   ├── discovery/
│   │   └── discovery.go     # CDP/LLDP neighbor walk, auth probe
│   ├── commands/
│   │   ├── commands.go      # Embedded command list (//go:embed)
│   │   └── commands.yaml    # Canonical list of show commands to run
│   ├── parser/
│   │   └── parser.go        # Indentation-block parser → Go structs → JSON
│   ├── archive/
│   │   └── archive.go       # Thread-safe zip writer (mutex, mirrors aci-collector)
│   └── log/
│       └── log.go           # zerolog wrapper
├── devices.yaml             # User-managed device list (gitignored)
├── devices-example.yaml     # Example devices file (committed)
├── .goreleaser.yml
├── .github/
│   └── workflows/
│       └── ci.yaml
├── .gitignore
├── go.mod
├── go.sum
├── LICENSE                  # Apache 2.0
├── README.md
├── AGENTS.md
└── sonar-project.properties
```

---

## CLI Design (Cobra)

Use `github.com/spf13/cobra` for subcommands. Two subcommands:

```
nxos-collector discover   # walk network via CDP/LLDP from seed device
nxos-collector collect    # run show commands against device list
```

Global flags (defined on root cmd, inherited):
- `--config`  path to `devices.yaml` (default: `./devices.yaml`)
- `--verbose` debug logging
- `--output`  output zip filename (default: `nxos-collection.zip`)

### discover subcommand

Flags:
- `--max-hops` int  stop discovery at N hops from seed (default: 10)
- `--dry-run`  print discovered devices without writing to devices.yaml

Behavior:
1. Load `devices.yaml`; use first device as seed.
2. SSH into seed; run `show cdp neighbors detail` and `show lldp neighbors detail`.
3. Parse neighbor output → extract hostnames/IPs.
4. For each neighbor: attempt SSH auth using configured credentials.
5. If auth succeeds and device is NXOS (check `show version`): add to queue, recurse.
6. If auth fails or not NXOS: log and stop that branch.
7. After BFS/DFS walk completes: write discovered devices back to `devices.yaml`
   (merge with existing entries, dedup by IP/hostname).
8. Report: N devices discovered, N skipped (non-NXOS / auth failure).

### collect subcommand

Flags:
- `--device` collect from a single device (by name or IP), skip others
- `--command` run a single command only (for debugging)

Behavior:
1. Load `devices.yaml`.
2. For each device (optionally in parallel, configurable concurrency):
   a. SSH connect.
   b. Run `terminal length 0` immediately on connect (prevents pagination).
   c. Run each command from `commands.yaml`.
   d. Parse output, translate to JSON.
   e. Write JSON to `{device-name}.json` inside the output zip.
3. Close zip. Report summary.

---

## Configuration: devices.yaml

Modeled after `aci-collector` config-example.yaml — global defaults with
per-device overrides:

```yaml
# Global defaults applied to all devices unless overridden.
global:
  username: ""         # prompted if empty
  password: ""         # prompted if empty (per unique username)
  timeout: 30          # SSH connect/read timeout in seconds
  concurrency: 5       # parallel device connections
  verbose: false
  confirm: false       # skip "press enter to exit" prompt

# Commands to run on each device. Generated output will be keyed by command name.
commands:
  - name: version
    command: "show version"
  - name: running_config
    command: "show running-config"
  - name: interfaces
    command: "show interface"
  - name: ip_interface
    command: "show ip interface brief"
  - name: vlan
    command: "show vlan"
  - name: vrf
    command: "show vrf"
  - name: bgp_summary
    command: "show bgp summary"
  - name: ospf
    command: "show ip ospf"
  - name: cdp_neighbors
    command: "show cdp neighbors detail"
  - name: lldp_neighbors
    command: "show lldp neighbors detail"
  - name: nve_vni
    command: "show nve vni"
  - name: nve_peers
    command: "show nve peers"
  - name: vpc
    command: "show vpc"
  - name: vpc_consistency
    command: "show vpc consistency-parameters global"
  - name: port_channel
    command: "show port-channel summary"
  - name: mac_table
    command: "show mac address-table"
  - name: arp
    command: "show ip arp"
  - name: route
    command: "show ip route"
  - name: bgp_neighbors
    command: "show bgp neighbors"
  - name: feature
    command: "show feature"
  - name: module
    command: "show module"
  - name: environment
    command: "show environment"
  - name: ntp
    command: "show ntp status"
  - name: logging
    command: "show logging"
  - name: aaa
    command: "show aaa"
  - name: tacacs
    command: "show tacacs-server"

devices:
  - name: "leaf-01"
    host: "10.0.0.1"
    # username: ""  # inherits from global
    # password: ""  # inherits from global

  - name: "spine-01"
    host: "10.0.0.2"
    username: "admin"   # override per-device
```

### Global/device credential override model

Same logic as `aci-collector`:
- If no usernames anywhere: prompt once globally.
- If usernames present: prompt once per unique username, reuse password.
- Missing host: prompt.

---

## SSH Package (`pkg/ssh`)

Uses `golang.org/x/crypto/ssh`:

```go
type Client struct {
    Host     string
    Username string
    Password string
    Timeout  time.Duration
    conn     *ssh.Client
}

func (c *Client) Connect() error
func (c *Client) Run(cmd string) (string, error)  // single command
func (c *Client) Close() error
```

Key behaviors:
- `InsecureIgnoreHostKey` (matches aci-collector behavior — customer networks
  often lack known_hosts entries).
- On connect: immediately run `terminal length 0` before any other commands.
- Session per command (NXOS does not support shell mux well; new session per
  command is more reliable).
- Timeout applied to dial and each command execution.
- On connection drop: attempt reconnect up to 3 times before failing.

---

## Parser Package (`pkg/parser`)

NXOS show command output is structured text, not JSON. The parser converts it
to Go structs/maps then to JSON.

### Strategy

Two parsing modes:

1. **Structured text parser**: Parse indentation-based blocks into a nested
   `map[string]any` which is then JSON-encoded. This handles the general case.

2. **Command-specific parsers**: For commands where structure is well-known
   (e.g., `show version`, `show interface`, `show vpc`), implement dedicated
   parsers that produce typed Go structs for reliable field extraction.

### Key parsing challenges to handle

- Header lines (e.g., `---` separators, `Flags:` legend blocks)
- Table output (column-aligned, space-separated)
- Key-value lines (`Key: Value`)
- Multi-value keys (`Interfaces: Eth1/1, Eth1/2, Eth1/3`)
- Empty output for unsupported features (e.g., NVE on non-VXLAN device) —
  return empty array/object rather than error
- Platform/version-specific field names — normalize to canonical names where
  possible; preserve original where not

### Output format

Each device produces a single JSON file structured as:

```json
{
  "device": {
    "name": "leaf-01",
    "host": "10.0.0.1",
    "collected_at": "2025-01-01T00:00:00Z"
  },
  "commands": {
    "version": { ... },
    "running_config": { ... },
    "interfaces": [ ... ],
    "vlan": [ ... ],
    ...
  }
}
```

---

## Archive Package (`pkg/archive`)

Thread-safe zip writer — direct copy of `aci-collector` pattern:

```go
type Archive struct {
    mu     sync.Mutex
    writer *zip.Writer
    file   *os.File
}

func New(path string) (*Archive, error)
func (a *Archive) Write(name string, data []byte) error
func (a *Archive) Close() error
```

One file per device: `{device-name}.json`. Also write a `manifest.json` at the
root listing devices, versions, and collection timestamp.

---

## Discovery Package (`pkg/discovery`)

BFS walk from seed device using CDP/LLDP:

```go
type Discoverer struct {
    Seen        map[string]bool  // dedup by IP
    Devices     []config.Device
    Credentials []config.Credential
    MaxHops     int
}

func (d *Discoverer) Walk(seed config.Device) error
func (d *Discoverer) parseNeighbors(output string) []Neighbor
func (d *Discoverer) probe(host string) (isNXOS bool, hostname string, err error)
```

Discovery stops when:
- `MaxHops` reached.
- SSH auth fails (logs warning, does not recurse).
- Device is not NXOS (identified via `show version` containing "NX-OS").
- Device already seen (dedup by IP).

---

## Logging (`pkg/log`)

Thin wrapper over `github.com/rs/zerolog`:

```go
func SetLevel(level zerolog.Level)
func Info() *zerolog.Event
func Debug() *zerolog.Event
func Warn() *zerolog.Event
func Error() *zerolog.Event
func Fatal() *zerolog.Event
```

Console output: human-readable (zerolog `ConsoleWriter`).
File output: JSON structured log (written to `nxos-collector.log`).

---

## Error Handling

Use `github.com/cockroachdb/errors` for wrapping:
- Simple/unlikely: `fmt.Errorf("%w", err)`
- Probable/important: `errors.WithStack(err)` or `errors.Wrapf(err, "context")`
- Unrecoverable: `log.Fatal().Err(err).Msg("...")` then exit

Per-command failures during collect: log warning, continue to next command.
Per-device failures: log error, continue to next device. Final summary shows
failed devices.

---

## go.mod Dependencies

```
github.com/spf13/cobra                 # CLI subcommands
github.com/rs/zerolog                  # Structured logging
github.com/cockroachdb/errors          # Error wrapping with stack traces
golang.org/x/crypto/ssh                # SSH client
gopkg.in/yaml.v3                       # YAML config parsing
golang.org/x/sync                      # errgroup for concurrency
golang.org/x/term                      # Password prompt
github.com/stretchr/testify            # Test assertions
```

---

## .goreleaser.yml

Mirrors `aci-collector`:
- Targets: `windows_amd64`, `linux_amd64`, `darwin_arm64`
- CGO disabled, static build tags
- Archives as zip including `README.md`, `LICENSE`, `devices-example.yaml`
- Release to `github.com/brightpuddle/nxos-collector`

---

## CI/CD (.github/workflows/ci.yaml)

Mirrors `aci-collector/main/.github/workflows/ci.yaml`:
- Trigger: push tags matching `v*`
- Steps: checkout → setup-go → go generate → go test → goreleaser release
- Uses `GITHUB_TOKEN` for release

---

## Testing Strategy

- **Unit tests**: Each parser function tested with fixture strings captured from
  real NXOS devices. Cover:
  - Normal output
  - Empty output (feature not enabled)
  - Platform variations (N9K vs N7K vs N3K formatting differences)
- **SSH tests**: Mock SSH server or use test fixtures for captured output
- **Discovery tests**: Mock neighbor output, verify BFS walk and dedup logic
- **Archive tests**: Verify thread-safety, correct zip structure
- **Config tests**: Verify credential inheritance, prompt logic

Test files placed adjacent to implementation: `*_test.go`.

---

## README

Must include:
- Purpose and overview
- Prerequisites (network access, SSH credentials)
- Installation (download binary from Releases, or `go install`)
- `devices-example.yaml` walkthrough
- `discover` mode usage
- `collect` mode usage
- Output format description
- Troubleshooting (common SSH errors, timeout tuning)
- Security note: no data sent anywhere automatically; zip must be manually shared

---

## AGENTS.md

Comprehensive AI coding agent instructions covering:
- Architecture overview and data flow
- Critical patterns (SSH session management, parser design, config inheritance)
- Adding new commands (update commands.yaml → implement parser → add test fixture)
- Development workflow (build, test, release)
- Coding standards (zerolog, cockroachdb/errors, testify)
- Common gotchas (terminal length 0, InsecureIgnoreHostKey, per-command sessions)

---

## sonar-project.properties

Copy from `aci-collector`, changing `projectKey` to `nxos-collector`.

---

## Security Considerations

- Credentials in `devices.yaml` are plaintext — document this clearly; recommend
  using env vars or prompt-based entry for sensitive environments.
- `devices.yaml` is gitignored by default.
- No credential transmission: collector only touches customer-controlled devices.
- SSH: InsecureIgnoreHostKey is acceptable for this use case; document in README.
- Output zip contains device config data — treat as sensitive; do not commit to
  public repos.

---

## Operational Readiness Checklist

- [ ] `cmd/nxos-collector/main.go` — Cobra root + subcommands wired
- [ ] `cmd/nxos-collector/discover.go` — discover subcommand
- [ ] `cmd/nxos-collector/collect.go` — collect subcommand
- [ ] `pkg/config/config.go` — YAML load, global/device merge, prompt logic
- [ ] `pkg/ssh/ssh.go` — SSH client, connect, run, reconnect, term len 0
- [ ] `pkg/discovery/discovery.go` — BFS walk, CDP/LLDP parse, probe
- [ ] `pkg/parser/parser.go` — generic indentation parser
- [ ] `pkg/parser/version.go` — `show version` typed parser
- [ ] `pkg/parser/interface.go` — `show interface` typed parser
- [ ] `pkg/parser/vlan.go` — `show vlan` typed parser
- [ ] `pkg/parser/vpc.go` — `show vpc` typed parser
- [ ] `pkg/parser/nve.go` — `show nve vni/peers` typed parser
- [ ] `pkg/parser/bgp.go` — `show bgp summary/neighbors` typed parser
- [ ] `pkg/archive/archive.go` — thread-safe zip writer
- [ ] `pkg/log/log.go` — zerolog wrapper
- [ ] `commands/commands.yaml` — canonical command list (embedded)
- [ ] `devices-example.yaml` — example config
- [ ] `go.mod` / `go.sum` — dependencies locked
- [ ] `LICENSE` — Apache 2.0
- [ ] `README.md` — user-facing documentation
- [ ] `AGENTS.md` — AI agent instructions
- [ ] `.goreleaser.yml` — release config
- [ ] `.github/workflows/ci.yaml` — CI/CD pipeline
- [ ] `sonar-project.properties` — Sonar config
- [ ] `.gitignore` — ignore `devices.yaml`, `*.zip`, `*.log`, `dist/`
- [ ] Unit tests for all packages
- [ ] Test fixtures for parser (captured NXOS show command output)
- [ ] Integration test: full collect against a mock SSH server
