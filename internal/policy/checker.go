package policy

import (
	"strings"

	"github.com/Ghostwritten/container-image-mcp/pkg/models"
)

// PolicyConfig defines rules to check.
type PolicyConfig struct {
	NoLatest         bool     `json:"no_latest"`          // forbid latest tag
	MustUseDigest    bool     `json:"must_use_digest"`    // require digest reference
	RegistryWhitelist []string `json:"registry_whitelist"` // empty = allow all
}

// DefaultPolicy returns a sensible default policy.
func DefaultPolicy() PolicyConfig {
	return PolicyConfig{
		NoLatest:         true,
		MustUseDigest:    false,
		RegistryWhitelist: nil,
	}
}

// Violation describes a policy violation.
type Violation struct {
	Rule  string `json:"rule"`
	File  string `json:"file"`
	Image string `json:"image"`
	Line  int    `json:"line,omitempty"`
}

// CheckResult is the output of policy check.
type CheckResult struct {
	Passed     bool         `json:"passed"`
	Violations []Violation  `json:"violations"`
}

// Check runs policy checks on the extracted image list.
func Check(list *models.ImageRefList, config PolicyConfig) CheckResult {
	imageToFile := buildImageToFile(list)
	var violations []Violation
	for _, img := range list.Images {
		file := imageToFile[img]
		if file == "" {
			file = "unknown"
		}
		v := checkImage(img, file, config)
		violations = append(violations, v...)
	}
	return CheckResult{
		Passed:     len(violations) == 0,
		Violations: violations,
	}
}

func buildImageToFile(list *models.ImageRefList) map[string]string {
	m := make(map[string]string)
	for _, s := range list.Sources {
		for _, ref := range s.Refs {
			m[ref] = s.File
		}
	}
	return m
}

func checkImage(img, file string, config PolicyConfig) []Violation {
	var v []Violation
	if config.NoLatest {
		if strings.HasSuffix(img, ":latest") || !strings.Contains(img, ":") {
			v = append(v, Violation{Rule: "no_latest", File: file, Image: img})
		}
	}
	if config.MustUseDigest {
		if !strings.Contains(img, "@sha256:") && !strings.Contains(img, "@sha512:") {
			v = append(v, Violation{Rule: "must_use_digest", File: file, Image: img})
		}
	}
	if len(config.RegistryWhitelist) > 0 {
		registry := extractRegistry(img)
		allowed := false
		for _, w := range config.RegistryWhitelist {
			if registry == w || strings.HasPrefix(registry, w) {
				allowed = true
				break
			}
		}
		if !allowed && registry != "" {
			v = append(v, Violation{Rule: "registry_whitelist", File: file, Image: img})
		}
	}
	return v
}

func extractRegistry(img string) string {
	// nginx:1.21 -> docker.io (implied)
	// gcr.io/foo/bar:1.0 -> gcr.io
	// myregistry:5000/foo:tag -> myregistry:5000
	idx := strings.Index(img, "/")
	if idx < 0 {
		return "docker.io"
	}
	first := img[:idx]
	if strings.Contains(first, ".") || strings.Contains(first, ":") {
		return first
	}
	return "docker.io"
}
