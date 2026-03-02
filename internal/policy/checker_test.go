package policy

import (
	"testing"

	"github.com/Ghostwritten/container-image-mcp/pkg/models"
)

func TestCheck_NoLatest(t *testing.T) {
	list := &models.ImageRefList{
		Images: []string{"nginx:1.21", "redis:latest", "postgres"},
		Sources: []models.SourceInfo{
			{File: "docker-compose.yml", Refs: []string{"nginx:1.21", "redis:latest", "postgres"}},
		},
	}
	config := DefaultPolicy()
	config.NoLatest = true
	result := Check(list, config)
	if result.Passed {
		t.Error("expected violations for latest and implicit latest")
	}
	if len(result.Violations) < 2 {
		t.Errorf("expected at least 2 violations, got %d: %v", len(result.Violations), result.Violations)
	}
}

func TestCheck_NoLatest_Disabled(t *testing.T) {
	list := &models.ImageRefList{
		Images:  []string{"redis:latest"},
		Sources: []models.SourceInfo{{File: "compose.yml", Refs: []string{"redis:latest"}}},
	}
	config := DefaultPolicy()
	config.NoLatest = false
	result := Check(list, config)
	if !result.Passed {
		t.Errorf("no_latest disabled, expected pass, got violations: %v", result.Violations)
	}
}

func TestCheck_RegistryWhitelist(t *testing.T) {
	list := &models.ImageRefList{
		Images:  []string{"gcr.io/foo/bar:1.0", "docker.io/nginx:1.21"},
		Sources: []models.SourceInfo{{File: "k8s.yaml", Refs: []string{"gcr.io/foo/bar:1.0", "docker.io/nginx:1.21"}}},
	}
	config := DefaultPolicy()
	config.NoLatest = false
	config.RegistryWhitelist = []string{"docker.io", "gcr.io"}
	result := Check(list, config)
	if !result.Passed {
		t.Errorf("both registries allowed, expected pass: %v", result.Violations)
	}
}
