#!/usr/bin/env python3
# Exercice 6: Lister les utilisateurs connectés

import subprocess
import sys

def list_connected_users():
    print("Connected Users Report")
    print("=" * 70)
    
    try:
        # Use 'who' command to get connected users
        result = subprocess.run(['who'], capture_output=True, text=True)
        
        if result.returncode == 0:
            lines = result.stdout.strip().split('\n')
            
            if lines and lines[0]:
                print(f"\nTotal connected users: {len(lines)}\n")
                print(f"{'User':<15} {'Terminal':<12} {'Login Time':<20} {'From'}")
                print("-" * 70)
                
                for line in lines:
                    parts = line.split()
                    if len(parts) >= 4:
                        user = parts[0]
                        terminal = parts[1]
                        login_time = ' '.join(parts[2:4])
                        from_host = parts[4] if len(parts) > 4 else 'local'
                        print(f"{user:<15} {terminal:<12} {login_time:<20} {from_host}")
                    else:
                        print(line)
            else:
                print("\nNo users currently connected")
            
            # Also show additional info using 'w' command if available
            print("\n" + "=" * 70)
            print("Detailed User Activity (w command):")
            print("=" * 70)
            w_result = subprocess.run(['w'], capture_output=True, text=True)
            if w_result.returncode == 0:
                print(w_result.stdout)
                
        else:
            print(f"Error running 'who' command: {result.stderr}")
            return False
            
        return True
        
    except FileNotFoundError:
        print("Error: 'who' command not found")
        print("Trying alternative method...")
        
        # Alternative: read from /var/run/utmp or use 'users' command
        try:
            users_result = subprocess.run(['users'], capture_output=True, text=True)
            if users_result.returncode == 0:
                users = users_result.stdout.strip().split()
                print(f"\nConnected users: {', '.join(set(users))}")
                print(f"Total: {len(users)} session(s)")
                return True
        except:
            pass
            
        return False
        
    except Exception as e:
        print(f"Error: {e}")
        return False

if __name__ == "__main__":
    result = list_connected_users()
    sys.exit(0 if result else 1)
