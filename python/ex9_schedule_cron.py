#!/usr/bin/env python3
# Exercice 9: Planifier une tâche cron

import sys
import subprocess
import os

def add_cron_job(script_path, schedule="0 2 * * *"):
    if not os.path.exists(script_path):
        print(f"Error: Script {script_path} does not exist")
        return False
    
    # Make script executable
    try:
        os.chmod(script_path, 0o755)
    except Exception as e:
        print(f"Warning: Could not make script executable: {e}")
    
    cron_entry = f"{schedule} {os.path.abspath(script_path)}"
    
    print(f"Adding cron job:")
    print(f"  Schedule: {schedule}")
    print(f"  Script: {script_path}")
    print(f"  Cron entry: {cron_entry}")
    
    try:
        # Get current crontab
        result = subprocess.run(
            ['crontab', '-l'],
            capture_output=True,
            text=True
        )
        
        current_crontab = result.stdout if result.returncode == 0 else ""
        
        # Check if job already exists
        if script_path in current_crontab:
            print(f"\n⚠ Warning: A cron job for this script already exists")
            print("Current crontab entries:")
            print(current_crontab)
            
            response = input("\nDo you want to add it anyway? (y/n): ")
            if response.lower() != 'y':
                print("Cancelled")
                return False
        
        # Add new cron job
        new_crontab = current_crontab.rstrip() + "\n" + cron_entry + "\n"
        
        # Install new crontab
        process = subprocess.Popen(
            ['crontab', '-'],
            stdin=subprocess.PIPE,
            text=True
        )
        process.communicate(input=new_crontab)
        
        if process.returncode == 0:
            print("\n✓ Cron job added successfully!")
            print("\nCurrent crontab:")
            subprocess.run(['crontab', '-l'])
            return True
        else:
            print("\n✗ Error adding cron job")
            return False
            
    except FileNotFoundError:
        print("Error: 'crontab' command not found")
        print("\nAlternative: Manually add this line to your crontab:")
        print(f"  {cron_entry}")
        print("\nRun: crontab -e")
        return False
    except Exception as e:
        print(f"Error: {e}")
        return False

def show_cron_schedule_help():
    print("\nCron Schedule Format:")
    print("  * * * * *")
    print("  │ │ │ │ │")
    print("  │ │ │ │ └─── Day of week (0-7, Sunday=0 or 7)")
    print("  │ │ │ └───── Month (1-12)")
    print("  │ │ └─────── Day of month (1-31)")
    print("  │ └───────── Hour (0-23)")
    print("  └─────────── Minute (0-59)")
    print("\nExamples:")
    print("  0 2 * * *     - Every day at 2:00 AM")
    print("  */15 * * * *  - Every 15 minutes")
    print("  0 0 * * 0     - Every Sunday at midnight")
    print("  0 9-17 * * 1-5 - Every hour from 9am to 5pm, Mon-Fri")

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python ex9_schedule_cron.py <script_path> [cron_schedule]")
        print("Example: python ex9_schedule_cron.py /path/to/script.sh '0 2 * * *'")
        show_cron_schedule_help()
        sys.exit(1)
    
    script = sys.argv[1]
    schedule = sys.argv[2] if len(sys.argv) > 2 else "0 2 * * *"
    
    result = add_cron_job(script, schedule)
    sys.exit(0 if result else 1)
