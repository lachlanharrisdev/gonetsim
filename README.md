# GoNetSim [![GitHub License](https://img.shields.io/github/license/lachlanharrisdev/gonetsim)](https://github.com/lachlanharrisdev/gonetsim?tab=Apache-2.0-1-ov-file) [![CI Status](https://img.shields.io/github/actions/workflow/status/lachlanharrisdev/gonetsim/ci.yaml?branch=main&label=CI)](https://github.com/lachlanharrisdev/gonetsim/actions) [![Go Reference](https://pkg.go.dev/badge/github.com/lachlanharrisdev/gonetsim)](https://pkg.go.dev/github.com/lachlanharrisdev/gonetsim)

GoNetSim is a lightweight and highly scriptable network simulator for malware 
analysis. 

<img src=".github/logo_transparent.png" width=300/>

It provides a streamlined Lua scripting system to simulate network protocols
that malware (and other software) expect to see when attempting arbitrary
network connections. Combined with a core focus on extensive documentation,
low-footprint and granular customisation, GoNetSim is an advanced tool essential
for traditional and AI-assisted malware analysis.

## Install

Download the archive for your platform from [Releases](https://github.com/lachlanharrisdev/gonetsim/releases), or build from source:

```sh
go build ./cmd/gonetsim
```

A container image can be built locally with `ko` (see `docker-compose.yml`).

## Usage

Basic documentation can be accessed embedded within the tool through the `docs`
command, which will guide you further through topics you wish to explore:
```sh
gonetsim docs
```

Every positional argument is a listener spec in the form `handler@addr[/tcp|/udp]`.

```sh
gonetsim handlers/smtp.lua@:2525 --pcap case.pcapng
gonetsim echo@:8443 --tls --tls-keylog keys.log
gonetsim handlers/irc.lua@:6667 sink@:9999/udp --log-level debug
```

The full list of flags can be found with the help command, i.e.:

```sh
gonetsim help
gonetsim help <command>
```

## Agents

GoNetSim ships an [Agent Skill](https://agentskills.io) in `skills/gonetsim/`,
which includes installation, usage, and a copy of the full documentation.

## Development

Please see [CONTRIBUTING.md](https://github.com/lachlanharrisdev/gonetsim/blob/main/.github/CONTRIBUTING.md)

## License

Licensed under Apache 2.0. See [LICENSE](LICENSE).
