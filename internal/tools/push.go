package tools

import (
	"context"
	"fmt"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// PushImagesInput is the input for push_images.
type PushImagesInput struct {
	Images    []string `json:"images" jsonschema:"镜像引用列表"`
	Registry  string   `json:"registry" jsonschema:"目标 Registry 地址"`
	AllPlatforms bool  `json:"all_platforms,omitempty" jsonschema:"是否推送多架构"`
}

// PushImagesOutput is the output for push_images.
type PushImagesOutput struct {
	Stdout  string `json:"stdout"`
	Stderr  string `json:"stderr,omitempty"`
	Backend string `json:"backend"`
}

// RegisterPushImages registers the push_images tool.
func RegisterPushImages(s *mcp.Server, b backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "push_images",
		Description: "推送镜像到 Registry。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input PushImagesInput) (*mcp.CallToolResult, PushImagesOutput, error) {
		if len(input.Images) == 0 {
			return nil, PushImagesOutput{}, fmt.Errorf("images 不能为空")
		}
		if input.Registry == "" {
			return nil, PushImagesOutput{}, fmt.Errorf("registry 不能为空")
		}
		opts := models.PushOpts{AllPlatforms: input.AllPlatforms}
		stdout, stderr, err := b.Push(ctx, input.Images, input.Registry, opts)
		if err != nil {
			return nil, PushImagesOutput{}, err
		}
		return nil, PushImagesOutput{
			Stdout:  stdout,
			Stderr:  stderr,
			Backend: b.Name(),
		}, nil
	})
}
