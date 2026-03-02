package tools

import (
	"context"
	"fmt"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/extract"
	"github.com/Ghostwritten/container-image-mcp/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ExtractFromDockerfileInput is the input for extract_from_dockerfile.
type ExtractFromDockerfileInput struct {
	Path string `json:"path" jsonschema:"Dockerfile 路径"`
}

// RegisterExtractFromDockerfile registers the extract_from_dockerfile tool.
func RegisterExtractFromDockerfile(s *mcp.Server, _ backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "extract_from_dockerfile",
		Description: "从 Dockerfile 中提取镜像引用（FROM、COPY --from=）",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input ExtractFromDockerfileInput) (*mcp.CallToolResult, *models.ImageRefList, error) {
		if input.Path == "" {
			return nil, nil, fmt.Errorf("path 不能为空")
		}
		list, err := extract.FromDockerfile(input.Path)
		if err != nil {
			return nil, nil, err
		}
		return nil, list, nil
	})
}
