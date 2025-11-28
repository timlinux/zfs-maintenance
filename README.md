# ZFS Status Panel

[![CI](https://github.com/your-username/zfs-status-panel/workflows/CI/badge.svg)](https://github.com/your-username/zfs-status-panel/actions)
[![Release](https://github.com/your-username/zfs-status-panel/workflows/Release/badge.svg)](https://github.com/your-username/zfs-status-panel/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/your-username/zfs-status-panel)](https://goreportcard.com/report/github.com/your-username/zfs-status-panel)

> **Monitor. Maintain. Master your ZFS infrastructure.**

A powerful, terminal-based monitoring and maintenance tool for ZFS. See the [full documentation](.github/README.md) for detailed information.

## Quick Start

```bash
# Using Nix (recommended)
nix develop
make build
sudo ./build/zfs-status-panel

# Manual installation
go build -o zfs-status-panel .
sudo ./zfs-status-panel
```

## Features

- 📊 Real-time ZFS pool monitoring
- 🔍 Health indicators and error tracking  
- 🔧 Interactive maintenance operations
- 🖥️ Beautiful terminal interface
- 📦 Nix-powered development environment

**Navigate:** `Tab` • **Refresh:** `r` • **Scrub:** `s` • **Trim:** `t` • **Quit:** `q`

---

📚 **[Full Documentation](.github/README.md)** | 🐛 **[Report Issue](.github/ISSUE_TEMPLATE/bug_report.md)** | 💡 **[Feature Request](.github/ISSUE_TEMPLATE/feature_request.md)**