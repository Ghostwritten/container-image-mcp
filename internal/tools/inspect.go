package tools

import (
	"context"
	"fmt"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// InspectImageInput is the input for inspect_image.
type InspectImageInput struct {
	Ref string `json:"ref" jsonschema:"镜像引用"`
}

// InspectImageOutput is the output for inspect_image.
type InspectImageOutput struct {
	Digest   string                 `json:"digest,omitempty"`
	Arch     string                 `json:"arch,omitempty"`
	OS       string                 `json:"os,omitempty"`
	Config   map[string]interface{} `json:"config,omitempty"`
	Backend  string                 `json:"backend"`
}

// RegisterInspectImage registers the inspect_image tool.
func RegisterInspectImage(s *mcp.Server, b backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "inspect_image",
		Description: "查看镜像 manifest 与元数据。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input InspectImageInput) (*mcp.CallToolResult, InspectImageOutput, error) {
		if input.Ref == "" {
			return nil, InspectImageOutput{}, fmt.Errorf("ref 不能为空")
		}
		info, err := b.Inspect(ctx, input.Ref)
		if err != nil {
			return nil, InspectImageOutput{}, err
		}
		return nil, InspectImageOutput{
			Digest:  info.Digest,
			Arch:    info.Arch,
			OS:      info.OS,
			Config:  info.Config,
			Backend: b.Name(),
		}, nil
	})
}
