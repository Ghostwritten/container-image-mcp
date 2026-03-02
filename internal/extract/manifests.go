package extract

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Ghostwritten/container-image-mcp/pkg/models"
	"gopkg.in/yaml.v3"
)

// FromManifests extracts image references from Kubernetes YAML manifest(s).
func FromManifests(paths []string) (*models.ImageRefList, error) {
	var allRefs []string
	var sources []models.SourceInfo
	for _, p := range paths {
		refs, err := fromManifestFile(p)
		if err != nil {
			return nil, err
		}
		if len(refs) > 0 {
			allRefs = append(allRefs, refs...)
			sources = append(sources, models.SourceInfo{File: p, Refs: refs})
		}
	}
	return &models.ImageRefList{
		Images:  models.DedupeImages(allRefs),
		Sources: sources,
	}, nil
}

func fromManifestFile(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	// Support multi-doc YAML
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	var refs []string
	for {
		var doc map[string]interface{}
		if err := dec.Decode(&doc); err != nil {
			break
		}
		refs = append(refs, extractImagesFromYAML(doc)...)
	}
	return refs, nil
}

func extractImagesFromYAML(m map[string]interface{}) []string {
	var refs []string
	for k, v := range m {
		switch k {
		case "image":
			if s, ok := v.(string); ok && s != "" {
				refs = append(refs, s)
			}
		case "containers", "initContainers":
			if arr, ok := v.([]interface{}); ok {
				for _, item := range arr {
					if c, ok := item.(map[string]interface{}); ok {
						if img, ok := c["image"].(string); ok && img != "" {
							refs = append(refs, img)
						}
					}
				}
			}
		case "spec", "template":
			if child, ok := v.(map[string]interface{}); ok {
				refs = append(refs, extractImagesFromYAML(child)...)
			}
		default:
			if child, ok := v.(map[string]interface{}); ok {
				refs = append(refs, extractImagesFromYAML(child)...)
			}
			if arr, ok := v.([]interface{}); ok {
				for _, item := range arr {
					if child, ok := item.(map[string]interface{}); ok {
						refs = append(refs, extractImagesFromYAML(child)...)
					}
				}
			}
		}
	}
	return refs
}

// FromManifestGlob extracts from files matching the glob pattern.
func FromManifestGlob(pattern string) (*models.ImageRefList, error) {
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	return FromManifests(matches)
}
