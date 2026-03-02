package tools

import (
	"context"
	"fmt"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/extract"
	"github.com/Ghostwritten/container-image-mcp/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ExtractFromDirectoryInput is the input for extract_from_directory.
type ExtractFromDirectoryInput struct {
	Path   string   `json:"path" jsonschema:"目录路径"`
	Ignore []string `json:"ignore,omitempty" jsonschema:"忽略模式，如 .git, node_modules"`
}

// RegisterExtractFromDirectory registers the extract_from_directory tool.
func RegisterExtractFromDirectory(s *mcp.Server, _ backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "extract_from_directory",
		Description: "递归扫描目录，从 Dockerfile、K8s、Compose、Helm 中提取镜像引用",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input ExtractFromDirectoryInput) (*mcp.CallToolResult, *models.ImageRefList, error) {
		if input.Path == "" {
			return nil, nil, fmt.Errorf("path 不能为空")
		}
		list, err := extract.FromDirectory(input.Path, input.Ignore)
		if err != nil {
			return nil, nil, err
		}
		return nil, list, nil
	})
}
