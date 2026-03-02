package extract

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Ghostwritten/container-image-mcp/pkg/models"
)

// FromDirectory recursively scans a directory for Dockerfile, K8s manifests, compose, and Helm charts.
func FromDirectory(root string, ignore []string) (*models.ImageRefList, error) {
	ignoreSet := make(map[string]bool)
	for _, p := range ignore {
		ignoreSet[strings.TrimSpace(p)] = true
	}
	ignoreSet[".git"] = true
	ignoreSet["node_modules"] = true
	ignoreSet[".gitignore"] = true

	var allRefs []string
	var sources []models.SourceInfo

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		base := filepath.Base(path)
		if ignoreSet[base] {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.IsDir() {
			return nil
		}
		baseLower := strings.ToLower(base)
		if baseLower == "dockerfile" || strings.HasPrefix(baseLower, "dockerfile.") {
			list, err := FromDockerfile(path)
			if err == nil && len(list.Images) > 0 {
				allRefs = append(allRefs, list.Images...)
				sources = append(sources, list.Sources...)
			}
		} else if baseLower == "docker-compose.yml" || baseLower == "docker-compose.yaml" ||
			baseLower == "compose.yml" || baseLower == "compose.yaml" {
			list, err := FromCompose(path)
			if err == nil && len(list.Images) > 0 {
				allRefs = append(allRefs, list.Images...)
				sources = append(sources, list.Sources...)
			}
		} else if baseLower == "values.yaml" {
			// Could be Helm; check if Chart.yaml exists in parent
			chartDir := filepath.Dir(path)
			if _, err := os.Stat(filepath.Join(chartDir, "Chart.yaml")); err == nil {
				list, err := FromHelm(chartDir)
				if err == nil && len(list.Images) > 0 {
					allRefs = append(allRefs, list.Images...)
					sources = append(sources, list.Sources...)
				}
			}
		} else {
			if strings.HasSuffix(strings.ToLower(path), "dockerfile") ||
				strings.HasSuffix(strings.ToLower(path), ".dockerfile") {
				list, err := FromDockerfile(path)
				if err == nil && len(list.Images) > 0 {
					allRefs = append(allRefs, list.Images...)
					sources = append(sources, list.Sources...)
				}
			}
			// K8s manifests: .yaml/.yml in common deploy dirs or named deployment, etc.
			ext := filepath.Ext(path)
			if ext == ".yaml" || ext == ".yml" {
				list, err := FromManifests([]string{path})
				if err == nil && len(list.Images) > 0 {
					allRefs = append(allRefs, list.Images...)
					sources = append(sources, list.Sources...)
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Helm charts: Chart.yaml presence
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || filepath.Base(path) != "Chart.yaml" {
			return nil
		}
		chartDir := filepath.Dir(path)
		list, err := FromHelm(chartDir)
		if err == nil && len(list.Images) > 0 {
			allRefs = append(allRefs, list.Images...)
			for _, s := range list.Sources {
				found := false
				for _, existing := range sources {
					if existing.File == s.File {
						found = true
						break
					}
				}
				if !found {
					sources = append(sources, s)
				}
			}
		}
		return nil
	})

	return &models.ImageRefList{
		Images:  models.DedupeImages(allRefs),
		Sources: sources,
	}, nil
}
