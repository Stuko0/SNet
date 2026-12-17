# SNet

[![Go Version](https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square)](https://go.dev/)
[![License](https://img.shields.io/badge/license-Apache--2.0-green?style=flat-square)](LICENSE)
[![Build](https://img.shields.io/github/actions/workflow/status/Stuko0/SNet/ci.yml?branch=main&style=flat-square)](https://github.com/Stuko0/SNet/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Stuko0/SNet?style=flat-square)](https://github.com/Stuko0/SNet/releases)

SNet is a terminal user interface for managing NetworkManager connections, written in Go.

It is built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lipgloss](https://github.com/charmbracelet/lipgloss). It lets you scan Wi-Fi networks, manage saved connections, configure VPNs and control hotspots from the terminal.

## Terminal font

The interface uses icons from [Nerd Fonts](https://www.nerdfonts.com/) through [go-nf](https://github.com/lrstanley/go-nf). Install a Nerd Font patched font, for example FiraCode Nerd Font or Hack Nerd Font, and select it in your terminal emulator to render icons correctly.

## Features

- Dashboard: real-time network status including connectivity, IP, gateway, DNS and signal strength.
- Wi-Fi manager: scan networks, inspect signal strength and security, and connect with a password.
- Saved connections: view, edit and delete known networks.
- VPN manager: list, add and connect or disconnect VPNs (OpenVPN, WireGuard, L2TP and SSTP).
- Hotspot: create and control Wi-Fi hotspots with a custom SSID and password.
- Keyboard-driven interface with tabbed navigation, status colors and a responsive layout.

## Installation

### Prerequisites

- NetworkManager (`nmcli`), preinstalled on Fedora, Ubuntu and Arch.
- Go 1.26 or newer to build from source.

### From source

```bash
git clone https://github.com/Stuko0/SNet.git
cd SNet
go build -o snet ./cmd/snet/
sudo cp snet /usr/local/bin/
```

### From releases

Download the latest binary from the [Releases page](https://github.com/Stuko0/SNet/releases), or build from source using the instructions above.

## Usage

```bash
snet
```

The interface language follows the operating system locale (`LC_ALL`, `LC_MESSAGES`, `LANG`, then `LANGUAGE`). Spanish locales (`es_*`) select Spanish; any other locale selects English. To force a language for a single run:

```bash
LC_ALL=en_US.UTF-8 snet
LC_ALL=es_ES.UTF-8 snet
```

### Keybindings

| Key | Action |
|-----|--------|
| `Tab` / `Shift+Tab` | Navigate tabs |
| `Up` / `Down` or `k` / `j` | Navigate lists |
| `Enter` | Select or connect |
| `r` | Refresh or rescan |
| `e` | Edit connection |
| `d` | Delete connection |
| `Ctrl+n` | New network, VPN or hotspot |
| `?` | Help |
| `Ctrl+q` or `q` | Quit |

## Project structure

```text
SNet/
├── cmd/
│   └── snet/
│       └── main.go             Application entry point
├── internal/
│   ├── config/                 Persistent configuration (TOML)
│   ├── i18n/                   Locale detection and translations
│   ├── icons/                  Nerd Font icon constants
│   ├── network/                NetworkManager interaction layer
│   │   ├── types.go            Domain types and client interface
│   │   ├── nmcli.go            nmcli command execution and parsing
│   │   ├── wifi.go             Wi-Fi scan and connect
│   │   ├── connection.go       Connection CRUD
│   │   ├── vpn.go              VPN management
│   │   └── hotspot.go          Hotspot create and control
│   └── tui/                    Terminal UI layer
│       ├── app.go              Main Bubble Tea model
│       ├── keys.go             Keybinding definitions
│       ├── theme/
│       │   └── theme.go        Colors and Lipgloss styles
│       └── views/
│           ├── dashboard.go    Status overview
│           ├── wifilist.go     Wi-Fi scanning and connection
│           ├── saved.go        Saved connections
│           ├── vpnlist.go      VPN management
│           ├── hotspot.go      Hotspot control
│           └── editor.go       Generic connection editor
├── .github/
│   ├── dependabot.yml
│   ├── CODEOWNERS
│   ├── ISSUE_TEMPLATE/
│   └── workflows/
│       ├── ci.yml
│       └── release.yml
├── LICENSE                     Apache 2.0
├── CONTRIBUTING.md
├── SECURITY.md
└── README.md
```

## Development

```bash
go test ./...
go vet ./...
go build -o snet ./cmd/snet/
go install ./cmd/snet/
```

## License

Apache 2.0. See [LICENSE](LICENSE).

Built by [Stuko0](https://github.com/Stuko0).
