#!/bin/bash
# Exercice 2: Créer une archive ZIP

SOURCE_DIR="${1}"
OUTPUT_ZIP="${2:-/tmp/backup.zip}"

if [ -z "$SOURCE_DIR" ]; then
    echo "Usage: $0 <source_directory> [output_zip]"
    echo "Example: $0 /etc /tmp/backup.zip"
    exit 1
fi

if [ ! -d "$SOURCE_DIR" ]; then
    echo "Error: Source directory $SOURCE_DIR does not exist"
    exit 1
fi

echo "Creating ZIP archive of $SOURCE_DIR"
echo "Output: $OUTPUT_ZIP"
echo "========================================"

# Create output directory if it doesn't exist
OUTPUT_DIR=$(dirname "$OUTPUT_ZIP")
mkdir -p "$OUTPUT_DIR"

# Create ZIP archive
if zip -r "$OUTPUT_ZIP" "$SOURCE_DIR" > /dev/null 2>&1; then
    ZIP_SIZE=$(du -h "$OUTPUT_ZIP" | cut -f1)
    FILE_COUNT=$(unzip -l "$OUTPUT_ZIP" | tail -1 | awk '{print $2}')
    
    echo ""
    echo "✓ Archive created successfully!"
    echo "Archive size: $ZIP_SIZE"
    echo "Files archived: $FILE_COUNT"
else
    echo "✗ Error creating archive"
    exit 1
fi
