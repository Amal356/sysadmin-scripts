#!/bin/bash
# Exercice 9: Planifier une tâche cron

SCRIPT_PATH="${1}"
CRON_SCHEDULE="${2:-0 2 * * *}"

if [ -z "$SCRIPT_PATH" ]; then
    echo "Usage: $0 <script_path> [cron_schedule]"
    echo "Example: $0 /path/to/script.sh '0 2 * * *'"
    echo ""
    echo "Cron Schedule Format:"
    echo "  * * * * *"
    echo "  │ │ │ │ └─── Day of week (0-7, Sunday=0 or 7)"
    echo "  │ │ │ └───── Month (1-12)"
    echo "  │ │ └─────── Day of month (1-31)"
    echo "  │ └───────── Hour (0-23)"
    echo "  └─────────── Minute (0-59)"
    echo ""
    echo "Examples:"
    echo "  0 2 * * *     - Every day at 2:00 AM"
    echo "  */15 * * * *  - Every 15 minutes"
    echo "  0 0 * * 0     - Every Sunday at midnight"
    exit 1
fi

if [ ! -f "$SCRIPT_PATH" ]; then
    echo "Error: Script $SCRIPT_PATH does not exist"
    exit 1
fi

# Make script executable
chmod +x "$SCRIPT_PATH"

# Get absolute path
SCRIPT_ABS_PATH=$(realpath "$SCRIPT_PATH")
CRON_ENTRY="$CRON_SCHEDULE $SCRIPT_ABS_PATH"

echo "Adding cron job:"
echo "  Schedule: $CRON_SCHEDULE"
echo "  Script: $SCRIPT_ABS_PATH"
echo "  Cron entry: $CRON_ENTRY"
echo "========================================"

# Check if cron job already exists
if crontab -l 2>/dev/null | grep -q "$SCRIPT_ABS_PATH"; then
    echo ""
    echo "⚠ Warning: A cron job for this script already exists"
    echo "Current crontab:"
    crontab -l
    echo ""
    read -p "Do you want to add it anyway? (y/n): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "Cancelled"
        exit 0
    fi
fi

# Add cron job
(crontab -l 2>/dev/null; echo "$CRON_ENTRY") | crontab -

if [ $? -eq 0 ]; then
    echo ""
    echo "✓ Cron job added successfully!"
    echo ""
    echo "Current crontab:"
    crontab -l
else
    echo "✗ Error adding cron job"
    exit 1
fi
