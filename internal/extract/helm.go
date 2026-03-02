package extract

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Ghostwritten/container-image-mcp/pkg/models"
)

var imageRe = regexp.MustCompile(`(?i)image:\s*["']?([^\s"']+)["']?`)

// FromHelm extracts image references from a Helm chart.
// Simplified: scans values.yaml and templates for image: fields.
func FromHelm(chartPath string) (*models.ImageRefList, error) {
	var allRefs []string
	var sources []models.SourceInfo

	valuesPath := filepath.Join(chartPath, "values.yaml")
	if data, err := os.ReadFile(valuesPath); err == nil {
		refs := imageRe.FindAllStringSubmatch(string(data), -1)
		for _, m := range refs {
			if len(m) > 1 && m[1] != "" {
				allRefs = append(allRefs, strings.TrimSpace(m[1]))
			}
		}
		if len(refs) > 0 {
			var r []string
			for _, m := range refs {
				if len(m) > 1 {
					r = append(r, m[1])
				}
			}
			sources = append(sources, models.SourceInfo{File: valuesPath, Refs: r})
		}
	}

	templatesPath := filepath.Join(chartPath, "templates")
	if entries, err := os.ReadDir(templatesPath); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := filepath.Join(templatesPath, e.Name())
			data, err := os.ReadFile(name)
			if err != nil {
				continue
			}
			refs := imageRe.FindAllStringSubmatch(string(data), -1)
			for _, m := range refs {
				if len(m) > 1 && m[1] != "" && !strings.HasPrefix(m[1], "{{") {
					allRefs = append(allRefs, strings.TrimSpace(m[1]))
				}
			}
			if len(refs) > 0 {
				var r []string
				for _, m := range refs {
					if len(m) > 1 && !strings.HasPrefix(m[1], "{{") {
						r = append(r, m[1])
					}
				}
				if len(r) > 0 {
					sources = append(sources, models.SourceInfo{File: name, Refs: r})
				}
			}
		}
	}

	return &models.ImageRefList{
		Images:  models.DedupeImages(allRefs),
		Sources: sources,
	}, nil
}
