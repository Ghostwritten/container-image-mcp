package tools

import (
	"context"
	"fmt"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// SaveImagesInput is the input for save_images.
type SaveImagesInput struct {
	Images []string `json:"images" jsonschema:"镜像引用列表"`
	Path   string   `json:"path" jsonschema:"输出 tar 路径"`
}

// SaveImagesOutput is the output for save_images.
type SaveImagesOutput struct {
	Stdout  string `json:"stdout"`
	Stderr  string `json:"stderr,omitempty"`
	Backend string `json:"backend"`
}

// RegisterSaveImages registers the save_images tool.
func RegisterSaveImages(s *mcp.Server, b backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "save_images",
		Description: "将镜像保存为 tar 文件。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input SaveImagesInput) (*mcp.CallToolResult, SaveImagesOutput, error) {
		if len(input.Images) == 0 {
			return nil, SaveImagesOutput{}, fmt.Errorf("images 不能为空")
		}
		if input.Path == "" {
			return nil, SaveImagesOutput{}, fmt.Errorf("path 不能为空")
		}
		stdout, stderr, err := b.Save(ctx, input.Images, input.Path)
		if err != nil {
			return nil, SaveImagesOutput{}, err
		}
		return nil, SaveImagesOutput{
			Stdout:  stdout,
			Stderr:  stderr,
			Backend: b.Name(),
		}, nil
	})
}
