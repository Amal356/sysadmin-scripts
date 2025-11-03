#!/bin/bash
# Exercice 1: Nettoyer les logs de plus de 7 jours

LOG_DIR="${1:-/var/log/myapp}"
DAYS="${2:-7}"

if [ ! -d "$LOG_DIR" ]; then
    echo "Error: Directory $LOG_DIR does not exist"
    exit 1
fi

echo "Cleaning logs older than $DAYS days in $LOG_DIR"
echo "Cutoff date: $(date -d "$DAYS days ago" 2>/dev/null || date -v-${DAYS}d 2>/dev/null)"
echo "========================================"

# Find and delete log files older than specified days
DELETED_COUNT=$(find "$LOG_DIR" -name "*.log" -type f -mtime +$DAYS -print -delete 2>/dev/null | wc -l)

echo ""
echo "Total files deleted: $DELETED_COUNT"
