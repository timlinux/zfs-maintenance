# Pre-commit Hooks Configuration

This document describes the comprehensive pre-commit hooks setup for ZFS Status Panel, ensuring code quality, security, and consistency before every commit.

## Overview

The project uses [pre-commit](https://pre-commit.com/) framework with a comprehensive set of hooks that automatically check and fix common issues before code
is committed. This ensures consistent code quality and prevents common mistakes from entering the repository.

## Quick Setup

```bash
# Enter development environment
nix develop

# Install pre-commit hooks
make setup
# or manually:
pre-commit install
pre-commit install --hook-type commit-msg

# Test all hooks
make pre-commit-run
```

## Available Hooks

### 🔧 **Go Language Checks**

| Hook | Description | Auto-fix |
|------|-------------|----------|
| `go-fmt` | Format Go code with gofmt | ✅ |
| `go-imports` | Organize imports with goimports | ✅ |
| `go-vet` | Static analysis with go vet | ❌ |
| `go-mod-tidy` | Clean up go.mod and go.sum | ✅ |
| `go-test` | Run all tests | ❌ |
| `golangci-lint` | Comprehensive Go linting | ❌ |

### 🔒 **Security Scanning**

| Hook | Description | Auto-fix |
|------|-------------|----------|
| `detect-secrets` | Scan for API keys, passwords, etc. | ❌ |
| `gosec-scan` | Go security vulnerability scanning | ❌ |

### 📄 **License & Legal**

| Hook | Description | Auto-fix |
|------|-------------|----------|
| `check-license-headers` | Ensure Go files have license headers | ✅ |

### 📚 **Documentation**

| Hook | Description | Auto-fix |
|------|-------------|----------|
| `markdownlint` | Lint Markdown files | ✅ |
| `typos` | Spell check source and docs | ❌ |
| `check-links` | Validate links in documentation | ❌ |

### 🎨 **Code Formatting**

| Hook | Description | Auto-fix |
|------|-------------|----------|
| `trailing-whitespace` | Remove trailing whitespace | ✅ |
| `end-of-file-fixer` | Ensure files end with newline | ✅ |
| `nixpkgs-fmt` | Format Nix files | ✅ |

### 🔍 **File Validation**

| Hook | Description | Auto-fix |
|------|-------------|----------|
| `check-yaml` | Validate YAML syntax | ❌ |
| `check-toml` | Validate TOML syntax | ❌ |
| `check-json` | Validate JSON syntax | ❌ |
| `check-merge-conflict` | Detect merge conflict markers | ❌ |
| `check-added-large-files` | Prevent large files (>1MB) | ❌ |

### 🛠️ **Shell Scripts**

| Hook | Description | Auto-fix |
|------|-------------|----------|
| `shellcheck` | Lint shell scripts | ❌ |
| `check-executables-have-shebangs` | Ensure scripts have shebangs | ❌ |

### 📝 **Git Commit**

| Hook | Description | Auto-fix |
|------|-------------|----------|
| `conventional-pre-commit` | Validate conventional commit format | ❌ |

### 🔧 **Custom Checks**

| Hook | Description | Auto-fix |
|------|-------------|----------|
| `check-file-permissions` | Ensure secure file permissions | ✅ |
| `go-no-replacement` | No replace directives in go.mod | ❌ |
| `go-mod-version` | Check Go version consistency | ❌ |

## Configuration Files

### `.pre-commit-config.yaml`

Main configuration file defining all hooks and their settings.

### `.golangci.yml`

Comprehensive Go linting configuration with 30+ enabled linters.

### `.typos.toml`

Spell checker configuration with ZFS-specific terminology.

### `.markdownlint.json`

Markdown linting rules and formatting preferences.

### `.secrets.baseline`

Baseline file for secret detection to prevent false positives.

### `.editorconfig`

Editor configuration for consistent formatting across IDEs.

## Commit Message Format

This project uses [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Types

- `feat`: New features
- `fix`: Bug fixes
- `docs`: Documentation changes
- `style`: Code formatting
- `refactor`: Code restructuring
- `perf`: Performance improvements
- `test`: Test changes
- `chore`: Maintenance tasks
- `ci`: CI/CD changes

### Scopes

- `ui`: User interface
- `zfs`: ZFS logic
- `maintenance`: Maintenance operations
- `docs`: Documentation
- `config`: Configuration
- `ci`: CI/CD
- `deps`: Dependencies

### Examples

```bash
feat(ui): add real-time pool status indicators
fix(zfs): handle edge case in pool parsing
docs: update installation instructions
style: format code with gofmt
```

## Manual Commands

```bash
# Run all hooks on all files
pre-commit run --all-files

# Run specific hook
pre-commit run go-fmt --all-files

# Run specific hook on staged files
pre-commit run golangci-lint

# Update hook versions
pre-commit autoupdate

# Skip hooks for emergency commits (NOT recommended)
git commit --no-verify
```

## IDE Integration

### VS Code

Install the [pre-commit extension](https://marketplace.visualstudio.com/items?itemName=ms-python.black-formatter) for automatic hook execution.

### Vim/Neovim

Add to your config:

```vim
autocmd BufWritePre * lua vim.lsp.buf.format()
```

### GoLand/IntelliJ

Configure external tools to run specific hooks on save.

## Troubleshooting

### Hook Fails

1. Check the error message
2. Fix the issue manually
3. Stage the changes
4. Commit again

### Missing Dependencies

```bash
# Ensure you're in Nix environment
nix develop

# Reinstall hooks
pre-commit uninstall
pre-commit install
```

### Performance Issues

```bash
# Use fast linting for development
golangci-lint run --fast

# Skip slow hooks during development
SKIP=go-test,gosec-scan git commit
```

### False Positives

Add patterns to configuration files:

- `.typos.toml` - spell check exceptions
- `.secrets.baseline` - known safe "secrets"
- `.golangci.yml` - Go lint exclusions

## CI Integration

Pre-commit hooks also run in GitHub Actions:

```yaml
- name: Run pre-commit
  uses: pre-commit/action@v3.0.0
```

Hooks marked as `skip: [hook-name]` in CI configuration are too slow for CI but still run locally.

## Best Practices

### During Development

1. **Commit early and often** - hooks catch issues early
2. **Fix hook failures immediately** - don't ignore warnings
3. **Use `make setup`** for new contributors
4. **Run `make pre-commit-run`** before pushing

### For Contributors

1. **Test hooks locally** before submitting PRs
2. **Follow conventional commit format**
3. **Add tests** for new functionality
4. **Update documentation** for user-facing changes

### For Maintainers

1. **Keep hooks updated** with `pre-commit autoupdate`
2. **Review hook configurations** periodically
3. **Add new hooks** as project needs evolve
4. **Monitor CI performance** and adjust skip lists

## Hook Development

### Adding New Hooks

1. Add to `.pre-commit-config.yaml`:

```yaml
- repo: local
  hooks:
    - id: my-custom-hook
      name: 'My Custom Check'
      entry: scripts/my-check.sh
      language: script
      files: \.go$
```

1. Create script in `scripts/`:

```bash
#!/usr/bin/env bash
set -euo pipefail

echo "🔍 Running custom check..."
# Your validation logic here
```

1. Test the hook:

```bash
pre-commit run my-custom-hook --all-files
```

### Script Guidelines

- Use `#!/usr/bin/env bash` shebang
- Set `set -euo pipefail` for safety
- Provide helpful output with emojis
- Exit with non-zero code on failure
- Auto-fix issues when possible

## Performance Optimization

### Faster Development Cycle

```bash
# Skip slow hooks during development
export SKIP=go-test,gosec-scan,check-links

# Use fast linting
export GOLANGCI_LINT_ARGS="--fast"
```

### Parallel Execution

Pre-commit automatically runs compatible hooks in parallel for faster execution.

## Security Considerations

### Secret Detection

- All commits are scanned for API keys, passwords, tokens
- `.secrets.baseline` maintains known false positives
- **Never commit real secrets** - use environment variables

### File Permissions

- Scripts are automatically made executable
- Sensitive files are checked for world-writable permissions
- Configuration files maintain secure permissions

### Dependency Scanning

- Go dependencies are checked with `gosec`
- Security updates are included in automated dependency updates

---

This comprehensive pre-commit setup ensures high code quality, security, and consistency across the ZFS Status Panel codebase. All contributors should follow these guidelines to maintain project standards.
