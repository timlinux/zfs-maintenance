#!/usr/bin/env bash
set -euo pipefail

# Check license headers in Go files
echo "📄 Checking license headers..."

exit_code=0
license_header="// Copyright (c) 2025 ZFS Status Panel Contributors"

# Function to check if file has license header
check_license_header() {
    local file="$1"

    if [[ ! -f "$file" ]]; then
        return 0
    fi

    # Check if file starts with license header
    if ! head -1 "$file" | grep -q "Copyright.*ZFS Status Panel Contributors"; then
        echo "❌ Missing license header in: $file"

        # Add license header
        temp_file=$(mktemp)
        echo "$license_header" > "$temp_file"
        echo "" >> "$temp_file"
        cat "$file" >> "$temp_file"
        mv "$temp_file" "$file"

        echo "✅ Added license header to: $file"
        return 1
    fi

    return 0
}

# Check all Go files
for file in "$@"; do
    if [[ "$file" == *.go ]]; then
        if ! check_license_header "$file"; then
            exit_code=1
        fi
    fi
done

if [[ $exit_code -eq 0 ]]; then
    echo "✅ All Go files have proper license headers"
else
    echo "🔧 License headers were added to files missing them"
fi

exit $exit_code
