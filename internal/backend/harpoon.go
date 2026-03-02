package backend

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Ghostwritten/container-image-mcp/internal/executor"
	"github.com/Ghostwritten/container-image-mcp/pkg/models"
)

const hpnCmd = "hpn"

// HarpoonBackend implements Backend using Harpoon (hpn) CLI.
// Harpoon supports batch operations and multiple runtimes.
type HarpoonBackend struct {
	exec     *executor.RunOpts
	authFile string
}

// NewHarpoonBackend creates a HarpoonBackend.
func NewHarpoonBackend(authFile string) *HarpoonBackend {
	return &HarpoonBackend{
		exec:     &executor.RunOpts{},
		authFile: authFile,
	}
}

// Name returns "hpn".
func (b *HarpoonBackend) Name() string {
	return "hpn"
}

// Pull pulls images using hpn pull.
func (b *HarpoonBackend) Pull(ctx context.Context, images []string, opts models.PullOpts) (stdout, stderr string, err error) {
	if len(images) == 0 {
		return "", "", fmt.Errorf("no images to pull")
	}
	args := []string{"pull"}
	if b.authFile != "" {
		args = append(args, "--authfile", b.authFile)
	}
	args = append(args, images...)
	return executor.Run(ctx, hpnCmd, args, b.exec)
}

// Push pushes images using hpn push.
func (b *HarpoonBackend) Push(ctx context.Context, images []string, registry string, opts models.PushOpts) (stdout, stderr string, err error) {
	if len(images) == 0 {
		return "", "", fmt.Errorf("no images to push")
	}
	args := []string{"push", "--registry", registry}
	if b.authFile != "" {
		args = append(args, "--authfile", b.authFile)
	}
	args = append(args, images...)
	return executor.Run(ctx, hpnCmd, args, b.exec)
}

// Save saves images using hpn save.
func (b *HarpoonBackend) Save(ctx context.Context, images []string, path string) (stdout, stderr string, err error) {
	if len(images) == 0 {
		return "", "", fmt.Errorf("no images to save")
	}
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	args := append([]string{"save", "-o", path}, images...)
	return executor.Run(ctx, hpnCmd, args, b.exec)
}

// Load loads images using hpn load.
func (b *HarpoonBackend) Load(ctx context.Context, path string) (stdout, stderr string, err error) {
	args := []string{"load", "-i", path}
	return executor.Run(ctx, hpnCmd, args, b.exec)
}

// List lists images. Harpoon list syntax may vary - use images subcommand.
func (b *HarpoonBackend) List(ctx context.Context, source models.ListSource) ([]models.ImageInfo, error) {
	if source.Type != "runtime" && source.Type != "" {
		return nil, ErrNotSupported
	}
	args := []string{"images"}
	stdout, stderr, err := executor.Run(ctx, hpnCmd, args, b.exec)
	if err != nil {
		return nil, fmt.Errorf("hpn images: %w\nstderr: %s", err, stderr)
	}
	// Harpoon output format may differ; return raw info for now
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	var list []models.ImageInfo
	for i, line := range lines {
		if line == "" || i == 0 && strings.HasPrefix(line, "REPOSITORY") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			list = append(list, models.ImageInfo{
				ID:       parts[2],
				RepoTags: []string{parts[0] + ":" + parts[1]},
			})
		}
	}
	return list, nil
}

// Inspect returns manifest using hpn inspect or falls back to skopeo-style.
func (b *HarpoonBackend) Inspect(ctx context.Context, ref string) (*models.ManifestInfo, error) {
	args := []string{"inspect", ref}
	stdout, stderr, err := executor.Run(ctx, hpnCmd, args, b.exec)
	if err != nil {
		return nil, fmt.Errorf("hpn inspect: %w\nstderr: %s", err, stderr)
	}
	info := &models.ManifestInfo{
		Config: map[string]interface{}{"raw": stdout},
	}
	return info, nil
}
