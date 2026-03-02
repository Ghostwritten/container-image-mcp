package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Ghostwritten/container-image-mcp/internal/executor"
	"github.com/Ghostwritten/container-image-mcp/pkg/models"
)

const skopeoCmd = "skopeo"

// SkopeoBackend implements Backend using Skopeo CLI.
// Skopeo does not require a daemon; copy maps to pull/push, inspect is direct.
// Load and List are not supported (return ErrNotSupported).
type SkopeoBackend struct {
	exec     *executor.RunOpts
	authFile string
}

// NewSkopeoBackend creates a SkopeoBackend.
func NewSkopeoBackend(authFile string) *SkopeoBackend {
	return &SkopeoBackend{
		exec:     &executor.RunOpts{},
		authFile: authFile,
	}
}

// Name returns "skopeo".
func (b *SkopeoBackend) Name() string {
	return "skopeo"
}

// Pull copies images from registry to local dir or docker-archive.
func (b *SkopeoBackend) Pull(ctx context.Context, images []string, opts models.PullOpts) (stdout, stderr string, err error) {
	return b.PullToPath(ctx, images, opts.Path, opts)
}

// PullToPath pulls images to the given path (dir or .tar file).
func (b *SkopeoBackend) PullToPath(ctx context.Context, images []string, path string, opts models.PullOpts) (stdout, stderr string, err error) {
	if path == "" {
		path = "./images"
	}
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	// Single image to tar
	if len(images) == 1 && (strings.HasSuffix(path, ".tar") || strings.HasSuffix(path, ".tar.gz")) {
		src := ensureDockerPrefix(images[0])
		dst := "docker-archive:" + path
		args := []string{"copy"}
		if b.authFile != "" {
			args = append(args, "--authfile", b.authFile)
		}
		if opts.AllPlatforms {
			args = append(args, "--all")
		}
		args = append(args, src, dst)
		return executor.Run(ctx, skopeoCmd, args, b.exec)
	}
	// Multiple images or dir: create subdirs per image
	_ = os.MkdirAll(path, 0755)
	var allOut, allErr []string
	for _, img := range images {
		src := ensureDockerPrefix(img)
		dir := filepath.Join(path, sanitizeImageRef(img))
		_ = os.MkdirAll(dir, 0755)
		dst := "dir:" + dir
		args := []string{"copy"}
		if b.authFile != "" {
			args = append(args, "--authfile", b.authFile)
		}
		if opts.AllPlatforms {
			args = append(args, "--all")
		}
		args = append(args, src, dst)
		o, e, err := executor.Run(ctx, skopeoCmd, args, b.exec)
		if err != nil {
			return strings.Join(allOut, "\n"), strings.Join(allErr, "\n"), fmt.Errorf("skopeo copy %s: %w\nstderr: %s", img, err, e)
		}
		allOut = append(allOut, o)
		if e != "" {
			allErr = append(allErr, e)
		}
	}
	return strings.Join(allOut, "\n"), strings.Join(allErr, "\n"), nil
}

// Push copies images from local to registry.
func (b *SkopeoBackend) Push(ctx context.Context, images []string, registry string, opts models.PushOpts) (stdout, stderr string, err error) {
	if len(images) == 0 {
		return "", "", fmt.Errorf("no images to push")
	}
	var allOut, allErr []string
	for _, img := range images {
		src := ensureDockerPrefix(img)
		dstRef := retagForRegistry(img, registry)
		dst := ensureDockerPrefix(dstRef)
		args := []string{"copy"}
		if b.authFile != "" {
			args = append(args, "--authfile", b.authFile)
		}
		if opts.AllPlatforms {
			args = append(args, "--all")
		}
		args = append(args, src, dst)
		o, e, err := executor.Run(ctx, skopeoCmd, args, b.exec)
		if err != nil {
			return strings.Join(allOut, "\n"), strings.Join(allErr, "\n"), fmt.Errorf("skopeo copy %s -> %s: %w\nstderr: %s", img, dstRef, err, e)
		}
		allOut = append(allOut, o)
		if e != "" {
			allErr = append(allErr, e)
		}
	}
	return strings.Join(allOut, "\n"), strings.Join(allErr, "\n"), nil
}

