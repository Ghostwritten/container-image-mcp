package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/executor"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func parseJSON(s string, v interface{}) error {
	return json.Unmarshal([]byte(s), v)
}

const skopeoCmd = "skopeo"

// ListRegistryTagsInput is the input for list_registry_tags.
type ListRegistryTagsInput struct {
	Registry string `json:"registry" jsonschema:"Registry 地址"`
	Repo     string `json:"repo" jsonschema:"镜像仓库名"`
}

// ListRegistryTagsOutput is the output for list_registry_tags.
type ListRegistryTagsOutput struct {
	Tags   []string `json:"tags"`
	Stderr string   `json:"stderr,omitempty"`
}

// RegisterListRegistryTags registers the list_registry_tags tool.
func RegisterListRegistryTags(s *mcp.Server, _ backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_registry_tags",
		Description: "列出 Registry 中镜像的 tag 列表",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input ListRegistryTagsInput) (*mcp.CallToolResult, ListRegistryTagsOutput, error) {
		if input.Registry == "" || input.Repo == "" {
			return nil, ListRegistryTagsOutput{}, fmt.Errorf("registry 和 repo 不能为空")
		}
		ref := strings.TrimSuffix(input.Registry, "/") + "/" + input.Repo
		if !strings.HasPrefix(ref, "docker://") {
			ref = "docker://" + ref
		}
		args := []string{"list-tags", ref}
		stdout, stderr, err := executor.Run(ctx, skopeoCmd, args, nil)
		if err != nil {
			return nil, ListRegistryTagsOutput{}, fmt.Errorf("skopeo list-tags: %w\nstderr: %s", err, stderr)
		}
		var result struct {
			Tags []string `json:"Tags"`
		}
		if err := parseJSON(stdout, &result); err != nil {
			return nil, ListRegistryTagsOutput{}, err
		}
		return nil, ListRegistryTagsOutput{Tags: result.Tags, Stderr: stderr}, nil
	})
}

// GetImageManifestInput is the input for get_image_manifest.
type GetImageManifestInput struct {
	Ref string `json:"ref" jsonschema:"镜像引用"`
}

// GetImageManifestOutput is the output for get_image_manifest.
type GetImageManifestOutput struct {
	Manifest map[string]interface{} `json:"manifest"`
	Stderr   string                 `json:"stderr,omitempty"`
}

// RegisterGetImageManifest registers the get_image_manifest tool.
func RegisterGetImageManifest(s *mcp.Server, b backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_image_manifest",
		Description: "获取镜像 manifest（digest、架构、layers）",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetImageManifestInput) (*mcp.CallToolResult, GetImageManifestOutput, error) {
		if input.Ref == "" {
			return nil, GetImageManifestOutput{}, fmt.Errorf("ref 不能为空")
		}
		info, err := b.Inspect(ctx, input.Ref)
		if err != nil {
			return nil, GetImageManifestOutput{}, err
		}
		return nil, GetImageManifestOutput{
			Manifest: info.Config,
		}, nil
	})
}

// CheckImageExistsInput is the input for check_image_exists.
type CheckImageExistsInput struct {
	Ref      string `json:"ref" jsonschema:"镜像引用"`
	Registry string `json:"registry,omitempty" jsonschema:"目标 Registry"`
}

// CheckImageExistsOutput is the output for check_image_exists.
type CheckImageExistsOutput struct {
	Exists bool   `json:"exists"`
	Digest string `json:"digest,omitempty"`
}

// RegisterCheckImageExists registers the check_image_exists tool.
func RegisterCheckImageExists(s *mcp.Server, b backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "check_image_exists",
		Description: "检查镜像在 Registry 是否存在",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input CheckImageExistsInput) (*mcp.CallToolResult, CheckImageExistsOutput, error) {
		if input.Ref == "" {
			return nil, CheckImageExistsOutput{}, fmt.Errorf("ref 不能为空")
		}
		info, err := b.Inspect(ctx, input.Ref)
		if err != nil {
			return nil, CheckImageExistsOutput{Exists: false}, nil
		}
		return nil, CheckImageExistsOutput{
			Exists: true,
			Digest: info.Digest,
		}, nil
	})
}
