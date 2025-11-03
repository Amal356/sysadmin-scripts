#!/bin/bash
# Exercice 3: Vérifier un site web

URL="${1}"

if [ -z "$URL" ]; then
    echo "Usage: $0 <url>"
    echo "Example: $0 https://example.com"
    exit 1
fi

# Add https:// if not present
if [[ ! "$URL" =~ ^https?:// ]]; then
    URL="https://$URL"
fi

echo "Checking website: $URL"
echo "========================================"

# Check website using curl
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -L --max-time 10 "$URL" 2>/dev/null)

if [ $? -eq 0 ]; then
    if [ "$HTTP_CODE" -eq 200 ]; then
        echo "✓ SUCCESS: Website is accessible (HTTP $HTTP_CODE)"
        exit 0
    else
        echo "⚠ WARNING: Website returned HTTP $HTTP_CODE"
        exit 1
    fi
else
    echo "✗ ERROR: Cannot reach website"
    exit 1
fi
