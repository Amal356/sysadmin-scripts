package main

import (
	"fmt"
	"os"
	"syscall"
)

// Exercice 4: Surveiller l'espace disque
func main() {
	path := "/"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	if !checkDiskSpace(path) {
		os.Exit(1)
	}
}

func checkDiskSpace(path string) bool {
	var stat syscall.Statfs_t
	err := syscall.Statfs(path, &stat)
	if err != nil {
		fmt.Printf("Error checking disk space: %v\n", err)
		return false
	}

	// Calculate disk usage
	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bfree * uint64(stat.Bsize)
	used := total - free

	totalGB := float64(total) / (1024 * 1024 * 1024)
	usedGB := float64(used) / (1024 * 1024 * 1024)
	freeGB := float64(free) / (1024 * 1024 * 1024)

	freePercent := float64(free) / float64(total) * 100
	usedPercent := float64(used) / float64(total) * 100

	fmt.Printf("Disk Space Report for: %s\n", path)
	fmt.Println("==================================================")
	fmt.Printf("Total:     %8.2f GB\n", totalGB)
	fmt.Printf("Used:      %8.2f GB (%.1f%%)\n", usedGB, usedPercent)
	fmt.Printf("Free:      %8.2f GB (%.1f%%)\n", freeGB, freePercent)
	fmt.Println("==================================================")

	if freePercent < 10 {
		fmt.Printf("\n🚨 ALERT: Low disk space!\n")
		fmt.Printf("   Free space is only %.1f%% (%.2f GB)\n", freePercent, freeGB)
		fmt.Println("   Action required: Clean up disk space immediately!")
		return false
	} else {
		fmt.Printf("\n✓ Disk space is adequate (%.1f%% free)\n", freePercent)
		return true
	}
}
