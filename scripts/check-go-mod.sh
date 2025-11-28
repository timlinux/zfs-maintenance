#!/usr/bin/env bash
set -euo pipefail

# Check go.mod for common issues
echo "📦 Checking go.mod..."

exit_code=0

if [[ ! -f "go.mod" ]]; then
    echo "❌ go.mod file not found"
    exit 1
fi

# Check for replace directives (not allowed in production)
if grep -q "^replace " go.mod; then
    echo "❌ Found replace directives in go.mod:"
    grep "^replace " go.mod
    echo "Replace directives should not be used in production code"
    exit_code=1
fi

# Check for retract directives (should be documented)
if grep -q "^retract " go.mod; then
    echo "⚠️  Found retract directives in go.mod:"
    grep "^retract " go.mod
    echo "Ensure retractions are properly documented"
fi

# Check module name format
module_name=$(grep "^module " go.mod | cut -d' ' -f2)
if [[ ! "$module_name" =~ ^[a-z0-9.-]+(/[a-z0-9.-]+)*$ ]]; then
    echo "❌ Invalid module name format: $module_name"
    echo "Module name should follow Go module naming conventions"
    exit_code=1
fi

# Check Go version format
go_version=$(grep "^go " go.mod | cut -d' ' -f2)
if [[ ! "$go_version" =~ ^[0-9]+\.[0-9]+$ ]]; then
    echo "❌ Invalid Go version format: $go_version"
    echo "Go version should be in format X.Y (e.g., 1.21)"
    exit_code=1
fi

# Check for missing go.sum
if [[ ! -f "go.sum" ]] && grep -q "require " go.mod; then
    echo "❌ go.sum file is missing but dependencies are present"
    exit_code=1
fi

if [[ $exit_code -eq 0 ]]; then
    echo "✅ go.mod check passed"
fi

exit $exit_code
