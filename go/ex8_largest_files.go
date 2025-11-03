package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

// Exercice 8: Trouver les plus gros fichiers
type FileInfo struct {
	Path string
	Size int64
}

func main() {
	directory := "."
	count := 5

	if len(os.Args) > 1 {
		directory = os.Args[1]
	}
	if len(os.Args) > 2 {
		var err error
		count, err = strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Printf("Error: Invalid count value: %v\n", err)
			os.Exit(1)
		}
	}

	if !findLargestFiles(directory, count) {
		os.Exit(1)
	}
}

func findLargestFiles(directory string, count int) bool {
	if _, err := os.Stat(directory); os.IsNotExist(err) {
		fmt.Printf("Error: Directory %s does not exist\n", directory)
		return false
	}

	fmt.Printf("Searching for %d largest files in: %s\n", count, directory)
	fmt.Println("================================================================================")

	var files []FileInfo

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}

		if !info.IsDir() {
			files = append(files, FileInfo{
				Path: path,
				Size: info.Size(),
			})
		}
		return nil
	})

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return false
	}

	if len(files) == 0 {
		fmt.Println("No files found in directory")
		return false
	}

	// Sort by size (descending)
	sort.Slice(files, func(i, j int) bool {
		return files[i].Size > files[j].Size
	})

	// Get top N files
	if count > len(files) {
		count = len(files)
	}
	largestFiles := files[:count]

	fmt.Printf("\nTop %d largest files:\n\n", count)
	fmt.Printf("%-4s %-15s %s\n", "#", "Size", "File Path")
	fmt.Println("--------------------------------------------------------------------------------")

	for idx, file := range largestFiles {
		relPath, _ := filepath.Rel(directory, file.Path)
		fmt.Printf("%-4d %-15s %s\n", idx+1, formatSize(file.Size), relPath)
	}

	// Show summary
	var totalSize int64
	for _, file := range files {
		totalSize += file.Size
	}

	var largestTotal int64
	for _, file := range largestFiles {
		largestTotal += file.Size
	}

	percentage := float64(largestTotal) / float64(totalSize) * 100

	fmt.Println("\n================================================================================")
	fmt.Printf("Total files scanned: %d\n", len(files))
	fmt.Printf("Total size of all files: %s\n", formatSize(totalSize))
	fmt.Printf("Size of %d largest files: %s (%.1f%%)\n", count, formatSize(largestTotal), percentage)

	return true
}

func formatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}
