# Submission Checklist

Use this checklist to prepare your project for submission.

## ✅ Pre-Submission Checklist

### 1. Verify All Files Exist

- [ ] **Python Scripts** (10 files in `python/` directory)
  - [ ] ex1_clean_logs.py
  - [ ] ex2_zip_backup.py
  - [ ] ex3_check_website.py
  - [ ] ex4_disk_monitor.py
  - [ ] ex5_restart_service.py
  - [ ] ex6_list_users.py
  - [ ] ex7_send_email.py
  - [ ] ex8_largest_files.py
  - [ ] ex9_schedule_cron.py
  - [ ] ex10_count_processes.py

- [ ] **Shell Scripts** (10 files in `shell/` directory)
  - [ ] ex1_clean_logs.sh
  - [ ] ex2_zip_backup.sh
  - [ ] ex3_check_website.sh
  - [ ] ex4_disk_monitor.sh
  - [ ] ex5_restart_service.sh
  - [ ] ex6_list_users.sh
  - [ ] ex7_send_email.sh
  - [ ] ex8_largest_files.sh
  - [ ] ex9_schedule_cron.sh
  - [ ] ex10_count_processes.sh

- [ ] **Go Programs** (11 files in `go/` directory)
  - [ ] go.mod
  - [ ] ex1_clean_logs.go
  - [ ] ex2_zip_backup.go
  - [ ] ex3_check_website.go
  - [ ] ex4_disk_monitor.go
  - [ ] ex5_restart_service.go
  - [ ] ex6_list_users.go
  - [ ] ex7_send_email.go
  - [ ] ex8_largest_files.go
  - [ ] ex9_schedule_cron.go
  - [ ] ex10_count_processes.go

- [ ] **Documentation**
  - [ ] README.md
  - [ ] TESTING.md
  - [ ] GIT_SETUP.md
  - [ ] CONTRIBUTING.md
  - [ ] SUMMARY.md
  - [ ] LICENSE
  - [ ] .gitignore
  - [ ] test_scripts.sh

### 2. Test Scripts (Optional but Recommended)

```bash
cd C:\Users\amaly\CascadeProjects\sysadmin-scripts

# Test Python scripts
python python/ex3_check_website.py https://google.com
python python/ex4_disk_monitor.py /
python python/ex8_largest_files.py . 5

# Test Shell scripts
bash shell/ex3_check_website.sh https://google.com

# Test Go programs
go run go/ex3_check_website.go https://google.com
```

### 3. Initialize Git Repository

```bash
cd C:\Users\amaly\CascadeProjects\sysadmin-scripts

# Initialize repository
git init

# Check what will be committed
git status

# Add all files
git add .

# Create initial commit
git commit -m "Initial commit: System administration scripts in Python, Shell, and Go

- 10 exercises implemented in 3 languages (30 scripts total)
- Complete documentation and testing guides
- Ready for production use"

# Verify commit
git log --oneline
```

### 4. Create GitHub/GitLab Repository

#### Option A: GitHub

1. [ ] Go to https://github.com/new
2. [ ] Repository name: `sysadmin-scripts`
3. [ ] Description: "System administration scripts in Python, Shell, and Go - Course Assignment"
4. [ ] Visibility: Public (or Private if required)
5. [ ] **Do NOT** initialize with README
6. [ ] Click "Create repository"

```bash
# Add remote (replace YOUR_USERNAME)
git remote add origin https://github.com/YOUR_USERNAME/sysadmin-scripts.git

# Push to GitHub
git branch -M main
git push -u origin main
```

#### Option B: GitLab

1. [ ] Go to https://gitlab.com/projects/new
2. [ ] Project name: `sysadmin-scripts`
3. [ ] Description: "System administration scripts in Python, Shell, and Go - Course Assignment"
4. [ ] Visibility: Public (or Private if required)
5. [ ] **Uncheck** "Initialize repository with a README"
6. [ ] Click "Create project"

```bash
# Add remote (replace YOUR_USERNAME)
git remote add origin https://gitlab.com/YOUR_USERNAME/sysadmin-scripts.git

# Push to GitLab
git branch -M main
git push -u origin main
```

### 5. Verify Repository

- [ ] Visit your repository URL
- [ ] Check that all files are visible
- [ ] Verify README.md displays correctly
- [ ] Test cloning the repository:
  ```bash
  cd /tmp
  git clone YOUR_REPOSITORY_URL
  cd sysadmin-scripts
  ls -la
  ```

### 6. Prepare Submission

- [ ] Copy repository URL
- [ ] Test that repository is accessible (try opening in incognito/private browser)
- [ ] Ensure repository is Public (if required by assignment)

**Your Repository URL:**
```
GitHub: https://github.com/YOUR_USERNAME/sysadmin-scripts
GitLab: https://gitlab.com/YOUR_USERNAME/sysadmin-scripts
```

### 7. Submit

Submit the following:

1. **Repository URL**: `https://github.com/YOUR_USERNAME/sysadmin-scripts`
2. **Brief Description**: 
   ```
   System Administration Scripts - 10 exercises implemented in Python, Shell, and Go.
   All scripts tested and documented. Repository includes comprehensive README,
   testing guide, and usage examples.
   ```

## 📋 Quick Submission Commands

Copy and paste these commands (replace YOUR_USERNAME):

```bash
# Navigate to project
cd C:\Users\amaly\CascadeProjects\sysadmin-scripts

# Initialize and commit
git init
git add .
git commit -m "Initial commit: System administration scripts"

# For GitHub
git remote add origin https://github.com/YOUR_USERNAME/sysadmin-scripts.git
git branch -M main
git push -u origin main

# For GitLab
git remote add origin https://gitlab.com/YOUR_USERNAME/sysadmin-scripts.git
git branch -M main
git push -u origin main
```

## 🎯 Final Checks

Before submitting, verify:

- [ ] Repository is accessible
- [ ] All 30 scripts are present
- [ ] README.md displays correctly
- [ ] No sensitive information in code
- [ ] Repository URL is correct
- [ ] Repository visibility is correct (Public/Private as required)

## ✅ Submission Complete!

Once all items are checked, your project is ready for submission! 🚀

**Repository URL to submit:**
```
_________________________________
(Write your repository URL here)
```

**Date Submitted:** _______________

**Notes:**
_________________________________
_________________________________
_________________________________
