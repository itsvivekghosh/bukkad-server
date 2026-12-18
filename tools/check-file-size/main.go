package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	hasErrors := false
	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".go") {
			return nil
		}
		if strings.Contains(path, "/vendor/") || strings.Contains(path, "/.git/") || strings.Contains(path, "/.github/") {
			return nil
		}
		if strings.HasSuffix(info.Name(), "_test.go") {
			return nil
		}
		// Exclude generated files
		if strings.Contains(path, "/gen/") || strings.Contains(path, "/target/") || strings.HasSuffix(info.Name(), ".pb.go") {
			return nil
		}

		// Read file and count lines
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines := strings.Count(string(content), "\n")
		if lines > 400 {
			fmt.Printf("FILE TOO LONG: %s (%d lines, max 400)\n", path, lines)
			hasErrors = true
		}
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error walking directory: %v\n", err)
		os.Exit(1)
	}
	if hasErrors {
		os.Exit(1)
	}
}