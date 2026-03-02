package extract

import (
	"os"
	"strings"

	"github.com/Ghostwritten/container-image-mcp/pkg/models"
	"gopkg.in/yaml.v3"
)

// FromCompose extracts image references from docker-compose YAML.
func FromCompose(path string) (*models.ImageRefList, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Services map[string]struct {
			Image string      `yaml:"image"`
			Build interface{} `yaml:"build"`
		} `yaml:"services"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	var refs []string
	for _, svc := range doc.Services {
		if svc.Image != "" {
			refs = append(refs, strings.TrimSpace(svc.Image))
		}
	}
	return &models.ImageRefList{
		Images:  models.DedupeImages(refs),
		Sources: []models.SourceInfo{{File: path, Refs: refs}},
	}, nil
}
