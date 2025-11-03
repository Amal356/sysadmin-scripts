package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Exercice 1: Nettoyer les logs
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ex1_clean_logs.go <log_directory> [days]")
		fmt.Println("Example: go run ex1_clean_logs.go /var/log/myapp 7")
		os.Exit(1)
	}

	logDir := os.Args[1]
	days := 7
	if len(os.Args) > 2 {
		var err error
		days, err = strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Printf("Error: Invalid days value: %v\n", err)
			os.Exit(1)
		}
	}

	if err := cleanOldLogs(logDir, days); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

func cleanOldLogs(logDir string, days int) error {
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		return fmt.Errorf("directory %s does not exist", logDir)
	}

	cutoffTime := time.Now().AddDate(0, 0, -days)
	deletedCount := 0

	fmt.Printf("Cleaning logs older than %d days in %s\n", days, logDir)
	fmt.Printf("Cutoff date: %s\n", cutoffTime.Format("2006-01-02 15:04:05"))
	fmt.Println("========================================")

	err := filepath.Walk(logDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && filepath.Ext(path) == ".log" {
			if info.ModTime().Before(cutoffTime) {
				fmt.Printf("Deleting: %s (modified: %s)\n", path, info.ModTime().Format("2006-01-02 15:04:05"))
				if err := os.Remove(path); err != nil {
					fmt.Printf("Error deleting %s: %v\n", path, err)
				} else {
					deletedCount++
				}
			}
		}
		return nil
	})

	if err != nil {
		return err
	}

	fmt.Printf("\nTotal files deleted: %d\n", deletedCount)
	return nil
}
