package extract

import (
	"bufio"
	"os"
	"regexp"
	"strings"

	"github.com/Ghostwritten/container-image-mcp/pkg/models"
)

var (
	fromRe   = regexp.MustCompile(`(?i)^\s*FROM\s+([^\s#]+)`)
	copyFrom = regexp.MustCompile(`(?i)COPY\s+.*?--from=([^\s#]+)`)
)

// FromDockerfile extracts image references from a Dockerfile (FROM, COPY --from=).
func FromDockerfile(path string) (*models.ImageRefList, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var refs []string
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		if m := fromRe.FindStringSubmatch(line); len(m) > 1 {
			ref := strings.TrimSpace(m[1])
			if ref != "" && ref != "scratch" {
				refs = append(refs, ref)
			}
		}
		if m := copyFrom.FindStringSubmatch(line); len(m) > 1 {
			ref := strings.TrimSpace(m[1])
			if ref != "" && ref != "0" {
				refs = append(refs, ref)
			}
		}
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	return &models.ImageRefList{
		Images:  models.DedupeImages(refs),
		Sources: []models.SourceInfo{{File: path, Refs: refs}},
	}, nil
}
