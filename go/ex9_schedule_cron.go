package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Exercice 9: Planifier une tâche cron
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ex9_schedule_cron.go <script_path> [cron_schedule]")
		fmt.Println("Example: go run ex9_schedule_cron.go /path/to/script.sh '0 2 * * *'")
		showCronHelp()
		os.Exit(1)
	}

	scriptPath := os.Args[1]
	cronSchedule := "0 2 * * *"
	if len(os.Args) > 2 {
		cronSchedule = os.Args[2]
	}

	if !addCronJob(scriptPath, cronSchedule) {
		os.Exit(1)
	}
}

func addCronJob(scriptPath, cronSchedule string) bool {
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		fmt.Printf("Error: Script %s does not exist\n", scriptPath)
		return false
	}

	// Make script executable
	os.Chmod(scriptPath, 0755)

	// Get absolute path
	absPath, _ := filepath.Abs(scriptPath)
	cronEntry := cronSchedule + " " + absPath

	fmt.Println("Adding cron job:")
	fmt.Printf("  Schedule: %s\n", cronSchedule)
	fmt.Printf("  Script: %s\n", absPath)
	fmt.Printf("  Cron entry: %s\n", cronEntry)
	fmt.Println("========================================")

	// Get current crontab
	crontabCmd := exec.Command("crontab", "-l")
	output, err := crontabCmd.Output()
	currentCrontab := ""
	if err == nil {
		currentCrontab = string(output)
	}

	// Check if job already exists
	if strings.Contains(currentCrontab, absPath) {
		fmt.Println("\n⚠ Warning: A cron job for this script already exists")
		fmt.Println("Current crontab entries:")
		fmt.Println(currentCrontab)

		fmt.Print("\nDo you want to add it anyway? (y/n): ")
		reader := bufio.NewReader(os.Stdin)
		response, _ := reader.ReadString('\n')
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(response)), "y") {
			fmt.Println("Cancelled")
			return false
		}
	}

	// Add new cron job
	newCrontab := strings.TrimSpace(currentCrontab) + "\n" + cronEntry + "\n"

	// Install new crontab
	installCmd := exec.Command("crontab", "-")
	stdin, err := installCmd.StdinPipe()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return false
	}

	if err := installCmd.Start(); err != nil {
		fmt.Println("Error: 'crontab' command not found")
		fmt.Println("\nAlternative: Manually add this line to your crontab:")
		fmt.Printf("  %s\n", cronEntry)
		fmt.Println("\nRun: crontab -e")
		return false
	}

	stdin.Write([]byte(newCrontab))
	stdin.Close()

	if err := installCmd.Wait(); err != nil {
		fmt.Println("\n✗ Error adding cron job")
		return false
	}

	fmt.Println("\n✓ Cron job added successfully!")
	fmt.Println("\nCurrent crontab:")
	listCmd := exec.Command("crontab", "-l")
	listOutput, _ := listCmd.Output()
	fmt.Println(string(listOutput))

	return true
}

func showCronHelp() {
	fmt.Println("\nCron Schedule Format:")
	fmt.Println("  * * * * *")
	fmt.Println("  │ │ │ │ │")
	fmt.Println("  │ │ │ │ └─── Day of week (0-7, Sunday=0 or 7)")
	fmt.Println("  │ │ │ └───── Month (1-12)")
	fmt.Println("  │ │ └─────── Day of month (1-31)")
	fmt.Println("  │ └───────── Hour (0-23)")
	fmt.Println("  └─────────── Minute (0-59)")
	fmt.Println("\nExamples:")
	fmt.Println("  0 2 * * *     - Every day at 2:00 AM")
	fmt.Println("  */15 * * * *  - Every 15 minutes")
	fmt.Println("  0 0 * * 0     - Every Sunday at midnight")
	fmt.Println("  0 9-17 * * 1-5 - Every hour from 9am to 5pm, Mon-Fri")
}
