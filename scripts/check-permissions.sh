#!/usr/bin/env bash
set -euo pipefail

# Check file permissions for security
echo "🔒 Checking file permissions..."

# Files that should not be executable
readonly_files=(
    "*.go"
    "*.md"
    "*.yml"
    "*.yaml"
    "*.toml"
    "*.json"
    "*.txt"
    "*.nix"
    "go.mod"
    "go.sum"
    "LICENSE"
    ".gitignore"
    ".pre-commit-config.yaml"
)

# Files that should be executable
executable_files=(
    "scripts/*.sh"
    "*.sh"
)

exit_code=0

# Check that readonly files are not executable
for pattern in "${readonly_files[@]}"; do
    while IFS= read -r -d '' file; do
        if [[ -x "$file" ]]; then
            echo "❌ File should not be executable: $file"
            chmod -x "$file"
            echo "🔧 Fixed permissions for: $file"
        fi
    done < <(find . -name "$pattern" -print0 2>/dev/null || true)
done

# Check that script files are executable
for pattern in "${executable_files[@]}"; do
    while IFS= read -r -d '' file; do
        if [[ ! -x "$file" ]]; then
            echo "❌ Script should be executable: $file"
            chmod +x "$file"
            echo "🔧 Made executable: $file"
        fi
    done < <(find . -name "$pattern" -print0 2>/dev/null || true)
done

# Check for world-writable files
if find . -type f -perm -002 | grep -q .; then
    echo "❌ Found world-writable files:"
    find . -type f -perm -002
    exit_code=1
fi

# Check for files with unusual permissions
if find . -type f -perm -004000 -o -perm -002000 | grep -q .; then
    echo "❌ Found files with setuid/setgid permissions:"
    find . -type f -perm -004000 -o -perm -002000
    exit_code=1
fi

if [[ $exit_code -eq 0 ]]; then
    echo "✅ File permissions check passed"
fi

exit $exit_code
