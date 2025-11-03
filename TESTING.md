# Testing Guide

This document provides detailed testing instructions for all 10 exercises.

## Quick Test

Run the automated test script:

```bash
# Test Python implementations
bash test_scripts.sh python

# Test Shell implementations
bash test_scripts.sh shell

# Test Go implementations
bash test_scripts.sh go
```

## Individual Exercise Testing

### Exercise 1: Clean Log Files

**Setup:**
```bash
mkdir -p /tmp/test_logs
touch /tmp/test_logs/old.log
touch /tmp/test_logs/new.log
# Make old.log actually old
touch -t 202301010000 /tmp/test_logs/old.log
```

**Test:**
```bash
python python/ex1_clean_logs.py /tmp/test_logs 7
```

**Expected:** Only `old.log` should be deleted.

---

### Exercise 2: Create ZIP Archive

**Test:**
```bash
python python/ex2_zip_backup.py /etc /tmp/backup.zip
ls -lh /tmp/backup.zip
unzip -l /tmp/backup.zip | head -20
```

**Expected:** ZIP file created with directory contents.

---

### Exercise 3: Check Website

**Test:**
```bash
# Should succeed
python python/ex3_check_website.py https://google.com

# Should fail
python python/ex3_check_website.py https://this-site-does-not-exist-12345.com
```

**Expected:** First command returns HTTP 200, second fails.

---

### Exercise 4: Disk Space Monitor

**Test:**
```bash
python python/ex4_disk_monitor.py /
```

**Expected:** Shows disk usage statistics and alert if < 10% free.

---

### Exercise 5: Restart Service

**Setup:** Requires a running service and sudo privileges.

**Test:**
```bash
# Check if nginx is installed
which nginx

# Test (requires sudo)
sudo python python/ex5_restart_service.py nginx
```

**Expected:** Service restarts successfully.

**Alternative test without sudo:**
```bash
# Just check the script syntax
python -m py_compile python/ex5_restart_service.py
```

---

### Exercise 6: List Connected Users

**Test:**
```bash
python python/ex6_list_users.py
```

**Expected:** Shows currently logged-in users.

---

### Exercise 7: Send Email

**Setup:** Requires mail server configuration.

**Option 1 - Using local mail (if mailutils installed):**
```bash
sudo apt-get install mailutils
python python/ex7_send_email.py your-email@example.com "Test Alert" "This is a test message"
```

**Option 2 - Test without actual sending:**
```bash
# Just verify script syntax
python -m py_compile python/ex7_send_email.py
```

**Expected:** Email sent or error message about missing mail server.

---

### Exercise 8: Find Largest Files

**Test:**
```bash
# Test in /tmp directory
python python/ex8_largest_files.py /tmp 5

# Test in current directory
python python/ex8_largest_files.py . 10
```

**Expected:** Lists 5 largest files with sizes.

---

### Exercise 9: Schedule Cron Task

**Setup:** Create a test script first.

**Test:**
```bash
# Create a test script
echo '#!/bin/bash' > /tmp/test_cron.sh
echo 'echo "Cron test executed at $(date)" >> /tmp/cron_test.log' >> /tmp/test_cron.sh
chmod +x /tmp/test_cron.sh

# Schedule it (will ask for confirmation)
python python/ex9_schedule_cron.py /tmp/test_cron.sh "*/5 * * * *"

# View crontab
crontab -l

# Remove test cron job
crontab -l | grep -v test_cron.sh | crontab -
```

**Expected:** Cron job added to crontab.

---

### Exercise 10: Count User Processes

**Test:**
```bash
# Count processes for current user
python python/ex10_count_processes.py $(whoami)

# Count processes for root (if you have permission)
python python/ex10_count_processes.py root
```

**Expected:** Shows process count and list.

---

## Cross-Language Testing

Test the same exercise in all three languages:

```bash
# Exercise 3 - Check Website
echo "=== Python ==="
python python/ex3_check_website.py https://google.com

echo "=== Shell ==="
bash shell/ex3_check_website.sh https://google.com

echo "=== Go ==="
go run go/ex3_check_website.go https://google.com
```

## Performance Comparison

Compare execution times:

```bash
# Exercise 8 - Find Largest Files
time python python/ex8_largest_files.py /usr 5
time bash shell/ex8_largest_files.sh /usr 5
time go run go/ex8_largest_files.go /usr 5
```

## Troubleshooting

### Permission Errors
```bash
# Make scripts executable
chmod +x shell/*.sh
chmod +x python/*.py
```

### Missing Dependencies

**Python:**
```bash
python3 --version  # Should be 3.6+
```

**Shell:**
```bash
# Check required commands
which find zip curl ps who mail
```

**Go:**
```bash
go version  # Should be 1.21+
cd go && go mod tidy
```

### Command Not Found

If you get "command not found" errors:

```bash
# For Debian/Ubuntu
sudo apt-get install coreutils findutils zip curl mailutils

# For RHEL/CentOS
sudo yum install coreutils findutils zip curl mailx

# For macOS
brew install coreutils findutils
```

## CI/CD Testing

For automated testing in CI/CD pipelines:

```bash
#!/bin/bash
set -e  # Exit on error

# Run syntax checks
python -m py_compile python/*.py
bash -n shell/*.sh
cd go && go build ./...

# Run safe tests (no sudo, no mail, no cron)
python python/ex3_check_website.py https://google.com
python python/ex4_disk_monitor.py /
python python/ex6_list_users.py
python python/ex8_largest_files.py /tmp 5

echo "All tests passed!"
```

## Test Results Documentation

Document your test results:

```markdown
## Test Results

| Exercise | Python | Shell | Go | Notes |
|----------|--------|-------|-----|-------|
| 1. Clean Logs | ✅ | ✅ | ✅ | Tested with 7-day threshold |
| 2. ZIP Archive | ✅ | ✅ | ✅ | Created 2.5MB archive |
| 3. Check Website | ✅ | ✅ | ✅ | Tested with google.com |
| 4. Disk Monitor | ✅ | ✅ | ✅ | 45% free space |
| 5. Restart Service | ✅ | ✅ | ✅ | Tested with nginx |
| 6. List Users | ✅ | ✅ | ✅ | 2 users connected |
| 7. Send Email | ⚠️ | ⚠️ | ⚠️ | No mail server configured |
| 8. Largest Files | ✅ | ✅ | ✅ | Found 5 files |
| 9. Schedule Cron | ✅ | ✅ | ✅ | Added to crontab |
| 10. Count Processes | ✅ | ✅ | ✅ | 47 processes found |
```
