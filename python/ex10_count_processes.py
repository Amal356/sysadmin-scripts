#!/usr/bin/env python3
# Exercice 10: Compter les processus d'un utilisateur

import sys
import subprocess

def count_user_processes(username):
    print(f"Counting processes for user: {username}")
    print("=" * 70)
    
    try:
        result = subprocess.run(
            ['ps', '-u', username, '-o', 'pid,ppid,%cpu,%mem,comm'],
            capture_output=True,
            text=True
        )
        
        if result.returncode == 0:
            lines = result.stdout.strip().split('\n')
            
            if len(lines) > 1:
                processes = lines[1:]
                process_count = len(processes)
                
                print(f"\nTotal processes: {process_count}\n")
                print(lines[0])
                print("-" * 70)
                
                for proc in processes[:20]:
                    print(proc)
                
                if process_count > 20:
                    print(f"\n... and {process_count - 20} more processes")
                
                return True
            else:
                print(f"No processes found for user {username}")
                return False
        else:
            print(f"Error: {result.stderr}")
            return False
            
    except Exception as e:
        print(f"Error: {e}")
        return False

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python ex10_count_processes.py <username>")
        sys.exit(1)
    
    username = sys.argv[1]
    result = count_user_processes(username)
    sys.exit(0 if result else 1)
