package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Exercice 5: Redémarrer un service
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ex5_restart_service.go <service_name>")
		fmt.Println("Example: go run ex5_restart_service.go nginx")
		fmt.Println("\nNote: This script requires sudo privileges")
		os.Exit(1)
	}

	serviceName := os.Args[1]
	if !restartService(serviceName) {
		os.Exit(1)
	}
}

func restartService(serviceName string) bool {
	fmt.Printf("Attempting to restart service: %s\n", serviceName)
	fmt.Println("========================================")

	// Check current status
	fmt.Println("\nChecking current status...")
	statusCmd := exec.Command("systemctl", "status", serviceName)
	statusOutput, _ := statusCmd.CombinedOutput()
	fmt.Println(string(statusOutput))

	// Restart the service
	fmt.Printf("\nRestarting %s...\n", serviceName)
	restartCmd := exec.Command("sudo", "systemctl", "restart", serviceName)
	if err := restartCmd.Run(); err != nil {
		fmt.Printf("✗ Error restarting service: %v\n", err)
		return false
	}

	fmt.Printf("✓ Service %s restarted successfully\n", serviceName)

	// Verify it's running
	isActiveCmd := exec.Command("systemctl", "is-active", serviceName)
	output, _ := isActiveCmd.Output()
	status := strings.TrimSpace(string(output))

	if status == "active" {
		fmt.Println("✓ Service is now active and running")
		return true
	} else {
		fmt.Println("⚠ Warning: Service may not be running properly")
		return false
	}
}
