package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// Exercice 3: Vérifier un site web
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ex3_check_website.go <url>")
		fmt.Println("Example: go run ex3_check_website.go https://example.com")
		os.Exit(1)
	}

	url := os.Args[1]
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	if !checkWebsite(url) {
		os.Exit(1)
	}
}

func checkWebsite(url string) bool {
	fmt.Printf("Checking website: %s\n", url)
	fmt.Println("========================================")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		fmt.Printf("✗ ERROR: Cannot reach website - %v\n", err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		fmt.Printf("✓ SUCCESS: Website is accessible (HTTP %d)\n", resp.StatusCode)
		fmt.Println("  Response time: OK")
		return true
	} else {
		fmt.Printf("⚠ WARNING: Website returned HTTP %d\n", resp.StatusCode)
		return false
	}
}
