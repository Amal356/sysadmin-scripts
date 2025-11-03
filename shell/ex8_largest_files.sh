#!/bin/bash
# Exercice 8: Trouver les plus gros fichiers

DIRECTORY="${1:-.}"
COUNT="${2:-5}"

if [ ! -d "$DIRECTORY" ]; then
    echo "Error: Directory $DIRECTORY does not exist"
    exit 1
fi

echo "Searching for $COUNT largest files in: $DIRECTORY"
echo "================================================================================"

# Find largest files
echo ""
echo "Top $COUNT largest files:"
echo ""
printf "%-4s %-15s %s\n" "#" "Size" "File Path"
echo "--------------------------------------------------------------------------------"

find "$DIRECTORY" -type f -exec du -h {} + 2>/dev/null | \
    sort -rh | \
    head -n "$COUNT" | \
    awk 'BEGIN {i=1} {printf "%-4d %-15s %s\n", i++, $1, $2}'

echo ""
echo "================================================================================"
