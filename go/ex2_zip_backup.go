package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Exercice 2: Archive ZIP
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ex2_zip_backup.go <source_directory> [output_zip]")
		fmt.Println("Example: go run ex2_zip_backup.go /etc /tmp/backup.zip")
		os.Exit(1)
	}

	sourceDir := os.Args[1]
	outputZip := "/tmp/backup.zip"
	if len(os.Args) > 2 {
		outputZip = os.Args[2]
	}

	if err := createZipBackup(sourceDir, outputZip); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

func createZipBackup(sourceDir, outputZip string) error {
	if _, err := os.Stat(sourceDir); os.IsNotExist(err) {
		return fmt.Errorf("source directory %s does not exist", sourceDir)
	}

	fmt.Printf("Creating ZIP archive of %s\n", sourceDir)
	fmt.Printf("Output: %s\n", outputZip)
	fmt.Println("========================================")

	// Create output directory if needed
	outputDir := filepath.Dir(outputZip)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return err
	}

	// Create zip file
	zipFile, err := os.Create(outputZip)
	if err != nil {
		return err
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	fileCount := 0

	err = filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}

		zipEntry, err := zipWriter.Create(relPath)
		if err != nil {
			return err
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(zipEntry, file)
		if err != nil {
			return err
		}

		fileCount++
		fmt.Printf("Added: %s\n", relPath)
		return nil
	})

	if err != nil {
		return err
	}

	zipWriter.Close()
	zipFile.Close()

	// Get archive size
	fileInfo, _ := os.Stat(outputZip)
	zipSize := float64(fileInfo.Size()) / 1024

	fmt.Printf("\nArchive created successfully!\n")
	fmt.Printf("Files archived: %d\n", fileCount)
	fmt.Printf("Archive size: %.2f KB\n", zipSize)

	return nil
}
