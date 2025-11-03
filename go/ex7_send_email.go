package main

import (
	"fmt"
	"net/smtp"
	"os"
	"os/exec"
	"time"
)

// Exercice 7: Envoyer un email
func main() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: go run ex7_send_email.go <to_email> <subject> <message> [smtp_server] [smtp_port]")
		fmt.Println("Example: go run ex7_send_email.go admin@example.com 'Disk Alert' 'Low disk space detected'")
		os.Exit(1)
	}

	toEmail := os.Args[1]
	subject := os.Args[2]
	message := os.Args[3]
	smtpServer := "localhost"
	smtpPort := "25"

	if len(os.Args) > 4 {
		smtpServer = os.Args[4]
	}
	if len(os.Args) > 5 {
		smtpPort = os.Args[5]
	}

	// Try SMTP first
	if !sendAlertEmail(toEmail, subject, message, smtpServer, smtpPort) {
		fmt.Println("\nTrying alternative method (mailx)...")
		if !sendViaMailx(toEmail, subject, message) {
			os.Exit(1)
		}
	}
}

func sendAlertEmail(toEmail, subject, message, smtpServer, smtpPort string) bool {
	fromEmail := "alert@system.local"

	fmt.Println("Preparing to send email...")
	fmt.Printf("To: %s\n", toEmail)
	fmt.Printf("Subject: %s\n", subject)
	fmt.Printf("SMTP Server: %s:%s\n", smtpServer, smtpPort)

	// Compose email
	body := fmt.Sprintf("From: %s\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"Date: %s\r\n"+
		"\r\n"+
		"%s\n\n"+
		"---\n"+
		"This is an automated alert from the system monitoring service.\n"+
		"Sent at: %s\n",
		fromEmail, toEmail, subject,
		time.Now().Format(time.RFC1123Z),
		message,
		time.Now().Format("2006-01-02 15:04:05"))

	// Connect to SMTP server
	fmt.Println("\nConnecting to SMTP server...")
	addr := smtpServer + ":" + smtpPort
	err := smtp.SendMail(addr, nil, fromEmail, []string{toEmail}, []byte(body))

	if err != nil {
		fmt.Printf("✗ Error: Cannot connect to SMTP server: %v\n", err)
		fmt.Println("  Make sure an SMTP server is running or configure a valid server.")
		return false
	}

	fmt.Println("✓ Email sent successfully!")
	return true
}

func sendViaMailx(toEmail, subject, message string) bool {
	fmt.Println("Sending email via mail command...")

	cmd := exec.Command("mail", "-s", subject, toEmail)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		fmt.Printf("✗ Error: %v\n", err)
		return false
	}

	if err := cmd.Start(); err != nil {
		fmt.Println("✗ 'mail' command not found")
		return false
	}

	stdin.Write([]byte(message))
	stdin.Close()

	if err := cmd.Wait(); err != nil {
		fmt.Println("✗ Error sending email via mail")
		return false
	}

	fmt.Println("✓ Email sent successfully via mail!")
	return true
}
