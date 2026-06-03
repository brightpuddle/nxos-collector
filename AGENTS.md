# AGENTS.md — nxos-collector

AI agent instructions for working on this codebase.

---

## Architecture

```
CLI (Cobra)
  ├── discover subcommand → discovery.Discoverer → BFS walk via CDP/LLDP
  └── collect subcommand  → for each device:
        └── ssh.Client → terminal length 0 → show commands
              └── commands.List() → archive.FileWriter → {device}.json in zip
```

Config flows: `devices.yaml` → `config.Load()` → `Device.Resolved(global)` → SSH

---

## Package Summary

| Package | Purpose |
|---------|---------|
| `cmd/nxos-collector` | Cobra CLI: root, discover, collect subcommands |
| `pkg/config` | YAML load, global/device merge, credential prompting |
| `pkg/ssh` | SSH dial, `terminal length 0`, per-command sessions, reconnect |
| `pkg/commands` | Embedded `commands.yaml`, `List()` returns `[]Command` |
| `pkg/parser` | Generic text parsers: `ParseKeyValue`, `ParseTable`, `ParseBlocks` |
| `pkg/discovery` | BFS CDP/LLDP walk; `ParseCDPNeighbors`, `ParseLLDPNeighbors` |
| `pkg/archive` | Thread-safe zip writer via mutex |
| `pkg/log` | zerolog wrapper; `WithDevice(name)` for per-device context |

---

## Critical Patterns

### SSH
- `InsecureIgnoreHostKey` is intentional. Do not add host key verification.
- `terminal length 0` runs immediately on connect (in `Connect()`), before any commands.
- New SSH session per command (`NewSession()` per `Run()` call). NXOS does not reliably
  support shell multiplexing. Do not change this to a persistent shell session.
- On session error: reconnect up to `maxReconnectAttempts` (3) before failing.

### Config inheritance
- `Device.Resolved(global)` merges global credentials into device fields where empty.
- Do not access `cfg.Devices[i].Username` directly in collect/discover — always call `.Resolved(global)` first.
- `config.Load()` prompts interactively for missing credentials. Do not call it in tests.

### Parser
- Generic parsers (`ParseKeyValue`, `ParseTable`, `ParseBlocks`) handle unknown commands.
- `IsEmpty()` detects unsupported-feature output — return empty data, not an error.
- For well-known commands, add typed parsers in `pkg/parser/` (e.g., `version.go`, `vlan.go`).

### Archive
- `archive.FileWriter.Add()` is thread-safe via package-level mutex.
- One JSON file per device: `{device-name}.json`.
- `Close()` must be called exactly once after all writes complete.

---

## Adding New Show Commands

1. Add entry to `pkg/commands/commands.yaml`:
   ```yaml
   - name: my_command
     command: "show my command"
   ```
2. If typed parsing is needed, add `pkg/parser/mycommand.go` with a `ParseMyCommand(output string)` func.
3. Add test fixture file with captured NXOS output.
4. Add test in `pkg/parser/mycommand_test.go`.

No code changes needed in `collect.go` — commands are loaded dynamically from the YAML.

---

## Development Workflow

```bash
# Build
go build ./cmd/nxos-collector

# Test
go test ./...

# Snapshot release (no publish)
goreleaser release --snapshot --clean
```

---

## Coding Standards

- **Logging:** `github.com/rs/zerolog`. Use `log.WithDevice(name)` for device context.
- **Errors:** `fmt.Errorf("%w", err)` for simple wrapping. `cockroachdb/errors` for
  important errors needing stack traces (not yet used — add if needed).
- **Assertions:** `github.com/stretchr/testify/assert` and `require`.
- **YAML:** `gopkg.in/yaml.v3`.

---

## Common Gotchas

- `terminal length 0` **must** run before any show commands. It is called in `Connect()`.
  If you refactor SSH session management, ensure this is preserved.
- Empty output for unsupported features (NVE on non-VXLAN, OSPF when not configured):
  return empty string, log debug. Do not return an error — collection continues.
- NXOS commands use `show`, not REST or JSON. Output is structured text, not JSON.
- `devices.yaml` is gitignored. Never commit real device configs or credentials.
- `log.Warn()` etc. are package-level vars bound at package init. Use `log.WithDevice()`
  to get a contextual logger instead of the package-level shortcuts when inside a goroutine
  handling a specific device.
