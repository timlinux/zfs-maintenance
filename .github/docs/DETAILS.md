# ZFS Status Panel - Detailed Documentation

A comprehensive ZFS monitoring and maintenance tool built with Go and Bubble Tea, providing real-time status reporting, health indicators, and maintenance utilities for ZFS filesystems.

## Features

- **Real-time Monitoring**: Live updates of ZFS pool status, health metrics, and I/O statistics
- **Health Indicators**: Visual status indicators for pool health, errors, and scrub status
- **Maintenance Tools**: Built-in utilities for scrubbing, trimming, and pool maintenance
- **Interactive UI**: Terminal-based interface with tabbed navigation and keyboard controls
- **Nix Integration**: Complete development environment setup with Nix flakes

## Screenshots

The application provides four main views:

1. **Overview**: Summary of all pools and system status
2. **Pools**: Detailed pool information with maintenance controls
3. **Filesystems**: ZFS filesystem usage and mount points
4. **Maintenance**: Maintenance operations and pool management

## Requirements

- Linux system with ZFS installed
- Go 1.21 or later (handled by Nix flake)
- Root privileges for maintenance operations
- Nix (for development environment)

## Quick Start

### Using Nix (Recommended)

1. Clone the repository:

   ```bash
   git clone <repository-url>
   cd zfs-status-panel
   ```

2. Enter the development environment:

   ```bash
   nix develop
   ```

3. Build and run:

   ```bash
   make build
   sudo ./build/zfs-status-panel
   ```

### Manual Installation

1. Install Go 1.21+
2. Install ZFS utilities
3. Build the application:

   ```bash
   go build -o zfs-status-panel .
   ```

4. Run with appropriate privileges:

   ```bash
   sudo ./zfs-status-panel
   ```

## Development

### Nix Development Environment

The project includes a comprehensive Nix flake that provides all necessary dependencies:

```bash
# Enter development shell
nix develop

# Available commands in dev environment:
make build     # Build the application
make run       # Run directly with go run
make test      # Run tests
make clean     # Clean build artifacts
make install   # Install to /usr/local/bin
make format    # Format Go code
make lint      # Run linting
make deps      # Update dependencies
```

### Project Structure

```
zfs-status-panel/
├── main.go                 # Application entry point
├── internal/
│   ├── models/
│   │   └── types.go       # Data structures
│   ├── zfs/
│   │   ├── monitor.go     # ZFS monitoring logic
│   │   └── maintenance.go # Maintenance operations
│   └── ui/
│       ├── model.go       # Bubble Tea model
│       ├── view.go        # UI rendering
│       └── tables.go      # Table components
├── flake.nix              # Nix development environment
├── go.mod                 # Go module definition
├── Makefile               # Build automation
└── README.md              # This file
```

## Usage

### Keyboard Controls

| Key           | Action                                    |
|---------------|-------------------------------------------|
| `Tab`         | Navigate to next tab                      |
| `Shift+Tab`   | Navigate to previous tab                  |
| `r`           | Refresh data immediately                  |
| `s`           | Start scrub on selected pool (Pools tab) |
| `t`           | Trim selected pool (Pools tab)           |
| `q`, `Ctrl+C` | Quit application                          |
| `↑`, `↓`      | Navigate table rows                       |

### Tabs Overview

#### 1. Overview Tab

- System-wide ZFS status summary
- Pool health at a glance
- I/O statistics
- Recent activity indicators

#### 2. Pools Tab

- Detailed pool status information
- Capacity usage with visual indicators
- Health metrics (read/write/checksum errors)
- Scrub status and progress
- Device information

#### 3. Filesystems Tab

- All ZFS filesystems and datasets
- Usage statistics
- Mount points
- Available space

#### 4. Maintenance Tab

- Pool maintenance operations
- Scrub management
- Trim operations
- Health status overview
- Maintenance history

## ZFS Commands Monitored

The application monitors and parses output from:

- `zpool status -v` - Pool health and device status
- `zfs list -H` - Filesystem information
- `zpool iostat -H` - I/O statistics
- `zpool list -H` - Pool capacity information

## Maintenance Operations

### Scrubbing

Scrubbing verifies data integrity by reading all data blocks and checking checksums:

```bash
# Start scrub (via UI or manually)
sudo zpool scrub <pool-name>

# Stop scrub
sudo zpool scrub -s <pool-name>
```

### Trimming

Trimming helps with SSD performance by informing the storage device which blocks are no longer in use:

```bash
# Trim pool (via UI or manually)
sudo zpool trim <pool-name>
```

### Error Clearing

Clear transient errors after resolving underlying issues:

```bash
# Clear errors (available via UI)
sudo zpool clear <pool-name>
```

## Building for Production

### With Nix

```bash
# Build the package
nix build

# The binary will be available in result/bin/
./result/bin/zfs-status-panel
```

### Manual Build

```bash
# Build optimized binary
go build -ldflags="-s -w" -o zfs-status-panel .

# Optional: Strip binary further
strip zfs-status-panel
```

## Configuration

The application uses sane defaults but can be customized:

### Update Intervals

- Data refresh: 5 seconds (automatic)
- Manual refresh: `r` key

### Privileges

The application requires root privileges for:

- Reading ZFS status information
- Performing maintenance operations (scrub, trim)
- Clearing pool errors

For read-only monitoring, you can run without root, but maintenance features will be disabled.

## Troubleshooting

### Permission Denied

```
Error: insufficient privileges: ZFS commands require root access
```

**Solution**: Run with `sudo` or as root user.

### ZFS Not Found

```
Error: failed to run zpool status: executable file not found
```

**Solution**: Ensure ZFS utilities are installed:

- Ubuntu/Debian: `apt install zfsutils-linux`
- RHEL/CentOS: `dnf install zfs`
- NixOS: Add `boot.supportedFilesystems = [ "zfs" ];` to configuration

### Build Issues

If you encounter build issues:

1. Ensure Go 1.21+ is installed
2. Run `go mod tidy` to clean dependencies
3. Check that all required system packages are available

### UI Display Issues

- Ensure terminal supports colors and has sufficient size (min 80x24)
- Some terminal emulators may have rendering issues with complex layouts

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/amazing-feature`
3. Make your changes
4. Run tests: `make test`
5. Format code: `make format`
6. Run linting: `make lint`
7. Commit changes: `git commit -m 'Add amazing feature'`
8. Push to branch: `git push origin feature/amazing-feature`
9. Open a Pull Request

### Development Guidelines

- Follow Go best practices and idioms
- Use `go fmt` for consistent formatting
- Add tests for new functionality
- Update documentation for user-facing changes
- Ensure the Nix flake builds successfully

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - Terminal UI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Style rendering
- [Bubbles](https://github.com/charmbracelet/bubbles) - UI components
- ZFS developers and community
