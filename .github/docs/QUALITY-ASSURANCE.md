# Quality Assurance Process

This document outlines the comprehensive quality assurance process for ZFS Status Panel, including all automated checks, testing requirements, and PR acceptance criteria.

## Overview

Every pull request must pass a comprehensive suite of quality checks before being merged. These checks ensure code quality, security, consistency, and maintainability across the entire codebase.

## Quality Gates

### 🔒 **PR Acceptance Requirements**

All PRs must pass **100% of required checks** before merging:

| Check Category | Required | Description |
|---------------|----------|-------------|
| ✅ **Pre-commit Checks** | **Mandatory** | 40+ automated quality checks |
| ✅ **Go Quality & Security** | **Mandatory** | Linting, testing, security scanning |
| ✅ **License Compliance** | **Mandatory** | License headers and legal compliance |
| ✅ **Documentation Quality** | **Mandatory** | Markdown linting, spell checking |
| ✅ **Build Verification** | **Mandatory** | Multi-platform build testing |
| ✅ **Security Scanning** | **Mandatory** | Vulnerability and secret detection |

## Automated Checks

### 🔧 **Pre-commit Hooks (40+ Checks)**

Runs on every commit and PR:

**Go Code Quality:**

- `go-fmt` - Code formatting
- `go-imports` - Import organization
- `go-vet` - Static analysis
- `go-mod-tidy` - Module cleanup
- `go-test` - Unit tests
- `golangci-lint` - Comprehensive linting (30+ rules)

**Security & Compliance:**

- `detect-secrets` - API key/password detection
- `gosec-scan` - Security vulnerability scanning
- `check-license-headers` - License compliance
- `check-file-permissions` - File security

**Documentation:**

- `markdownlint` - Markdown formatting
- `typos` - Spell checking
- `check-links` - Link validation

**General Quality:**

- `trailing-whitespace` - Whitespace cleanup
- `end-of-file-fixer` - File ending consistency
- `check-yaml/json/toml` - Syntax validation
- `shellcheck` - Shell script linting

### 🧪 **Go Quality & Security**

**Multi-version Testing:**

- Go 1.21 and 1.22 compatibility
- Unit tests with race detection
- Code coverage reporting (80% target)

**Security Scanning:**

- `gosec` - Go security analyzer
- `trivy` - Dependency vulnerability scanner
- SARIF integration with GitHub Security tab

**Build Verification:**

- Multi-platform builds (Linux, macOS, Windows)
- Cross-compilation testing
- Binary execution validation

### 📄 **License Compliance**

**Automated Checks:**

- License headers in all Go files
- MIT license file validation
- Copyright year verification

**Manual Review:**

- New dependency license compatibility
- Third-party attribution requirements

### 📚 **Documentation Quality**

**Automated Validation:**

- Markdown linting with 20+ rules
- Spell checking with technical dictionary
- Link validation (internal and external)
- Table of contents consistency

### 🔒 **Security Requirements**

**Vulnerability Scanning:**

- Dependency security analysis
- Container image scanning (if applicable)
- Secret detection with baseline management

**Security Best Practices:**

- No hardcoded secrets or credentials
- Secure file permissions
- Input validation verification

## Status Badges

The README displays real-time status of all quality checks:

```markdown
[![CI](https://github.com/user/repo/workflows/CI/badge.svg)](...)
[![PR Checks](https://github.com/user/repo/workflows/PR%20Quality%20Checks/badge.svg)](...)
[![codecov](https://codecov.io/gh/user/repo/branch/main/graph/badge.svg)](...)
[![Go Report Card](https://goreportcard.com/badge/github.com/user/repo)](...)
[![Security: gosec](https://img.shields.io/badge/security-gosec-blue)](...)
[![Pre-commit](https://img.shields.io/badge/pre--commit-enabled-brightgreen)](...)
```

## Branch Protection Rules

### **Main Branch Protection**

**Required Status Checks:**

- PR Quality Gate ✅
- Pre-commit Quality Checks ✅
- Go Quality & Security (1.21) ✅
- Go Quality & Security (1.22) ✅
- License Compliance ✅
- Documentation Quality ✅
- Build Verification (ubuntu-latest) ✅
- Build Verification (macos-latest) ✅
- Nix Build Check ✅
- Security Scanning ✅

**Additional Requirements:**

- 1 required approving review
- Dismiss stale reviews on push
- Up-to-date branches required
- No force pushes allowed
- No deletions allowed

