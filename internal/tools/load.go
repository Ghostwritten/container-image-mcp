package tools

import (
	"context"
	"fmt"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// LoadImagesInput is the input for load_images.
type LoadImagesInput struct {
	Path string `json:"path" jsonschema:"tar 文件路径"`
}

// LoadImagesOutput is the output for load_images.
type LoadImagesOutput struct {
	Stdout  string `json:"stdout"`
	Stderr  string `json:"stderr,omitempty"`
	Backend string `json:"backend"`
}

// RegisterLoadImages registers the load_images tool.
func RegisterLoadImages(s *mcp.Server, b backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "load_images",
		Description: "从 tar 文件加载镜像到本地。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input LoadImagesInput) (*mcp.CallToolResult, LoadImagesOutput, error) {
		if input.Path == "" {
			return nil, LoadImagesOutput{}, fmt.Errorf("path 不能为空")
		}
		stdout, stderr, err := b.Load(ctx, input.Path)
		if err != nil {
			return nil, LoadImagesOutput{}, err
		}
		return nil, LoadImagesOutput{
			Stdout:  stdout,
			Stderr:  stderr,
			Backend: b.Name(),
		}, nil
	})
}
