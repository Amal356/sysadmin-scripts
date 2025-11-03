#!/bin/bash
# Exercice 10: Compter les processus

USERNAME="${1}"

if [ -z "$USERNAME" ]; then
    echo "Usage: $0 <username>"
    echo "Example: $0 root"
    exit 1
fi

# Check if user exists
if ! id "$USERNAME" &>/dev/null; then
    echo "Error: User '$USERNAME' does not exist"
    exit 1
fi

echo "Counting processes for user: $USERNAME"
echo "======================================================================"

# Get process list
PS_OUTPUT=$(ps -u "$USERNAME" -o pid,ppid,%cpu,%mem,comm 2>/dev/null)

if [ $? -eq 0 ]; then
    PROCESS_COUNT=$(echo "$PS_OUTPUT" | tail -n +2 | wc -l)
    
    echo ""
    echo "Total processes: $PROCESS_COUNT"
    echo ""
    
    # Display process list (first 20)
    echo "$PS_OUTPUT" | head -21
    
    if [ "$PROCESS_COUNT" -gt 20 ]; then
        echo ""
        echo "... and $((PROCESS_COUNT - 20)) more processes"
    fi
    
    # Calculate resource usage
    echo ""
    echo "======================================================================"
    echo "Resource Usage Summary:"
    CPU_TOTAL=$(echo "$PS_OUTPUT" | tail -n +2 | awk '{sum+=$3} END {printf "%.1f", sum}')
    MEM_TOTAL=$(echo "$PS_OUTPUT" | tail -n +2 | awk '{sum+=$4} END {printf "%.1f", sum}')
    echo "Total CPU: ${CPU_TOTAL}%"
    echo "Total Memory: ${MEM_TOTAL}%"
else
    echo "Error: Could not retrieve process information"
    exit 1
fi
