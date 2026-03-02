package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/mcp"
)

const version = "0.0.1"

func main() {
	versionFlag := flag.Bool("version", false, "Print version and exit")
	backendFlag := flag.String("backend", "", "Preferred backend: skopeo, docker, podman, nerdctl, hpn")
	flag.Parse()

	if *versionFlag {
		fmt.Printf("container-image-mcp %s\n", version)
		os.Exit(0)
	}

	// Check for serve subcommand or default to serve
	args := flag.Args()
	if len(args) > 0 && args[0] == "serve" {
		args = args[1:]
	}

	authFile := os.Getenv("DOCKER_CONFIG")
	if authFile == "" {
		authFile = filepath.Join(os.Getenv("HOME"), ".docker", "config.json")
	} else {
		authFile = filepath.Join(authFile, "config.json")
	}
	if b := os.Getenv("BACKEND"); b != "" && *backendFlag == "" {
		*backendFlag = b
	}

	router := backend.NewRouter(*backendFlag, authFile)
	b, err := router.Select(context.Background())
	if err != nil {
		log.Fatalf("No backend available: %v. Install skopeo, docker, podman, or nerdctl.", err)
	}

	server := mcp.NewServer(b)
	if err := mcp.RunStdio(context.Background(), server); err != nil {
		log.Fatal(err)
	}
}
