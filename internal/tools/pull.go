package tools

import (
	"context"
	"fmt"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// PullImagesInput is the input for pull_images.
type PullImagesInput struct {
	Images []string `json:"images" jsonschema:"镜像引用列表"`
	Path   string   `json:"path,omitempty" jsonschema:"保存路径，空则拉取到默认 ./images 目录"`
}

// PullImagesOutput is the output for pull_images.
type PullImagesOutput struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr,omitempty"`
	Backend  string `json:"backend"`
	ImageCount int  `json:"image_count"`
}

// RegisterPullImages registers the pull_images tool.
func RegisterPullImages(s *mcp.Server, b backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "pull_images",
		Description: "拉取镜像到本地。支持 dir 或 docker-archive(tar) 输出。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input PullImagesInput) (*mcp.CallToolResult, PullImagesOutput, error) {
		if len(input.Images) == 0 {
			return nil, PullImagesOutput{}, fmt.Errorf("images 不能为空")
		}
		opts := models.PullOpts{Path: input.Path}
		stdout, stderr, err := b.Pull(ctx, input.Images, opts)
		if err != nil {
			return nil, PullImagesOutput{}, err
		}
		return nil, PullImagesOutput{
			Stdout:     stdout,
			Stderr:     stderr,
			Backend:    b.Name(),
			ImageCount: len(input.Images),
		}, nil
	})
}
