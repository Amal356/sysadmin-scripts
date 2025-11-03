#!/bin/bash
# Test script for all exercises
# Usage: bash test_scripts.sh [python|shell|go]

LANG="${1:-python}"

echo "=========================================="
echo "Testing System Administration Scripts"
echo "Language: $LANG"
echo "=========================================="

# Create test environment
TEST_DIR="/tmp/sysadmin_test"
mkdir -p "$TEST_DIR/logs"

# Create test log files
echo "Setting up test environment..."
touch "$TEST_DIR/logs/test1.log"
touch "$TEST_DIR/logs/test2.log"
echo "Test log files created"

echo ""
echo "=========================================="
echo "Test 1: Clean Log Files"
echo "=========================================="
if [ "$LANG" == "python" ]; then
    python python/ex1_clean_logs.py "$TEST_DIR/logs" 0
elif [ "$LANG" == "shell" ]; then
    bash shell/ex1_clean_logs.sh "$TEST_DIR/logs" 0
elif [ "$LANG" == "go" ]; then
    go run go/ex1_clean_logs.go "$TEST_DIR/logs" 0
fi

echo ""
echo "=========================================="
echo "Test 2: Create ZIP Archive"
echo "=========================================="
if [ "$LANG" == "python" ]; then
    python python/ex2_zip_backup.py "$TEST_DIR" "$TEST_DIR/backup.zip"
elif [ "$LANG" == "shell" ]; then
    bash shell/ex2_zip_backup.sh "$TEST_DIR" "$TEST_DIR/backup.zip"
elif [ "$LANG" == "go" ]; then
    go run go/ex2_zip_backup.go "$TEST_DIR" "$TEST_DIR/backup.zip"
fi

echo ""
echo "=========================================="
echo "Test 3: Check Website Availability"
echo "=========================================="
if [ "$LANG" == "python" ]; then
    python python/ex3_check_website.py https://google.com
elif [ "$LANG" == "shell" ]; then
    bash shell/ex3_check_website.sh https://google.com
elif [ "$LANG" == "go" ]; then
    go run go/ex3_check_website.go https://google.com
fi

echo ""
echo "=========================================="
echo "Test 4: Monitor Disk Space"
echo "=========================================="
if [ "$LANG" == "python" ]; then
    python python/ex4_disk_monitor.py /
elif [ "$LANG" == "shell" ]; then
    bash shell/ex4_disk_monitor.sh /
elif [ "$LANG" == "go" ]; then
    go run go/ex4_disk_monitor.go /
fi

echo ""
echo "=========================================="
echo "Test 6: List Connected Users"
echo "=========================================="
if [ "$LANG" == "python" ]; then
    python python/ex6_list_users.py
elif [ "$LANG" == "shell" ]; then
    bash shell/ex6_list_users.sh
elif [ "$LANG" == "go" ]; then
    go run go/ex6_list_users.go
fi

echo ""
echo "=========================================="
echo "Test 8: Find Largest Files"
echo "=========================================="
if [ "$LANG" == "python" ]; then
    python python/ex8_largest_files.py /tmp 5
elif [ "$LANG" == "shell" ]; then
    bash shell/ex8_largest_files.sh /tmp 5
elif [ "$LANG" == "go" ]; then
    go run go/ex8_largest_files.go /tmp 5
fi

echo ""
echo "=========================================="
echo "Test 10: Count Processes"
echo "=========================================="
CURRENT_USER=$(whoami)
if [ "$LANG" == "python" ]; then
    python python/ex10_count_processes.py "$CURRENT_USER"
elif [ "$LANG" == "shell" ]; then
    bash shell/ex10_count_processes.sh "$CURRENT_USER"
elif [ "$LANG" == "go" ]; then
    go run go/ex10_count_processes.go "$CURRENT_USER"
fi

echo ""
echo "=========================================="
echo "Tests completed!"
echo "=========================================="
echo ""
echo "Note: Tests 5, 7, and 9 require additional setup:"
echo "  - Test 5: Requires sudo and a service name"
echo "  - Test 7: Requires mail server configuration"
echo "  - Test 9: Requires a script path to schedule"

# Cleanup
rm -rf "$TEST_DIR"
