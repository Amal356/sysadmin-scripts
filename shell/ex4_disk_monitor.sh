#!/bin/bash
# Exercice 4: Surveiller l'espace disque

PATH_TO_CHECK="${1:-/}"

echo "Disk Space Report for: $PATH_TO_CHECK"
echo "=================================================="

# Get disk usage information
DISK_INFO=$(df -h "$PATH_TO_CHECK" | tail -1)
USAGE_PERCENT=$(echo "$DISK_INFO" | awk '{print $5}' | sed 's/%//')
FREE_PERCENT=$((100 - USAGE_PERCENT))

echo "$DISK_INFO" | awk '{printf "Total:     %s\nUsed:      %s (%s)\nFree:      %s\n", $2, $3, $5, $4}'
echo "=================================================="

# Check if free space is less than 10%
if [ "$FREE_PERCENT" -lt 10 ]; then
    echo ""
    echo "🚨 ALERT: Low disk space!"
    echo "   Free space is only ${FREE_PERCENT}%"
    echo "   Action required: Clean up disk space immediately!"
    exit 1
else
    echo ""
    echo "✓ Disk space is adequate (${FREE_PERCENT}% free)"
    exit 0
fi
