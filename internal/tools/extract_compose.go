package tools

import (
	"context"
	"fmt"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/extract"
	"github.com/Ghostwritten/container-image-mcp/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ExtractFromComposeInput is the input for extract_from_compose.
type ExtractFromComposeInput struct {
	Path string `json:"path" jsonschema:"docker-compose 文件路径"`
}

// RegisterExtractFromCompose registers the extract_from_compose tool.
func RegisterExtractFromCompose(s *mcp.Server, _ backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "extract_from_compose",
		Description: "从 docker-compose 文件中提取 services.*.image",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input ExtractFromComposeInput) (*mcp.CallToolResult, *models.ImageRefList, error) {
		if input.Path == "" {
			return nil, nil, fmt.Errorf("path 不能为空")
		}
		list, err := extract.FromCompose(input.Path)
		if err != nil {
			return nil, nil, err
		}
		return nil, list, nil
	})
}
