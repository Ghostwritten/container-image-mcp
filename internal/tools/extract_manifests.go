package tools

import (
	"context"
	"fmt"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/extract"
	"github.com/Ghostwritten/container-image-mcp/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ExtractFromManifestsInput is the input for extract_from_manifests.
type ExtractFromManifestsInput struct {
	Paths []string `json:"paths" jsonschema:"K8s YAML 路径列表"`
}

// RegisterExtractFromManifests registers the extract_from_manifests tool.
func RegisterExtractFromManifests(s *mcp.Server, _ backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "extract_from_manifests",
		Description: "从 Kubernetes YAML manifest 中提取 image 字段",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input ExtractFromManifestsInput) (*mcp.CallToolResult, *models.ImageRefList, error) {
		if len(input.Paths) == 0 {
			return nil, nil, fmt.Errorf("paths 不能为空")
		}
		list, err := extract.FromManifests(input.Paths)
		if err != nil {
			return nil, nil, err
		}
		return nil, list, nil
	})
}
