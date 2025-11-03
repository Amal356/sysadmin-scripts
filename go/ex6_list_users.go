package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Exercice 6: Lister les utilisateurs
func main() {
	if !listConnectedUsers() {
		os.Exit(1)
	}
}

func listConnectedUsers() bool {
	fmt.Println("Connected Users Report")
	fmt.Println("======================================================================")

	// Use 'who' command
	whoCmd := exec.Command("who")
	output, err := whoCmd.Output()
	if err != nil {
		fmt.Printf("Error running 'who' command: %v\n", err)
		return false
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	if len(lines) > 0 && lines[0] != "" {
		fmt.Printf("\nTotal connected users: %d\n\n", len(lines))
		fmt.Printf("%-15s %-12s %-20s %s\n", "User", "Terminal", "Login Time", "From")
		fmt.Println("----------------------------------------------------------------------")

		for _, line := range lines {
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				user := parts[0]
				terminal := parts[1]
				loginTime := parts[2] + " " + parts[3]
				from := "local"
				if len(parts) > 4 {
					from = parts[4]
				}
				fmt.Printf("%-15s %-12s %-20s %s\n", user, terminal, loginTime, from)
			}
		}
	} else {
		fmt.Println("\nNo users currently connected")
	}

	// Show detailed info with 'w' command
	fmt.Println("\n======================================================================")
	fmt.Println("Detailed User Activity (w command):")
	fmt.Println("======================================================================")

	wCmd := exec.Command("w")
	wOutput, err := wCmd.Output()
	if err == nil {
		fmt.Println(string(wOutput))
	}

	return true
}
