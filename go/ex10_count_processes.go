package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
)

func main() {
	// Exercice 10: Compter les processus
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ex10_count_processes.go <username>")
		os.Exit(1)
	}

	username := os.Args[1]
	if !countUserProcesses(username) {
		os.Exit(1)
	}
}

func countUserProcesses(username string) bool {
	idCmd := exec.Command("id", username)
	if err := idCmd.Run(); err != nil {
		fmt.Printf("Error: User '%s' does not exist\n", username)
		return false
	}

	fmt.Printf("Counting processes for user: %s\n", username)
	fmt.Println("======================================================================")

	psCmd := exec.Command("ps", "-u", username, "-o", "pid,ppid,%cpu,%mem,comm")
	output, err := psCmd.Output()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return false
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	if len(lines) <= 1 {
		fmt.Printf("No processes found for user %s\n", username)
		return false
	}

	processes := lines[1:]
	processCount := len(processes)

	fmt.Printf("\nTotal processes: %d\n\n", processCount)
	fmt.Println(lines[0])
	fmt.Println("----------------------------------------------------------------------")

	displayCount := processCount
	if displayCount > 20 {
		displayCount = 20
	}

	for i := 0; i < displayCount; i++ {
		fmt.Println(processes[i])
	}

	if processCount > 20 {
		fmt.Printf("\n... and %d more processes\n", processCount-20)
	}

	cpuTotal := 0.0
	memTotal := 0.0
	for _, proc := range processes {
		parts := strings.Fields(proc)
		if len(parts) >= 4 {
			cpu, _ := strconv.ParseFloat(parts[2], 64)
			mem, _ := strconv.ParseFloat(parts[3], 64)
			cpuTotal += cpu
			memTotal += mem
		}
	}

	fmt.Println("\n======================================================================")
	fmt.Println("Resource Usage Summary:")
	fmt.Printf("Total CPU: %.1f%%\n", cpuTotal)
	fmt.Printf("Total Memory: %.1f%%\n", memTotal)

	return true
}
