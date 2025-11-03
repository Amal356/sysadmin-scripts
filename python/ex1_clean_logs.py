#!/usr/bin/env python3
# Exercice 1: Nettoyer les fichiers logs de plus de 7 jours

import os
import sys
import time
from datetime import datetime

def clean_old_logs(log_dir, days=7):
    if not os.path.exists(log_dir):
        print(f"Error: Directory {log_dir} does not exist")
        return
    
    cutoff_time = time.time() - (days * 86400)  # 86400 seconds in a day
    deleted_count = 0
    
    print(f"Cleaning logs older than {days} days in {log_dir}")
    print(f"Cutoff date: {datetime.fromtimestamp(cutoff_time)}")
    
    for root, dirs, files in os.walk(log_dir):
        for filename in files:
            if filename.endswith('.log'):
                filepath = os.path.join(root, filename)
                file_mtime = os.path.getmtime(filepath)
                
                if file_mtime < cutoff_time:
                    try:
                        file_date = datetime.fromtimestamp(file_mtime)
                        print(f"Deleting: {filepath} (modified: {file_date})")
                        os.remove(filepath)
                        deleted_count += 1
                    except Exception as e:
                        print(f"Error deleting {filepath}: {e}")
    
    print(f"\nTotal files deleted: {deleted_count}")

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python ex1_clean_logs.py <log_directory> [days]")
        print("Example: python ex1_clean_logs.py /var/log/myapp 7")
        sys.exit(1)
    
    log_directory = sys.argv[1]
    days_threshold = int(sys.argv[2]) if len(sys.argv) > 2 else 7
    
    clean_old_logs(log_directory, days_threshold)
