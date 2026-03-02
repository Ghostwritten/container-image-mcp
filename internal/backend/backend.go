package backend

import (
	"context"
	"errors"

	"github.com/Ghostwritten/container-image-mcp/pkg/models"
)

var (
	ErrNotSupported    = errors.New("backend does not support this operation")
	ErrBackendNotFound = errors.New("no usable backend found: install hpn, skopeo, docker, podman, or nerdctl")
)

// Backend defines the interface for container image operations.
type Backend interface {
	Name() string
	Pull(ctx context.Context, images []string, opts models.PullOpts) (stdout, stderr string, err error)
	Push(ctx context.Context, images []string, registry string, opts models.PushOpts) (stdout, stderr string, err error)
	Save(ctx context.Context, images []string, path string) (stdout, stderr string, err error)
	Load(ctx context.Context, path string) (stdout, stderr string, err error)
	List(ctx context.Context, source models.ListSource) ([]models.ImageInfo, error)
	Inspect(ctx context.Context, ref string) (*models.ManifestInfo, error)
}
