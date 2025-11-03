#!/bin/bash
# Exercice 6: Lister les utilisateurs connectés

echo "Connected Users Report"
echo "======================================================================"

# Use 'who' command
WHO_OUTPUT=$(who)

if [ -n "$WHO_OUTPUT" ]; then
    USER_COUNT=$(echo "$WHO_OUTPUT" | wc -l)
    echo ""
    echo "Total connected users: $USER_COUNT"
    echo ""
    printf "%-15s %-12s %-20s %s\n" "User" "Terminal" "Login Time" "From"
    echo "----------------------------------------------------------------------"
    echo "$WHO_OUTPUT" | while read line; do
        echo "$line" | awk '{printf "%-15s %-12s %-20s %s\n", $1, $2, $3" "$4, $5}'
    done
else
    echo ""
    echo "No users currently connected"
fi

# Show detailed info with 'w' command
echo ""
echo "======================================================================"
echo "Detailed User Activity (w command):"
echo "======================================================================"
w
