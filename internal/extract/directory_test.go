package extract

import (
	"path/filepath"
	"sort"
	"testing"
)

func TestFromDirectory(t *testing.T) {
	root := filepath.Join("..", "..", "testdata")
	list, err := FromDirectory(root, nil)
	if err != nil {
		t.Fatalf("FromDirectory: %v", err)
	}
	// testdata has: Dockerfile (alpine:3.18, golang:1.21-alpine), docker-compose.yml (nginx:1.21, golang:1.21-alpine),
	// deployment.yaml, values.yaml (Helm)
	// Dedupe so we expect: alpine:3.18, golang:1.21-alpine, nginx:1.21, and possibly from manifests/helm
	sort.Strings(list.Images)
	if len(list.Images) < 2 {
		t.Errorf("expected at least 2 images, got %d: %v", len(list.Images), list.Images)
	}
	// Must include alpine and golang from Dockerfile
	hasAlpine := false
	hasGolang := false
	for _, img := range list.Images {
		if img == "alpine:3.18" {
			hasAlpine = true
		}
		if img == "golang:1.21-alpine" {
			hasGolang = true
		}
	}
	if !hasAlpine || !hasGolang {
		t.Errorf("expected alpine:3.18 and golang:1.21-alpine, got %v", list.Images)
	}
}
