# Build Guide

This document explains the various ways to build the ZFS Status Panel application.

## 🔨 Build Methods

### 1. Nix Build (Recommended)

Multiple Nix build methods available:

```bash
# Method 1: Local build to ./build/ directory (recommended for development)
nix run .#build
sudo ./build/zfs-status-panel

# Method 2: Build and run Nix package directly
nix run
# Note: Requires sudo for ZFS access

# Method 3: Build Nix package for distribution
nix build
sudo ./result/bin/zfs-status-panel

# Method 4: Via Make wrapper
make nix-build
sudo ./build/zfs-status-panel
```

**Features:**

- ✅ Reproducible builds across environments
- ✅ Automatic dependency management
- ✅ Isolated build environment
- ✅ No system dependencies required
- ✅ Multiple deployment options

### 2. Standard Go Build

Traditional Go build method (requires Go toolchain):

```bash
# Via Make (creates build directory automatically)
make build

# Or direct Go command
mkdir -p build
go build -o build/zfs-status-panel .
```

**Requirements:**

- Go 1.21+ installed
- GCC compiler (for CGO)
- ZFS development headers (if using ZFS-specific features)

### 3. Development Environment

For active development with hot reloading:

```bash
# Enter Nix development shell
nix develop

# Or via Make
make dev
```

Inside the development shell:

```bash
# Run directly
go run .

# Build for testing
make build

# Run tests
go test ./...
```

## 📦 Build Output

All build methods create the binary in the same location:

```
build/zfs-status-panel
```

**Binary Information:**

- **Size**: ~5.3MB (statically linked)
- **Target**: Native architecture (linux/amd64, linux/arm64, etc.)
- **Dependencies**: Minimal (Go runtime + libc)

## 🚀 Running the Application

After building, run the application:

```bash
# From project root
./build/zfs-status-panel

# Or make it executable and run
chmod +x build/zfs-status-panel
sudo ./build/zfs-status-panel  # Requires root for ZFS commands
```

**Note**: The application requires elevated privileges to access ZFS information.

## 🧹 Cleaning Build Artifacts

```bash
# Remove build directory
make clean

# Or manually
rm -rf build/
```

## 🔧 Build Configuration

### Environment Variables

- `CGO_ENABLED=1`: Required for ZFS library integration
- `GOOS/GOARCH`: For cross-compilation (if needed)

### Go Build Flags

The default build uses:

```bash
go build -o build/zfs-status-panel .
```

For optimized production builds:

```bash
go build -ldflags="-s -w" -o build/zfs-status-panel .
```

Build flags:

- `-s`: Strip symbol table and debug info
- `-w`: Strip DWARF debug info
- `-trimpath`: Remove file system paths from executable

### Nix Build Customization

The Nix build is defined in `flake.nix` and can be customized by modifying the `apps.build` section.

Current configuration:

- Uses official Go from nixpkgs
- Includes GCC and pkg-config
- Sets up proper PATH and CGO environment
- Creates build directory automatically

## 📋 Build Verification

Verify your build works correctly:

```bash
# Check binary exists and is executable
ls -la build/zfs-status-panel

# Check it runs (may require sudo for ZFS access)
./build/zfs-status-panel --help

# Run tests
go test ./...
```

## 🐛 Troubleshooting

### Common Build Issues

1. **"gcc not found"**

   ```bash
   # Solution: Use Nix build or install build tools
   nix run .#build  # Recommended
   # OR
   sudo apt-get install build-essential  # Ubuntu/Debian
   ```

2. **"zfs headers not found"**

   ```bash
   # Solution: Install ZFS development packages
   sudo apt-get install libzfs-dev zfsutils-linux  # Ubuntu/Debian
   # OR use Nix build which handles this automatically
   ```

3. **"permission denied when running"**

   ```bash
   # Solution: Run with appropriate permissions
   sudo ./build/zfs-status-panel
   ```

4. **"module not found" errors**

   ```bash
   # Solution: Ensure Go modules are properly initialized
   go mod tidy
   go mod download
   ```

### Build Performance

- **Nix builds**: First build may be slow (downloading dependencies), subsequent builds are fast
- **Go builds**: Fast incremental compilation
- **Clean builds**: ~10-30 seconds depending on system

### Cross-Platform Builds

For building on different platforms:

```bash
# Linux ARM64
GOOS=linux GOARCH=arm64 go build -o build/zfs-status-panel-arm64 .

# macOS (if ZFS support exists)
GOOS=darwin GOARCH=amd64 go build -o build/zfs-status-panel-macos .
```

**Note**: ZFS availability varies by platform. Linux has the best support.

## 📚 Additional Resources

- [Go Build Documentation](https://golang.org/cmd/go/#hdr-Compile_packages_and_dependencies)
- [Nix Flakes Reference](https://nixos.wiki/wiki/Flakes)
- [ZFS Documentation](https://openzfs.github.io/openzfs-docs/)
- [Project README](../../README.md)
