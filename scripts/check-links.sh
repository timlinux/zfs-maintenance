#!/usr/bin/env bash
set -euo pipefail

# Check links in markdown files
echo "🔗 Checking links in documentation..."

exit_code=0
temp_file=$(mktemp)

# Function to check if URL is reachable
check_url() {
    local url="$1"
    local file="$2"
    local line_num="$3"

    # Skip certain URLs that don't need checking
    case "$url" in
        mailto:*)
            return 0
            ;;
        \#*)
            # Internal anchor - would need complex parsing to verify
            return 0
            ;;
        javascript:*)
            return 0
            ;;
    esac

    # Check if URL is reachable
    if curl -sSf --max-time 10 --retry 2 "$url" >/dev/null 2>&1; then
        return 0
    else
        echo "❌ Broken link in $file:$line_num: $url" >> "$temp_file"
        return 1
    fi
}

# Function to extract and check links from markdown file
check_markdown_file() {
    local file="$1"
    local line_num=0
    local file_exit_code=0

    echo "📄 Checking links in $file..."

    while IFS= read -r line; do
        ((line_num++))

        # Extract markdown links [text](url)
        while [[ "$line" =~ \[([^\]]*)\]\(([^\)]+)\) ]]; do
            local url="${BASH_REMATCH[2]}"

            # Skip relative file paths that exist
            if [[ "$url" =~ ^[^/]+.*\.(md|txt|go|nix|yml|yaml)$ ]] && [[ -f "$(dirname "$file")/$url" || -f "$url" ]]; then
                line="${line/${BASH_REMATCH[0]}/}"
                continue
            fi

            # Check if it's an external URL
            if [[ "$url" =~ ^https?:// ]]; then
                if ! check_url "$url" "$file" "$line_num"; then
                    file_exit_code=1
                fi
            fi

            # Remove this match and continue searching
            if [[ -n "${BASH_REMATCH[0]:-}" ]]; then
                line="${line/${BASH_REMATCH[0]}/}"
            fi
        done

        # Extract HTML links <a href="url"> - use simpler regex
        while [[ "$line" =~ href=[\"\'](([^\"\'])+)[\"\'] ]]; do
            local url="${BASH_REMATCH[1]}"

            if [[ "$url" =~ ^https?:// ]]; then
                if ! check_url "$url" "$file" "$line_num"; then
                    file_exit_code=1
                fi
            fi

            if [[ -n "${BASH_REMATCH[0]:-}" ]]; then
                line="${line/${BASH_REMATCH[0]}/}"
            fi
        done

        # Extract bare URLs
        while [[ "$line" =~ https?://[^[:space:]\)\]\>]+ ]]; do
            local url="${BASH_REMATCH[0]}"

            if ! check_url "$url" "$file" "$line_num"; then
                file_exit_code=1
            fi

            if [[ -n "${BASH_REMATCH[0]:-}" ]]; then
                line="${line/${BASH_REMATCH[0]}/}"
            fi
        done

    done < "$file"

    return $file_exit_code
}

# Check all markdown files
markdown_files=(
    "README.md"
    ".github/README.md"
    ".github/docs/DETAILS.md"
    ".github/CONTRIBUTING.md"
    ".github/SECURITY.md"
)

for file in "${markdown_files[@]}"; do
    if [[ -f "$file" ]]; then
        if ! check_markdown_file "$file"; then
            exit_code=1
        fi
    fi
done

# Display results
if [[ -s "$temp_file" ]]; then
    echo ""
    echo "🚨 Found broken links:"
    cat "$temp_file"
    exit_code=1
else
    echo "✅ All links are valid"
fi

# Cleanup
rm -f "$temp_file"

exit $exit_code
