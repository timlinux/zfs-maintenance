#!/usr/bin/env bash
set -euo pipefail

# Check Go version consistency between go.mod and flake.nix
echo "🔍 Checking Go version consistency..."

exit_code=0

# Extract Go version from go.mod
if [[ -f "go.mod" ]]; then
    go_mod_version=$(grep "^go " go.mod | cut -d' ' -f2 | head -1)
    echo "📦 Go version in go.mod: $go_mod_version"
else
    echo "❌ go.mod file not found"
    exit 1
fi

# Extract Go version from flake.nix
if [[ -f "flake.nix" ]]; then
    # Look for go version specification in flake.nix
    if grep -q "go " flake.nix; then
        # Extract version from go package reference
        flake_go_line=$(grep -E "(go[0-9_]+|go)" flake.nix | head -1)
        echo "🏗️  Go reference in flake.nix: $flake_go_line"

        # Check if it's a versioned reference
        if echo "$flake_go_line" | grep -qE "go[0-9]"; then
            # Extract version from go_1_21 format
            flake_version=$(echo "$flake_go_line" | grep -oE "go[0-9_]+" | sed 's/go//' | sed 's/_/./g')
            echo "🏗️  Inferred Go version in flake.nix: $flake_version"

            # Compare versions
            if [[ "$go_mod_version" != "$flake_version" ]]; then
                echo "❌ Go version mismatch:"
                echo "   go.mod: $go_mod_version"
                echo "   flake.nix: $flake_version"
                echo "   Please update flake.nix to use go_${go_mod_version//./_}"
                exit_code=1
            fi
        else
            echo "⚠️  Using generic 'go' in flake.nix (not versioned)"
            echo "   Consider pinning to go_${go_mod_version//./_} for reproducibility"
        fi
    else
        echo "⚠️  No Go version found in flake.nix"
    fi
fi

# Check CI workflow versions
for workflow_file in .github/workflows/*.yml; do
    if [[ -f "$workflow_file" ]] && grep -q "go-version:" "$workflow_file"; then
        echo "🔄 Checking $workflow_file..."
        workflow_versions=$(grep "go-version:" "$workflow_file" | sed "s/.*go-version: *['\"]*//" | sed "s/['\"].*//" | sort -u)

        while read -r version; do
            [[ -z "$version" ]] && continue
            echo "   Found Go version: $version"

            # Check if workflow version is compatible with go.mod
            if [[ "$version" != "$go_mod_version" ]] && [[ "$version" != "'$go_mod_version'" ]]; then
                # Check if it's in a matrix or range
                if [[ "$version" =~ ^[0-9]+\.[0-9]+$ ]] && [[ "$version" != "$go_mod_version" ]]; then
                    echo "⚠️  Workflow uses Go $version, go.mod specifies $go_mod_version"
                    echo "   Ensure workflow supports the go.mod version"
                fi
            fi
        done <<< "$workflow_versions"
    fi
done

if [[ $exit_code -eq 0 ]]; then
    echo "✅ Go version consistency check passed"
fi

exit $exit_code
