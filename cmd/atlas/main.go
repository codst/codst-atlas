package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/codst/codst-atlas/internal/content"
	"github.com/codst/codst-atlas/internal/render"
	"github.com/codst/codst-atlas/internal/server"
)

const (
	contentDir   = "content"
	templatesDir = "templates"
	staticDir    = "static"
	publicDir    = "public"
	serverAddr   = ":8080"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "build":
		if err := executeBuild(); err != nil {
			log.Fatalf("Build failed: %v", err)
		}

	case "serve":
		if os.Getenv("ATLAS_BASE_URL") == "" {
			if err := os.Setenv("ATLAS_BASE_URL", "http://localhost"+serverAddr); err != nil {
				log.Fatalf("Failed to set local base URL: %v", err)
			}
		}
		fmt.Println("Running initial site build before starting server...")
		if err := executeBuild(); err != nil {
			log.Fatalf("Initial build failed: %v", err)
		}

		if err := server.Start(serverAddr, publicDir); err != nil {
			log.Fatalf("Server error: %v", err)
		}

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %q\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

// executeBuild orchestrates loading content and rendering all static pages.
func executeBuild() error {
	startTime := time.Now()

	// 1. Load and parse all Markdown pages
	pages, err := content.LoadAll(contentDir)
	if err != nil {
		return fmt.Errorf("loading content: %w", err)
	}

	// 2. Render templates and copy static assets
	if err := render.Build(pages, templatesDir, staticDir, publicDir); err != nil {
		return fmt.Errorf("rendering site: %w", err)
	}

	elapsed := time.Since(startTime)
	fmt.Printf("Successfully built %d page(s) into ./%s in %s\n", len(pages), publicDir, elapsed)
	return nil
}

// printUsage outputs CLI help instructions to stderr.
func printUsage() {
	fmt.Fprintf(os.Stderr, "CODST ATLAS — Digital Fieldbook & Knowledge Engine\n\n")
	fmt.Fprintf(os.Stderr, "Usage:\n")
	fmt.Fprintf(os.Stderr, "  atlas <command>\n\n")
	fmt.Fprintf(os.Stderr, "Commands:\n")
	fmt.Fprintf(os.Stderr, "  build   Load content, compile templates, and output static site to ./%s\n", publicDir)
	fmt.Fprintf(os.Stderr, "  serve   Build site and start local HTTP development server on http://localhost%s\n", serverAddr)
}
