# ZFS Status Panel

```
███████╗███████╗███████╗    ███████╗████████╗ █████╗ ████████╗██╗   ██╗███████╗
╚══███╔╝██╔════╝██╔════╝    ██╔════╝╚══██╔══╝██╔══██╗╚══██╔══╝██║   ██║██╔════╝
  ███╔╝ █████╗  ███████╗    ███████╗   ██║   ███████║   ██║   ██║   ██║███████╗
 ███╔╝  ██╔══╝  ╚════██║    ╚════██║   ██║   ██╔══██║   ██║   ██║   ██║╚════██║
███████╗██║     ███████║    ███████║   ██║   ██║  ██║   ██║   ╚██████╔╝███████║
╚══════╝╚═╝     ╚══════╝    ╚══════╝   ╚═╝   ╚═╝  ╚═╝   ╚═╝    ╚═════╝ ╚══════╝

██████╗  █████╗ ███████╗██╗  ██╗██████╗  ██████╗  █████╗ ██████╗ ██████╗
██╔══██╗██╔══██╗██╔════╝██║  ██║██╔══██╗██╔═══██╗██╔══██╗██╔══██╗██╔══██╗
██║  ██║███████║███████╗███████║██████╔╝██║   ██║███████║██████╔╝██║  ██║
██║  ██║██╔══██║╚════██║██╔══██║██╔══██╗██║   ██║██╔══██║██╔══██╗██║  ██║
██████╔╝██║  ██║███████║██║  ██║██████╔╝╚██████╔╝██║  ██║██║  ██║██████╔╝
╚═════╝ ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚═════╝  ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝╚═════╝
```

> **Monitor. Maintain. Master your ZFS infrastructure.**

ZFS Status Panel is a powerful, terminal-based monitoring and maintenance tool that transforms complex ZFS command-line operations into an intuitive,
real-time dashboard. Built with Go and Bubble Tea, it provides comprehensive health monitoring, interactive maintenance utilities, and beautiful
visualizations for your ZFS pools and filesystems—all from the comfort of your terminal.

## ⚡ Quick Start

```bash
# Clone and enter development environment
git clone <your-repo-url> && cd zfs-status-panel
nix develop

# Build and launch
make build
sudo ./build/zfs-status-panel
```

**That's it!** 🎉 Navigate with `Tab`, refresh with `r`, maintenance with `s`/`t`, quit with `q`.

---

## 🎯 Features at a Glance

| Feature | Description |
|---------|-------------|
| 📊 **Real-time Monitoring** | Live ZFS pool status, health metrics, and I/O statistics |
| 🔍 **Health Dashboard** | Visual indicators for pool health, errors, and scrub progress |
| 🔧 **Interactive Maintenance** | One-key scrubbing, trimming, and error clearing |
| 🖥️ **Terminal UI** | Beautiful, responsive interface with tabbed navigation |
| 📦 **Nix-Powered** | Zero-hassle development environment and deployment |

## 🏗️ System Requirements

- **OS**: Linux with ZFS support
- **Runtime**: Included in Nix flake (Go 1.21+)
- **Privileges**: Root access for maintenance operations
- **Environment**: Nix (recommended) or manual Go setup

## 📖 Navigation & Controls

| Key | Action | Context |
|-----|--------|---------|
| `Tab` / `Shift+Tab` | Switch between Overview/Pools/Filesystems/Maintenance | All tabs |
| `r` | Force refresh (auto-refreshes every 5s) | All tabs |
| `s` | Start scrub operation | Pools tab (selected pool) |
| `t` | Execute trim operation | Pools tab (selected pool) |
| `↑` / `↓` | Navigate table rows | Pools/Filesystems tabs |
| `q` / `Ctrl+C` | Exit application | All contexts |

## 🎨 Interface Overview

### 📈 **Overview Tab**

System-wide health summary with pool status, I/O statistics, and recent activity indicators.

### 🏊 **Pools Tab**

Interactive pool management with capacity usage, device health, scrub status, and maintenance controls.

### 📁 **Filesystems Tab**

Complete dataset overview showing usage statistics, mount points, and available space.

### 🔧 **Maintenance Tab**

Centralized maintenance operations with scrub management, trim scheduling, and health monitoring.

---

<div align="center">

**[⭐ Star us on GitHub](https://github.com/your-username/zfs-status-panel)** | **[🐛 Report Issues](https://github.com/your-username/zfs-status-panel/issues)** | **[💡 Feature Requests](https://github.com/your-username/zfs-status-panel/discussions)**

*Built with ❤️ using [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Nix](https://nixos.org/)*

</div>

---

## 📚 Additional Documentation

For comprehensive documentation including detailed installation instructions, development setup, troubleshooting guides, and contribution guidelines, see [DETAILS.md](DETAILS.md).
