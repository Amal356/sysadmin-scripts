#!/usr/bin/env python3
# Exercice 5: Redémarrer un service système

import sys
import subprocess

def restart_service(service_name):
    print(f"Attempting to restart service: {service_name}")
    
    try:
        # Check service status first
        print(f"\nChecking current status...")
        result = subprocess.run(
            ['systemctl', 'status', service_name],
            capture_output=True,
            text=True
        )
        
        # Restart the service
        print(f"\nRestarting {service_name}...")
        restart_result = subprocess.run(
            ['sudo', 'systemctl', 'restart', service_name],
            capture_output=True,
            text=True
        )
        
        if restart_result.returncode == 0:
            print(f"✓ Service {service_name} restarted successfully")
            
            # Verify it's running
            verify_result = subprocess.run(
                ['systemctl', 'is-active', service_name],
                capture_output=True,
                text=True
            )
            
            if verify_result.stdout.strip() == 'active':
                print(f"✓ Service is now active and running")
                return True
            else:
                print(f"⚠ Warning: Service may not be running properly")
                return False
        else:
            print(f"✗ Error restarting service: {restart_result.stderr}")
            return False
            
    except FileNotFoundError:
        print("Error: systemctl not found. This script requires systemd.")
        print("For other init systems, modify the script accordingly.")
        return False
    except Exception as e:
        print(f"Error: {e}")
        return False

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python ex5_restart_service.py <service_name>")
        print("Example: python ex5_restart_service.py nginx")
        print("\nNote: This script requires sudo privileges")
        sys.exit(1)
    
    service = sys.argv[1]
    result = restart_service(service)
    sys.exit(0 if result else 1)
