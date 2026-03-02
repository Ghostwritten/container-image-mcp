package tools

import (
	"context"
	"fmt"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/extract"
	"github.com/Ghostwritten/container-image-mcp/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ExtractFromHelmInput is the input for extract_from_helm.
type ExtractFromHelmInput struct {
	Path string `json:"path" jsonschema:"Helm chart 目录路径"`
}

// RegisterExtractFromHelm registers the extract_from_helm tool.
func RegisterExtractFromHelm(s *mcp.Server, _ backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "extract_from_helm",
		Description: "从 Helm chart 中提取镜像引用（values.yaml 与 templates）",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input ExtractFromHelmInput) (*mcp.CallToolResult, *models.ImageRefList, error) {
		if input.Path == "" {
			return nil, nil, fmt.Errorf("path 不能为空")
		}
		list, err := extract.FromHelm(input.Path)
		if err != nil {
			return nil, nil, err
		}
		return nil, list, nil
	})
}
