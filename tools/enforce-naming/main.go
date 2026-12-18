package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	modelPattern        = regexp.MustCompile(`(?i)^(.+)\.model\.go$`)
	repoPattern         = regexp.MustCompile(`(?i)^(.+)\.repo\.go$`)
	servicePattern      = regexp.MustCompile(`(?i)^(.+)\.service\.go$`)
	controllerPattern   = regexp.MustCompile(`(?i)^(.+)\.controller\.go$`)
	middlewarePattern   = regexp.MustCompile(`(?i)^(.+)\.middleware\.go$`)
	controllerDirPattern = regexp.MustCompile(`/controllers/`)
	modelDirPattern     = regexp.MustCompile(`/models/`)
	repoDirPattern      = regexp.MustCompile(`/repos/`)
	serviceDirPattern   = regexp.MustCompile(`/services/`)
	middlewareDirPattern = regexp.MustCompile(`/middleware/`)
	dtoRequestDirPattern = regexp.MustCompile(`/dto/request/`)
	dtoResponseDirPattern = regexp.MustCompile(`/dto/response/`)
)

func main() {
	err := filepath.Walk("services", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".go") {
			return nil
		}
		if strings.Contains(path, "/vendor/") || strings.Contains(path, "/.git/") {
			return nil
		}
		if strings.HasSuffix(info.Name(), "_test.go") {
			return nil
		}

		relPath := strings.TrimPrefix(path, "services/")
		parts := strings.Split(relPath, "/")
		if len(parts) < 2 {
			return nil
		}

		_ = parts[0] // serviceName, unused but kept for future use
		relativePath := strings.Join(parts[1:], "/")

		// Check directory structure
		if modelDirPattern.MatchString(relativePath) {
			if !modelPattern.MatchString(info.Name()) {
				fmt.Printf("NAMING ERROR: %s - Files in models/ must end with .model.go (got: %s)\n", path, info.Name())
				return nil
			}
		}
		if repoDirPattern.MatchString(relativePath) {
			if !repoPattern.MatchString(info.Name()) {
				fmt.Printf("NAMING ERROR: %s - Files in repos/ must end with .repo.go (got: %s)\n", path, info.Name())
				return nil
			}
		}
		if serviceDirPattern.MatchString(relativePath) {
			if !servicePattern.MatchString(info.Name()) {
				fmt.Printf("NAMING ERROR: %s - Files in services/ must end with .service.go (got: %s)\n", path, info.Name())
				return nil
			}
		}
		if controllerDirPattern.MatchString(relativePath) {
			if !controllerPattern.MatchString(info.Name()) && !middlewarePattern.MatchString(info.Name()) {
				fmt.Printf("NAMING ERROR: %s - Files in controllers/ must end with .controller.go or .middleware.go (got: %s)\n", path, info.Name())
				return nil
			}
		}
		if middlewareDirPattern.MatchString(relativePath) {
			if !middlewarePattern.MatchString(info.Name()) {
				fmt.Printf("NAMING ERROR: %s - Files in middleware/ must end with .middleware.go (got: %s)\n", path, info.Name())
				return nil
			}
		}
		if dtoRequestDirPattern.MatchString(relativePath) {
			if !strings.HasSuffix(info.Name(), ".request.go") {
				fmt.Printf("NAMING ERROR: %s - Files in dto/request/ must end with .request.go (got: %s)\n", path, info.Name())
				return nil
			}
		}
		if dtoResponseDirPattern.MatchString(relativePath) {
			if !strings.HasSuffix(info.Name(), ".response.go") {
				fmt.Printf("NAMING ERROR: %s - Files in dto/response/ must end with .response.go (got: %s)\n", path, info.Name())
				return nil
			}
		}

		// Check no files directly in internal/ (must be in subdir)
		pathParts := strings.Split(relPath, "/")
		if len(pathParts) == 2 && pathParts[1] == "internal" && info.Name() != "config.go" {
			fmt.Printf("STRUCTURE ERROR: %s - Files must not be directly in internal/ (except config.go)\n", path)
		}

		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error walking directory: %v\n", err)
		os.Exit(1)
	}
}