// Save copies images to docker-archive (tar).
func (b *SkopeoBackend) Save(ctx context.Context, images []string, path string) (stdout, stderr string, err error) {
	if len(images) == 0 {
		return "", "", fmt.Errorf("no images to save")
	}
	if len(images) == 1 {
		src := ensureDockerPrefix(images[0])
		dst := "docker-archive:" + path
		args := []string{"copy"}
		if b.authFile != "" {
			args = append(args, "--authfile", b.authFile)
		}
		args = append(args, src, dst)
		return executor.Run(ctx, skopeoCmd, args, b.exec)
	}
	// Multiple images: use dir: then we could bundle, but skopeo docker-archive typically is single-image
	// For multi-image tar, we'd need to use docker save or similar. Skopeo supports multi-image
	// with docker-archive and --additional-tag. Let's do first image to path, rest as additional-tag
	src := ensureDockerPrefix(images[0])
	dst := "docker-archive:" + path
	args := []string{"copy"}
	if b.authFile != "" {
		args = append(args, "--authfile", b.authFile)
	}
	for _, img := range images[1:] {
		args = append(args, "--additional-tag", img)
	}
	args = append(args, src, dst)
	return executor.Run(ctx, skopeoCmd, args, b.exec)
}

// Load is not supported by Skopeo (no daemon).
func (b *SkopeoBackend) Load(ctx context.Context, path string) (stdout, stderr string, err error) {
	return "", "", ErrNotSupported
}

// List is not supported by Skopeo (no local image list).
func (b *SkopeoBackend) List(ctx context.Context, source models.ListSource) ([]models.ImageInfo, error) {
	return nil, ErrNotSupported
}

// Inspect returns manifest/metadata for an image.
func (b *SkopeoBackend) Inspect(ctx context.Context, ref string) (*models.ManifestInfo, error) {
	src := ensureDockerPrefix(ref)
	args := []string{"inspect", "--raw"}
	if b.authFile != "" {
		args = append(args, "--authfile", b.authFile)
	}
	args = append(args, src)
	stdout, stderr, err := executor.Run(ctx, skopeoCmd, args, b.exec)
	if err != nil {
		return nil, fmt.Errorf("skopeo inspect: %w\nstderr: %s", err, stderr)
	}
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	info := &models.ManifestInfo{
		Config: raw,
	}
	if d, ok := raw["config"].(map[string]interface{}); ok {
		if ar, ok := d["architecture"].(string); ok {
			info.Arch = ar
		}
		if osVal, ok := d["os"].(string); ok {
			info.OS = osVal
		}
	}
	if digest, ok := raw["digest"].(string); ok {
		info.Digest = digest
	} else if layers, ok := raw["layers"].([]interface{}); ok && len(layers) > 0 {
		// OCI manifest may have layers with digests
		if l0, ok := layers[0].(map[string]interface{}); ok {
			if d, ok := l0["digest"].(string); ok {
				info.Digest = d
			}
		}
	}
	return info, nil
}

func ensureDockerPrefix(ref string) string {
	if ref == "" {
		return ref
	}
	if !strings.HasPrefix(ref, "docker://") &&
		!strings.HasPrefix(ref, "dir:") &&
		!strings.HasPrefix(ref, "containers-storage:") &&
		!strings.HasPrefix(ref, "docker-archive:") {
		return "docker://" + ref
	}
	return ref
}

func retagForRegistry(img, registry string) string {
	// Strip existing registry, add new one
	parts := strings.SplitN(img, "/", 2)
	var repoTag string
	if len(parts) == 2 && (strings.Contains(parts[0], ".") || strings.Contains(parts[0], ":")) {
		repoTag = parts[1]
	} else {
		repoTag = img
	}
	return strings.TrimSuffix(registry, "/") + "/" + repoTag
}

func sanitizeImageRef(ref string) string {
	s := strings.ReplaceAll(ref, "/", "_")
	s = strings.ReplaceAll(s, ":", "_")
	return s
}
