#!/usr/bin/env bash
set -euo pipefail

# Update table of contents in markdown files
echo "📚 Updating table of contents..."

# Function to generate TOC for a markdown file
generate_toc() {
    local file="$1"
    local toc=""
    local in_code_block=false
    local code_block_type=""

    while IFS= read -r line; do
        # Check for code block boundaries
        if [[ "$line" =~ ^``` ]]; then
            if [[ "$in_code_block" == false ]]; then
                in_code_block=true
                code_block_type=$(echo "$line" | sed 's/^```//')
            else
                in_code_block=false
                code_block_type=""
            fi
            continue
        fi

        # Skip lines inside code blocks
        if [[ "$in_code_block" == true ]]; then
            continue
        fi

        # Process headings
        if [[ "$line" =~ ^#+[[:space:]].* ]]; then
            local level="${line%%[^#]*}"
            local heading="${line#$level }"
            local anchor=$(echo "$heading" | tr '[:upper:]' '[:lower:]' | sed 's/[^a-z0-9 -]//g' | sed 's/ /-/g')
            local indent=""

            # Create indent based on heading level
            for ((i=2; i<=${#level}; i++)); do
                indent="  $indent"
            done

            toc+="${indent}- [$heading](#$anchor)\n"
        fi
    done < "$file"

    echo -e "$toc"
}

# Update TOC in README files
for readme in README.md .github/README.md .github/docs/*.md; do
    if [[ -f "$readme" ]]; then
        echo "📄 Processing $readme..."

        # Check if file has TOC markers
        if grep -q "<!-- TOC -->" "$readme" && grep -q "<!-- /TOC -->" "$readme"; then
            echo "   Updating existing TOC..."
            toc=$(generate_toc "$readme")

            # Create temporary file with updated TOC
            awk '
                /<!-- TOC -->/ { print; print ""; in_toc=1; next }
                /<!-- \/TOC -->/ { print ""; print; in_toc=0; next }
                !in_toc { print }
            ' "$readme" > "${readme}.tmp"

            # Insert new TOC
            awk -v toc="$toc" '
                /<!-- TOC -->/ { print; print toc; getline; next }
                { print }
            ' "${readme}.tmp" > "$readme"

            rm "${readme}.tmp"
            echo "   ✅ TOC updated in $readme"
        else
            echo "   ⏭️  No TOC markers found in $readme"
        fi
    fi
done

echo "✅ Table of contents update completed"
