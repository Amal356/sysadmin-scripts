#!/bin/bash
# Exercice 5: Redémarrer un service

SERVICE_NAME="${1}"

if [ -z "$SERVICE_NAME" ]; then
    echo "Usage: $0 <service_name>"
    echo "Example: $0 nginx"
    echo ""
    echo "Note: This script requires sudo privileges"
    exit 1
fi

echo "Attempting to restart service: $SERVICE_NAME"
echo "========================================"

# Check current status
echo "Checking current status..."
systemctl status "$SERVICE_NAME" --no-pager | head -5

# Restart the service
echo ""
echo "Restarting $SERVICE_NAME..."
if sudo systemctl restart "$SERVICE_NAME"; then
    echo "✓ Service $SERVICE_NAME restarted successfully"
    
    # Verify it's running
    if systemctl is-active --quiet "$SERVICE_NAME"; then
        echo "✓ Service is now active and running"
        exit 0
    else
        echo "⚠ Warning: Service may not be running properly"
        exit 1
    fi
else
    echo "✗ Error restarting service"
    exit 1
fi
