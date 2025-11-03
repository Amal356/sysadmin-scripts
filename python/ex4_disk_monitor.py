#!/usr/bin/env python3
# Exercice 4: Surveiller l'espace disque

import sys
import shutil

def check_disk_space(path="/"):
    try:
        total, used, free = shutil.disk_usage(path)
        
        # Calculate percentages
        free_percent = (free / total) * 100
        used_percent = (used / total) * 100
        
        # Convert to GB
        total_gb = total / (1024**3)
        used_gb = used / (1024**3)
        free_gb = free / (1024**3)
        
        print(f"Disk Space Report for: {path}")
        print(f"{'='*50}")
        print(f"Total:     {total_gb:8.2f} GB")
        print(f"Used:      {used_gb:8.2f} GB ({used_percent:.1f}%)")
        print(f"Free:      {free_gb:8.2f} GB ({free_percent:.1f}%)")
        print(f"{'='*50}")
        
        if free_percent < 10:
            print(f"\n🚨 ALERT: Low disk space!")
            print(f"   Free space is only {free_percent:.1f}% ({free_gb:.2f} GB)")
            print(f"   Action required: Clean up disk space immediately!")
            return False
        else:
            print(f"\n✓ Disk space is adequate ({free_percent:.1f}% free)")
            return True
            
    except Exception as e:
        print(f"Error checking disk space: {e}")
        return False

if __name__ == "__main__":
    path = sys.argv[1] if len(sys.argv) > 1 else "/"
    result = check_disk_space(path)
    sys.exit(0 if result else 1)
