# Contributing to ZFS Status Panel

Thank you for your interest in contributing to ZFS Status Panel! 🎉

## 🚀 Quick Start for Contributors

### Prerequisites

- [Nix](https://nixos.org/download.html) (recommended) or Go 1.21+
- ZFS-enabled system for testing
- Git

### Setting Up Development Environment

```bash
# Clone the repository
git clone https://github.com/your-username/zfs-status-panel.git
cd zfs-status-panel

# Enter development environment (Nix)
nix develop

# Or manual setup
go mod download
```

### Building and Testing

```bash
# Build
make build

# Run tests
make test

# Run linting
make lint

# Format code
make format
```

## 📋 How to Contribute

### 1. 🐛 Reporting Bugs

- Use the [bug report template](.github/ISSUE_TEMPLATE/bug_report.md)
- Include ZFS configuration details
- Provide reproduction steps
- Check for existing issues first

### 2. 💡 Suggesting Features

- Use the [feature request template](.github/ISSUE_TEMPLATE/feature_request.md)
- Explain the use case and benefits
- Consider ZFS compatibility requirements
- Discuss UI/UX implications

### 3. 🔧 Code Contributions

#### Branch Strategy

- `main`: Stable releases
- `develop`: Integration branch for new features
- `feature/issue-123-description`: Feature branches
- `bugfix/issue-456-description`: Bug fix branches

#### Pull Request Process

1. Fork the repository
2. Create a feature branch from `develop`
3. Make your changes
4. Write/update tests
5. Update documentation
6. Submit a pull request

## 🎯 Development Guidelines

### Code Style

- Follow Go best practices and idioms
- Use `go fmt` for formatting
- Run `golangci-lint` before submitting
- Add comments for complex logic
- Keep functions focused and testable

### Testing

- Write unit tests for new functionality
- Test with real ZFS pools when possible
- Include error case testing
- Aim for good test coverage

### Documentation

- Update README for user-facing changes
- Add inline comments for complex code
- Update help text and command descriptions
- Include usage examples

### UI/UX Guidelines

- Maintain consistent keyboard navigation
- Use color coding for status indicators
- Ensure responsive design for different terminal sizes
- Follow accessibility best practices

## 🏗️ Project Structure

```
zfs-status-panel/
├── .github/               # GitHub templates and workflows
├── internal/
│   ├── models/           # Data structures
│   ├── zfs/              # ZFS operations and parsing
│   └── ui/               # Bubble Tea UI components
├── main.go               # Application entry point
├── flake.nix             # Nix development environment
└── Makefile              # Build automation
```

## 🧪 Testing Guidelines

### Unit Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package
go test ./internal/zfs
```

### Integration Tests

Test with actual ZFS pools when possible:

- Create test pools with `zpool create`
- Test error conditions safely
- Clean up test resources

### UI Testing

- Test in different terminal sizes
- Verify keyboard navigation
- Test with various ZFS configurations
- Check color rendering

## 📚 ZFS Knowledge Requirements

### Essential ZFS Commands

Contributors should be familiar with:

- `zpool status` - Pool health and configuration
- `zfs list` - Dataset information
- `zpool iostat` - I/O statistics
- `zpool scrub` - Data integrity checking
- `zpool trim` - SSD optimization

### ZFS Concepts

- Pools, vdevs, and datasets
- RAID-Z configurations
- Scrubbing and resilvering
- Snapshots and clones
- Compression and deduplication

## 🔍 Code Review Checklist

### For Reviewers

- [ ] Code follows Go best practices
- [ ] Tests are comprehensive and pass
- [ ] Documentation is updated
- [ ] No breaking changes (or properly documented)
- [ ] Security implications considered
- [ ] Performance impact assessed
- [ ] ZFS compatibility verified

### For Contributors

- [ ] Self-review completed
- [ ] Tests written and passing
- [ ] Documentation updated
- [ ] No merge conflicts
- [ ] Commit messages are clear
- [ ] Branch is up to date with develop

## 🚢 Release Process

### Version Numbering

We follow [Semantic Versioning](https://semver.org/):

- `MAJOR.MINOR.PATCH`
- Breaking changes increment MAJOR
- New features increment MINOR
- Bug fixes increment PATCH

### Release Checklist

1. Update version in `flake.nix`
2. Update CHANGELOG.md
3. Create release tag
4. GitHub Actions handles the rest

## 🤝 Community Guidelines

### Code of Conduct

- Be respectful and inclusive
- Focus on constructive feedback
- Help newcomers learn
- Celebrate contributions

### Communication

- Use GitHub issues for bug reports and features
- Use discussions for questions and ideas
- Be clear and concise in communications
- Provide context and examples

## 💝 Recognition

Contributors are recognized in:

- GitHub contributors list
- Release notes for significant contributions
- Special mentions for first-time contributors

## 📞 Getting Help

- 💬 [GitHub Discussions](https://github.com/your-username/zfs-status-panel/discussions)
- 📖 [Documentation](.github/README.md)
- 🐛 [Issues](https://github.com/your-username/zfs-status-panel/issues)

## 🙏 Thank You

Every contribution makes ZFS Status Panel better for the entire community. Whether you're fixing a typo, reporting a bug, or adding a major feature, your help is appreciated!

---

*For questions about this contributing guide, please open a discussion or issue.*
