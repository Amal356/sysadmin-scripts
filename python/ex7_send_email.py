#!/usr/bin/env python3
# Exercice 7: Envoyer un email d'alerte

import sys
import smtplib
from email.mime.text import MIMEText
from email.mime.multipart import MIMEMultipart
from datetime import datetime

def send_alert_email(to_email, subject, message, smtp_server="localhost", smtp_port=25):
    from_email = "alert@system.local"
    
    print(f"Preparing to send email...")
    print(f"To: {to_email}")
    print(f"Subject: {subject}")
    print(f"SMTP Server: {smtp_server}:{smtp_port}")
    
    try:
        # Create message
        msg = MIMEMultipart()
        msg['From'] = from_email
        msg['To'] = to_email
        msg['Subject'] = subject
        msg['Date'] = datetime.now().strftime("%a, %d %b %Y %H:%M:%S %z")
        
        # Add message body
        body = f"""
{message}

---
This is an automated alert from the system monitoring service.
Sent at: {datetime.now().strftime("%Y-%m-%d %H:%M:%S")}
"""
        msg.attach(MIMEText(body, 'plain'))
        
        # Connect to SMTP server and send
        print("\nConnecting to SMTP server...")
        with smtplib.SMTP(smtp_server, smtp_port) as server:
            # Uncomment if authentication is required
            # server.login("username", "password")
            
            server.send_message(msg)
            print("✓ Email sent successfully!")
            return True
            
    except ConnectionRefusedError:
        print(f"✗ Error: Cannot connect to SMTP server {smtp_server}:{smtp_port}")
        print("  Make sure an SMTP server is running or configure a valid server.")
        return False
    except Exception as e:
        print(f"✗ Error sending email: {e}")
        return False

def send_via_mailx(to_email, subject, message):
    import subprocess
    
    try:
        print(f"Sending email via mailx command...")
        process = subprocess.Popen(
            ['mail', '-s', subject, to_email],
            stdin=subprocess.PIPE,
            text=True
        )
        process.communicate(input=message)
        
        if process.returncode == 0:
            print("✓ Email sent successfully via mailx!")
            return True
        else:
            print("✗ Error sending email via mailx")
            return False
            
    except FileNotFoundError:
        print("✗ 'mail' command not found")
        return False
    except Exception as e:
        print(f"✗ Error: {e}")
        return False

if __name__ == "__main__":
    if len(sys.argv) < 4:
        print("Usage: python ex7_send_email.py <to_email> <subject> <message> [smtp_server] [smtp_port]")
        print("Example: python ex7_send_email.py admin@example.com 'Disk Alert' 'Low disk space detected'")
        print("\nAlternatively, set SMTP_SERVER and SMTP_PORT environment variables")
        sys.exit(1)
    
    to = sys.argv[1]
    subj = sys.argv[2]
    msg = sys.argv[3]
    smtp_srv = sys.argv[4] if len(sys.argv) > 4 else "localhost"
    smtp_prt = int(sys.argv[5]) if len(sys.argv) > 5 else 25
    
    # Try SMTP first, fall back to mailx
    result = send_alert_email(to, subj, msg, smtp_srv, smtp_prt)
    
    if not result:
        print("\nTrying alternative method (mailx)...")
        result = send_via_mailx(to, subj, msg)
    
    sys.exit(0 if result else 1)
