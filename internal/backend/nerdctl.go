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

const nerdctlCmd = "nerdctl"

// NerdctlBackend implements Backend using nerdctl CLI (containerd, Docker-compatible).
type NerdctlBackend struct {
	exec *executor.RunOpts
}

// NewNerdctlBackend creates a NerdctlBackend.
func NewNerdctlBackend() *NerdctlBackend {
	return &NerdctlBackend{exec: &executor.RunOpts{}}
}

// Name returns "nerdctl".
func (b *NerdctlBackend) Name() string {
	return "nerdctl"
}

// Pull pulls images using nerdctl pull.
func (b *NerdctlBackend) Pull(ctx context.Context, images []string, opts models.PullOpts) (stdout, stderr string, err error) {
	if len(images) == 0 {
		return "", "", fmt.Errorf("no images to pull")
	}
	var allOut, allErr []string
	for _, img := range images {
		args := []string{"pull", img}
		o, e, err := executor.Run(ctx, nerdctlCmd, args, b.exec)
		if err != nil {
			return strings.Join(allOut, "\n"), strings.Join(allErr, "\n"), fmt.Errorf("nerdctl pull %s: %w\nstderr: %s", img, err, e)
		}
		allOut = append(allOut, o)
		if e != "" {
			allErr = append(allErr, e)
		}
	}
	return strings.Join(allOut, "\n"), strings.Join(allErr, "\n"), nil
}

// Push pushes images using nerdctl push.
func (b *NerdctlBackend) Push(ctx context.Context, images []string, registry string, opts models.PushOpts) (stdout, stderr string, err error) {
	if len(images) == 0 {
		return "", "", fmt.Errorf("no images to push")
	}
	var allOut, allErr []string
	for _, img := range images {
		dstRef := retagForRegistry(img, registry)
		tagArgs := []string{"tag", img, dstRef}
		if _, _, err := executor.Run(ctx, nerdctlCmd, tagArgs, b.exec); err != nil {
			return strings.Join(allOut, "\n"), strings.Join(allErr, "\n"), fmt.Errorf("nerdctl tag: %w", err)
		}
		o, e, err := executor.Run(ctx, nerdctlCmd, []string{"push", dstRef}, b.exec)
		if err != nil {
			return strings.Join(allOut, "\n"), strings.Join(allErr, "\n"), fmt.Errorf("nerdctl push %s: %w\nstderr: %s", dstRef, err, e)
		}
		allOut = append(allOut, o)
		if e != "" {
			allErr = append(allErr, e)
		}
	}
	return strings.Join(allOut, "\n"), strings.Join(allErr, "\n"), nil
}

// Save saves images using nerdctl save.
func (b *NerdctlBackend) Save(ctx context.Context, images []string, path string) (stdout, stderr string, err error) {
	if len(images) == 0 {
		return "", "", fmt.Errorf("no images to save")
	}
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	args := append([]string{"save", "-o", path}, images...)
	return executor.Run(ctx, nerdctlCmd, args, b.exec)
}

// Load loads images using nerdctl load.
func (b *NerdctlBackend) Load(ctx context.Context, path string) (stdout, stderr string, err error) {
	args := []string{"load", "-i", path}
	return executor.Run(ctx, nerdctlCmd, args, b.exec)
}

// List lists images using nerdctl images.
func (b *NerdctlBackend) List(ctx context.Context, source models.ListSource) ([]models.ImageInfo, error) {
	if source.Type != "runtime" && source.Type != "" {
		return nil, ErrNotSupported
	}
	args := []string{"images", "--format", "{{json .}}"}
	stdout, stderr, err := executor.Run(ctx, nerdctlCmd, args, b.exec)
	if err != nil {
		return nil, fmt.Errorf("nerdctl images: %w\nstderr: %s", err, stderr)
	}
	var list []models.ImageInfo
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var m struct {
			ID         string `json:"ID"`
			Repository string `json:"Repository"`
			Tag        string `json:"Tag"`
		}
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			continue
		}
		repoTag := m.Repository
		if m.Tag != "<none>" && m.Tag != "" {
			repoTag += ":" + m.Tag
		}
		list = append(list, models.ImageInfo{
			ID:       m.ID,
			RepoTags: []string{repoTag},
		})
	}
	return list, nil
}

// Inspect returns manifest/metadata using nerdctl inspect.
func (b *NerdctlBackend) Inspect(ctx context.Context, ref string) (*models.ManifestInfo, error) {
	args := []string{"inspect", ref}
	stdout, stderr, err := executor.Run(ctx, nerdctlCmd, args, b.exec)
	if err != nil {
		return nil, fmt.Errorf("nerdctl inspect: %w\nstderr: %s", err, stderr)
	}
	var raw []map[string]interface{}
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil || len(raw) == 0 {
		return nil, fmt.Errorf("parse nerdctl inspect output: %w", err)
	}
	m := raw[0]
	info := &models.ManifestInfo{Config: m}
	if id, ok := m["Id"].(string); ok {
		info.Digest = id
	}
	if config, ok := m["Config"].(map[string]interface{}); ok {
		if arch, ok := config["Architecture"].(string); ok {
			info.Arch = arch
		}
		if osVal, ok := config["Os"].(string); ok {
			info.OS = osVal
		}
	}
	if repoTags, ok := m["RepoTags"].([]interface{}); ok {
		for _, t := range repoTags {
			if s, ok := t.(string); ok {
				info.RepoTags = append(info.RepoTags, s)
			}
		}
	}
	return info, nil
}
