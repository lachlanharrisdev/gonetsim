---
name: gonetsim
description: Run GoNetSim, a sandboxed Lua network simulator for malware analysis. Use when simulating network services a sample expects, writing or validating Lua handlers for GoNetSim, running the gonetsim CLI, validating scripts with gonetsim check, or producing and inspecting pcapng captures.
license: Apache-2.0
metadata:
  author: lachlanharrisdev
---

# GoNetSim

GoNetSim simulates network services. It runs a Lua handler per TCP or UDP
listener, logs everything to the terminal, and writes a pcapng capture that
opens in Wireshark. Handlers run sandboxed (Lua 5.1, no filesystem, no
network of their own).

## Install

Download an archive for your platform from
https://github.com/lachlanharrisdev/gonetsim/releases, or build from source
(needs Go; see `go.mod` for the required version):

```sh
go build -o gonetsim ./cmd/gonetsim
```

The binary is self-contained.

## Core workflow

1. Write a Lua handler. A minimal TCP example is in `references/lua-api.md`;
   realistic examples are in the repository's `handlers/` folder when available.
2. Validate it with `gonetsim check handler.lua`. Run this after every edit.
   `check` only compiles; it does not catch references to absent libraries
   (e.g. `os`), which surface at runtime as a WARN with a stack traceback.
3. Run it: `gonetsim handler.lua@:6667 --pcap case.pcapng`. Positional
   arguments are listener specs of the form `handler@addr[/tcp|/udp]`. TCP is
   the default.
4. Exercise it with any TCP/UDP client (e.g. `nc 127.0.0.1 6667`).
5. Stop with Ctrl-C. The terminal prints the capture path and packet count.
   For automation, run in the background, stop with `kill -INT <pid>`, then
   look for the `capture saved:` line in the output.

## CLI essentials

| Invocation | Meaning |
|---|---|
| `gonetsim echo@:7777` | built-in echo handler on TCP 7777 |
| `gonetsim sink@:9999/udp` | built-in sink on UDP 9999 |
| `gonetsim check <script>...` | compile and validate Lua handlers, no listener |
| `--pcap path` | write the capture to an explicit path (preferred for automation) |
| `--no-pcap` | disable the capture |
| `--tls` / `--tls-cert f` / `--tls-key f` | wrap TCP listeners in TLS |
| `--tls-keylog f` | write TLS session keys so Wireshark can decrypt the capture |
| `--timeout t` | connection idle timeout, default 30s; `0` disables |
| `--listen addr` | override the listen address (one listener spec only) |
| `--log-level debug` | debug logging incl. script `log:debug` output |
| `--log-format json` | machine-readable logs (`{time, level, msg}` on stderr) |
| `gonetsim docs [topic]` | embedded documentation; `--raw` prints AI-friendly markdown |
| `gonetsim version` | version information |

Every invocation prints a `Starting GoNetSim ...` banner line first; ignore it
when parsing command output.

## References

Load these only when the task calls for it:

- `references/lua-api.md` — the full Lua handler API.
- `references/flags.md` — complete flag and subcommand reference.
- `references/quickstart.md` — a short end-to-end walkthrough.
- `references/capture.md` — pcapng output, packet comments, TLS decryption.
- `references/tls.md` — certificate generation and air-gapped use.