#!/bin/bash
# Exercice 7: Envoyer un email

TO_EMAIL="${1}"
SUBJECT="${2}"
MESSAGE="${3}"

if [ -z "$TO_EMAIL" ] || [ -z "$SUBJECT" ] || [ -z "$MESSAGE" ]; then
    echo "Usage: $0 <to_email> <subject> <message>"
    echo "Example: $0 admin@example.com 'Disk Alert' 'Low disk space detected'"
    exit 1
fi

echo "Preparing to send email..."
echo "To: $TO_EMAIL"
echo "Subject: $SUBJECT"
echo "========================================"

# Create email body
EMAIL_BODY="$MESSAGE

---
This is an automated alert from the system monitoring service.
Sent at: $(date '+%Y-%m-%d %H:%M:%S')
Hostname: $(hostname)
"

# Try to send email using mail command
if command -v mail &> /dev/null; then
    echo "$EMAIL_BODY" | mail -s "$SUBJECT" "$TO_EMAIL"
    if [ $? -eq 0 ]; then
        echo "✓ Email sent successfully via mail command!"
        exit 0
    fi
elif command -v mailx &> /dev/null; then
    echo "$EMAIL_BODY" | mailx -s "$SUBJECT" "$TO_EMAIL"
    if [ $? -eq 0 ]; then
        echo "✓ Email sent successfully via mailx command!"
        exit 0
    fi
elif command -v sendmail &> /dev/null; then
    # Use sendmail
    (
        echo "To: $TO_EMAIL"
        echo "Subject: $SUBJECT"
        echo "From: alert@$(hostname)"
        echo ""
        echo "$EMAIL_BODY"
    ) | sendmail -t
    if [ $? -eq 0 ]; then
        echo "✓ Email sent successfully via sendmail!"
        exit 0
    fi
fi

echo "✗ Error: No mail command available (mail, mailx, or sendmail)"
echo "Please install mailutils or configure an SMTP server"
exit 1
