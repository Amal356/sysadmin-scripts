# System Administration Scripts

Collection of 10 system administration exercises implemented in **Python**, **Shell (Bash)**, and **Go**.

## 📋 Exercises

### 1. Clean Log Files Older Than 7 Days
Automatically delete all log files older than 7 days in a given directory.

**Usage:**
```bash
# Python
python python/ex1_clean_logs.py /var/log/myapp 7

# Shell
bash shell/ex1_clean_logs.sh /var/log/myapp 7

# Go
go run go/ex1_clean_logs.go /var/log/myapp 7
```

### 2. Create ZIP Archive
Create a compressed ZIP archive of a directory and store it.

**Usage:**
```bash
# Python
python python/ex2_zip_backup.py /etc /tmp/backup.zip

# Shell
bash shell/ex2_zip_backup.sh /etc /tmp/backup.zip

# Go
go run go/ex2_zip_backup.go /etc /tmp/backup.zip
```

### 3. Check Website Availability
Verify if a website is accessible (HTTP 200) and display a message.

**Usage:**
```bash
# Python
python python/ex3_check_website.py https://example.com

# Shell
bash shell/ex3_check_website.sh https://example.com

# Go
go run go/ex3_check_website.go https://example.com
```

### 4. Monitor Disk Space
Detect if free disk space is less than 10% and display an alert.

**Usage:**
```bash
# Python
python python/ex4_disk_monitor.py /

# Shell
bash shell/ex4_disk_monitor.sh /

# Go
go run go/ex4_disk_monitor.go /
```

### 5. Restart System Service
Restart a service (e.g., nginx) via a script. **Requires sudo privileges.**

**Usage:**
```bash
# Python
python python/ex5_restart_service.py nginx

# Shell
sudo bash shell/ex5_restart_service.sh nginx

# Go
go run go/ex5_restart_service.go nginx
```

### 6. List Connected Users
Display the list of users currently connected to the machine.

**Usage:**
```bash
# Python
python python/ex6_list_users.py

# Shell
bash shell/ex6_list_users.sh

# Go
go run go/ex6_list_users.go
```

### 7. Send Alert Email
Send an alert email to a given address with a subject and personalized message.

**Usage:**
```bash
# Python
python python/ex7_send_email.py admin@example.com "Alert" "Message"

# Shell
bash shell/ex7_send_email.sh admin@example.com "Alert" "Message"

# Go
go run go/ex7_send_email.go admin@example.com "Alert" "Message"
```

**Note:** Requires mail server configuration (mailx, sendmail, or SMTP).

### 8. Find 5 Largest Files
List the 5 largest files in a directory, showing name and size.

**Usage:**
```bash
# Python
python python/ex8_largest_files.py /home/user 5

# Shell
bash shell/ex8_largest_files.sh /home/user 5

# Go
go run go/ex8_largest_files.go /home/user 5
```

### 9. Schedule Cron Task
Add a scheduled task that executes a script every day at 2am.

**Usage:**
```bash
# Python
python python/ex9_schedule_cron.py /path/to/script.sh "0 2 * * *"

# Shell
bash shell/ex9_schedule_cron.sh /path/to/script.sh "0 2 * * *"

# Go
go run go/ex9_schedule_cron.go /path/to/script.sh "0 2 * * *"
```

**Cron Schedule Format:**
```
* * * * *
│ │ │ │ └─── Day of week (0-7, Sunday=0 or 7)
│ │ │ └───── Month (1-12)
│ │ └─────── Day of month (1-31)
│ └───────── Hour (0-23)
└─────────── Minute (0-59)
```

### 10. Count User Processes
Count and display the number of running processes for a given user.

**Usage:**
```bash
# Python
python python/ex10_count_processes.py root

# Shell
bash shell/ex10_count_processes.sh root

# Go
go run go/ex10_count_processes.go root
```

## 🚀 Installation & Setup

### Prerequisites

**Python:**
- Python 3.6 or higher
- No external dependencies required (uses standard library)

**Shell:**
- Bash shell
- Standard Unix utilities (find, zip, curl, ps, who, etc.)

**Go:**
- Go 1.21 or higher
- Install from: https://go.dev/doc/install

### Setup

1. **Clone or download this repository**

2. **Make shell scripts executable:**
```bash
chmod +x shell/*.sh
```

3. **For Go scripts, initialize the module:**
```bash
cd go
go mod tidy
```

## 📝 Testing

### Create Test Environment

```bash
# Create test log directory
mkdir -p /tmp/test_logs
touch /tmp/test_logs/old.log
touch /tmp/test_logs/new.log

# Test Exercise 1
python python/ex1_clean_logs.py /tmp/test_logs 0

# Test Exercise 3
python python/ex3_check_website.py https://google.com

# Test Exercise 4
python python/ex4_disk_monitor.py /

# Test Exercise 8
python python/ex8_largest_files.py /tmp 5
```

## 🔒 Security Notes

- **Exercise 5** (Restart Service): Requires sudo privileges
- **Exercise 7** (Send Email): Configure SMTP server or mail utilities
- **Exercise 9** (Cron): Modifies user's crontab
- Always test scripts in a safe environment before production use
- Review and understand each script before execution

## 📚 Learning Resources

- **Go Tutorial**: https://go.dev/doc/tutorial/
- **Python Documentation**: https://docs.python.org/3/
- **Bash Scripting Guide**: https://www.gnu.org/software/bash/manual/

## 🛠️ Troubleshooting

### Common Issues

**Permission Denied:**
```bash
chmod +x script_name.sh
# or use sudo for system operations
```

**Command Not Found:**
- Ensure required utilities are installed (zip, curl, mail, etc.)
- For Go: ensure Go is in your PATH

**Email Not Sending:**
- Install mailutils: `sudo apt-get install mailutils`
- Or configure SMTP server settings

## 📄 License

Educational project for system administration practice.

## 👤 Author

Individual work - System Administration Course

## 🎯 Project Structure

```
sysadmin-scripts/
├── python/
│   ├── ex1_clean_logs.py
│   ├── ex2_zip_backup.py
│   ├── ex3_check_website.py
│   ├── ex4_disk_monitor.py
│   ├── ex5_restart_service.py
│   ├── ex6_list_users.py
│   ├── ex7_send_email.py
│   ├── ex8_largest_files.py
│   ├── ex9_schedule_cron.py
│   └── ex10_count_processes.py
├── shell/
│   ├── ex1_clean_logs.sh
│   ├── ex2_zip_backup.sh
│   ├── ex3_check_website.sh
│   ├── ex4_disk_monitor.sh
│   ├── ex5_restart_service.sh
│   ├── ex6_list_users.sh
│   ├── ex7_send_email.sh
│   ├── ex8_largest_files.sh
│   ├── ex9_schedule_cron.sh
│   └── ex10_count_processes.sh
├── go/
│   ├── go.mod
│   ├── ex1_clean_logs.go
│   ├── ex2_zip_backup.go
│   ├── ex3_check_website.go
│   ├── ex4_disk_monitor.go
│   ├── ex5_restart_service.go
│   ├── ex6_list_users.go
│   ├── ex7_send_email.go
│   ├── ex8_largest_files.go
│   ├── ex9_schedule_cron.go
│   └── ex10_count_processes.go
└── README.md
```
