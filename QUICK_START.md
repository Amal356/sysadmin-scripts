# Quick Start Guide

Get started with the system administration scripts in 5 minutes!

## 🚀 Immediate Testing (No Setup Required)

### Test Exercise 3: Check Website

```bash
cd C:\Users\amaly\CascadeProjects\sysadmin-scripts

# Python
python python/ex3_check_website.py https://google.com

# Shell (requires Git Bash or WSL on Windows)
bash shell/ex3_check_website.sh https://google.com

# Go
go run go/ex3_check_website.go https://google.com
```

### Test Exercise 4: Disk Space Monitor

```bash
# Python
python python/ex4_disk_monitor.py C:\

# Shell
bash shell/ex4_disk_monitor.sh /

# Go
go run go/ex4_disk_monitor.go C:\
```

### Test Exercise 8: Find Largest Files

```bash
# Python - Find 5 largest files in current directory
python python/ex8_largest_files.py . 5

# Shell
bash shell/ex8_largest_files.sh . 5

# Go
go run go/ex8_largest_files.go . 5
```

## 📦 Git Setup (5 Minutes)

### Step 1: Initialize Repository

```bash
cd C:\Users\amaly\CascadeProjects\sysadmin-scripts
git init
git add .
git commit -m "Initial commit: System administration scripts"
```

### Step 2: Create GitHub Repository

1. Go to https://github.com/new
2. Name: `sysadmin-scripts`
3. Click "Create repository"

### Step 3: Push to GitHub

```bash
# Replace YOUR_USERNAME with your GitHub username
git remote add origin https://github.com/YOUR_USERNAME/sysadmin-scripts.git
git branch -M main
git push -u origin main
```

### Done! 🎉

Your repository is now at: `https://github.com/YOUR_USERNAME/sysadmin-scripts`

## 📚 What's Included

- **30 Scripts**: 10 exercises × 3 languages (Python, Shell, Go)
- **Complete Documentation**: README, testing guides, examples
- **Ready to Submit**: All files organized and documented

## 🎯 Common Use Cases

### Run All Tests

```bash
# Test Python implementations
bash test_scripts.sh python

# Test Shell implementations
bash test_scripts.sh shell

# Test Go implementations
bash test_scripts.sh go
```

### View Help for Any Script

```bash
# Python
python python/ex1_clean_logs.py

# Shell
bash shell/ex1_clean_logs.sh

# Go
go run go/ex1_clean_logs.go
```

## 📖 Documentation

- **README.md** - Main documentation with all usage examples
- **TESTING.md** - Detailed testing instructions
- **GIT_SETUP.md** - Complete Git/GitHub/GitLab setup guide
- **SUMMARY.md** - Project overview and statistics
- **SUBMISSION_CHECKLIST.md** - Pre-submission checklist

## 🔗 Next Steps

1. ✅ Test a few scripts to verify they work
2. ✅ Initialize Git repository
3. ✅ Push to GitHub/GitLab
4. ✅ Submit repository URL

## ⚡ One-Line Commands

### Test Everything (Python)
```bash
cd C:\Users\amaly\CascadeProjects\sysadmin-scripts && bash test_scripts.sh python
```

### Git Setup + Push (GitHub)
```bash
cd C:\Users\amaly\CascadeProjects\sysadmin-scripts && git init && git add . && git commit -m "Initial commit" && git remote add origin https://github.com/YOUR_USERNAME/sysadmin-scripts.git && git branch -M main && git push -u origin main
```

## 💡 Tips

- **Windows Users**: Use Git Bash or WSL for shell scripts
- **Testing**: Start with exercises 3, 4, and 8 (no special permissions needed)
- **Documentation**: README.md has detailed usage for each exercise
- **Help**: Each script shows usage when run without arguments

## 🆘 Need Help?

1. Check **README.md** for detailed usage
2. See **TESTING.md** for testing examples
3. Read **GIT_SETUP.md** for Git issues
4. Review **TROUBLESHOOTING** section in README.md

## ✅ Ready to Submit?

See **SUBMISSION_CHECKLIST.md** for the complete submission process.

---

**Project Location**: `C:\Users\amaly\CascadeProjects\sysadmin-scripts`

**Total Scripts**: 30 (10 Python + 10 Shell + 10 Go)

**Status**: ✅ Complete and ready for submission
