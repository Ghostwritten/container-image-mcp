package tools

import (
	"context"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ListImagesInput is the input for list_images.
type ListImagesInput struct {
	Source string `json:"source" jsonschema:"来源: runtime(本地镜像), path, file"`
	Value  string `json:"value,omitempty" jsonschema:"路径或标识符，runtime 时可为空"`
}

// ListImagesOutput is the output for list_images.
type ListImagesOutput struct {
	Images  []models.ImageInfo `json:"images"`
	Backend string             `json:"backend"`
}

// RegisterListImages registers the list_images tool.
func RegisterListImages(s *mcp.Server, b backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_images",
		Description: "列出本地或指定路径下的镜像。source 为 runtime 时列出本地镜像。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input ListImagesInput) (*mcp.CallToolResult, ListImagesOutput, error) {
		if input.Source == "" {
			input.Source = "runtime"
		}
		src := models.ListSource{Type: input.Source, Value: input.Value}
		list, err := b.List(ctx, src)
		if err != nil {
			return nil, ListImagesOutput{}, err
		}
		return nil, ListImagesOutput{
			Images:  list,
			Backend: b.Name(),
		}, nil
	})
}
