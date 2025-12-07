# ZFS Status Panel

[![CI](https://github.com/your-username/zfs-status-panel/workflows/CI/badge.svg)](https://github.com/your-username/zfs-status-panel/actions)
[![PR Checks](https://github.com/your-username/zfs-status-panel/workflows/PR%20Quality%20Checks/badge.svg)](https://github.com/your-username/zfs-status-panel/actions)
[![Nix CI](https://github.com/your-username/zfs-status-panel/workflows/Nix%20CI/badge.svg)](https://github.com/your-username/zfs-status-panel/actions)
[![Release](https://github.com/your-username/zfs-status-panel/workflows/Release/badge.svg)](https://github.com/your-username/zfs-status-panel/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/your-username/zfs-status-panel)](https://goreportcard.com/report/github.com/your-username/zfs-status-panel)
[![codecov](https://codecov.io/gh/your-username/zfs-status-panel/branch/main/graph/badge.svg)](https://codecov.io/gh/your-username/zfs-status-panel)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/github/go-mod/go-version/your-username/zfs-status-panel)](https://golang.org/)
[![Pre-commit](https://img.shields.io/badge/pre--commit-enabled-brightgreen?logo=pre-commit)](https://github.com/pre-commit/pre-commit)
[![Security: gosec](https://img.shields.io/badge/security-gosec-blue)](https://github.com/securecodewarrior/gosec)

> **Monitor. Maintain. Master your ZFS infrastructure.**

A powerful, terminal-based monitoring and maintenance tool for ZFS. See the [full documentation](.github/README.md) for detailed information.

## 📥 Downloads

### Latest Release

[![Latest Release](https://img.shields.io/github/v/release/your-username/zfs-status-panel?include_prereleases&style=for-the-badge)](https://github.com/your-username/zfs-status-panel/releases/latest)

| Platform | Architecture | Download |
|----------|-------------|----------|
| **Linux** | x86_64 | [![Linux x64](https://img.shields.io/badge/Linux-x86__64-blue?logo=linux)](https://github.com/your-username/zfs-status-panel/releases/latest/download/zfs-status-panel-linux-amd64.tar.gz) |
| **Linux** | ARM64 | [![Linux ARM64](https://img.shields.io/badge/Linux-ARM64-blue?logo=linux)](https://github.com/your-username/zfs-status-panel/releases/latest/download/zfs-status-panel-linux-arm64.tar.gz) |
| **macOS** | Intel | [![macOS Intel](https://img.shields.io/badge/macOS-Intel-black?logo=apple)](https://github.com/your-username/zfs-status-panel/releases/latest/download/zfs-status-panel-darwin-amd64.tar.gz) |
| **macOS** | Apple Silicon | [![macOS ARM](https://img.shields.io/badge/macOS-Apple_Silicon-black?logo=apple)](https://github.com/your-username/zfs-status-panel/releases/latest/download/zfs-status-panel-darwin-arm64.tar.gz) |
| **Nix** | Multi-platform | [![Nix](https://img.shields.io/badge/Nix-Multi--platform-5277C3?logo=nixos)](https://github.com/your-username/zfs-status-panel/releases/latest/download/zfs-status-panel-nix-linux-x86_64.tar.gz) |

### Development Builds

Latest development artifacts from the main branch:

[![Build Artifacts](https://img.shields.io/badge/Build%20Artifacts-Latest-green?style=for-the-badge)](https://github.com/your-username/zfs-status-panel/actions/workflows/ci.yml)

- **CI Builds**: [Download from latest CI run](https://github.com/your-username/zfs-status-panel/actions/workflows/ci.yml?query=branch%3Amain+is%3Asuccess)
- **Nix Builds**: [Download from Nix CI](https://github.com/your-username/zfs-status-panel/actions/workflows/nix-ci.yml?query=branch%3Amain+is%3Asuccess)

## Quick Start

```bash
# Using Nix (recommended)
nix run .#build
sudo ./build/zfs-status-panel

# Using Make
make nix-build
sudo ./build/zfs-status-panel

# Manual Go build
make build
sudo ./build/zfs-status-panel

# Install from release
curl -L https://github.com/your-username/zfs-status-panel/releases/latest/download/zfs-status-panel-linux-amd64.tar.gz | tar xz
sudo ./zfs-status-panel-linux-amd64
```

## Features

- 📊 Real-time ZFS pool monitoring
- 🔍 Health indicators and error tracking
- 🔧 Interactive maintenance operations
- 🖥️ Beautiful terminal interface
- 📦 Nix-powered development environment

**Navigate:** `Tab` • **Refresh:** `r` • **Scrub:** `s` • **Trim:** `t` • **Quit:** `q`

---

📚 **[Full Documentation](.github/README.md)** | 🔨 **[Build Guide](.github/docs/BUILD.md)** | 🐛 **[Report Issue](.github/ISSUE_TEMPLATE/bug_report.md)** | 💡 **[Feature Request](.github/ISSUE_TEMPLATE/feature_request.md)**