### **Develop Branch Protection**

**Required Status Checks:**

- PR Quality Gate ✅
- Pre-commit Quality Checks ✅
- Go Quality & Security (1.21) ✅
- License Compliance ✅
- Build Verification (ubuntu-latest) ✅

**Additional Requirements:**

- 1 required approving review
- Up-to-date branches required

## Quality Metrics

### **Code Coverage**

- **Target**: 80% test coverage
- **Reporting**: Codecov.io integration
- **Enforcement**: Warning on coverage decrease
- **Exclusions**: Generated code, vendor directories

### **Security Metrics**

- **0 high/critical vulnerabilities** allowed
- **Dependency scanning** on all changes
- **Secret detection** baseline maintained
- **SARIF integration** with GitHub Security

### **Performance Benchmarks**

- **Build time**: < 5 minutes on CI
- **Test execution**: < 2 minutes
- **Pre-commit hooks**: < 30 seconds

## Developer Workflow

### **Local Development**

```bash
# Set up quality checks
make setup

# Run all checks locally
make pre-commit-run

# Quick development cycle
export SKIP=go-test,gosec-scan  # Skip slow checks
git commit

# Full validation before PR
unset SKIP
make pre-commit-run
```

### **PR Submission**

1. **Create feature branch** from `develop`
2. **Implement changes** with tests
3. **Run local checks** with `make pre-commit-run`
4. **Submit PR** against `develop` or `main`
5. **Address review feedback** and re-run checks
6. **Merge** after all checks pass

### **Emergency Fixes**

For critical production issues:

1. **Create hotfix branch** from `main`
2. **Implement minimal fix** with tests
3. **Use draft PR** to run checks without blocking
4. **Add `run-checks` label** to force validation
5. **Fast-track review** with maintainer approval

## Troubleshooting

### **Common Check Failures**

**Go Formatting Issues:**

```bash
# Fix locally
make format
git add . && git commit --amend
```

**Test Failures:**

```bash
# Run tests with verbose output
go test -v ./...

# Run specific test
go test -v ./internal/zfs -run TestParseSize
```

**Security Issues:**

```bash
# Check security vulnerabilities
gosec ./...

# Update dependencies
go get -u ./...
go mod tidy
```

**Documentation Issues:**

```bash
# Fix markdown linting
markdownlint --fix *.md

# Check spelling
typos --write-changes
```

### **Skip Checks (Emergency Only)**

```bash
# Skip all pre-commit hooks (NOT RECOMMENDED)
git commit --no-verify

# Skip specific hooks
SKIP=go-test,check-links git commit

# Force merge (Admins only, NOT RECOMMENDED)
# Requires temporarily disabling branch protection
```

### **CI Debug**

**Check Workflow Logs:**

1. Go to Actions tab
2. Click on failed workflow
3. Expand failed job section
4. Review error messages

**Re-run Failed Checks:**

1. Push empty commit: `git commit --allow-empty -m "retrigger CI"`
2. Or click "Re-run failed jobs" in GitHub UI

## Maintenance

### **Updating Quality Standards**

**Pre-commit Hooks:**

```bash
# Update all hook versions
pre-commit autoupdate

# Test updated hooks
pre-commit run --all-files
```

**Go Linting Rules:**

- Update `.golangci.yml` configuration
- Test with `golangci-lint run`
- Document rule changes in PR

**Security Baselines:**

```bash
# Update secrets baseline
detect-secrets scan --baseline .secrets.baseline

# Review and commit changes
git add .secrets.baseline
```

### **Performance Optimization**

**CI Optimization:**

- Cache pre-commit environments
- Parallelize independent checks
- Skip redundant checks in development

**Local Development:**

- Use `SKIP` environment variable
- Enable fast linting mode
- Run subset of tests during development

## Metrics and Reporting

### **Quality Dashboard**

Track quality metrics over time:

- **Test coverage trends**
- **Build success rates**
- **Security vulnerability counts**
- **Code review cycle times**
- **Check failure frequencies**

### **Quality Reports**

**Weekly Quality Report:**

- Coverage statistics
- Security scan results
- Failed check analysis
- Performance benchmarks

**Release Quality Metrics:**

- All checks pass rate: 100%
- Security vulnerabilities: 0 high/critical
- Test coverage: >80%
- Documentation completeness: 100%

---

This comprehensive quality assurance process ensures that ZFS Status Panel maintains high standards of code quality, security, and maintainability while providing fast feedback to developers.
