package tools

import (
	"context"
	"fmt"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/extract"
	"github.com/Ghostwritten/container-image-mcp/internal/policy"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// CheckProjectPoliciesInput is the input for check_project_policies.
type CheckProjectPoliciesInput struct {
	Path   string `json:"path" jsonschema:"项目根路径"`
	NoLatest *bool  `json:"no_latest,omitempty" jsonschema:"禁止 latest tag"`
	MustUseDigest *bool `json:"must_use_digest,omitempty" jsonschema:"必须使用 digest 引用"`
	RegistryWhitelist []string `json:"registry_whitelist,omitempty" jsonschema:"Registry 白名单，空为不限制"`
}

// CheckProjectPoliciesOutput is the output for check_project_policies.
type CheckProjectPoliciesOutput struct {
	Passed     bool               `json:"passed"`
	Violations []policy.Violation `json:"violations"`
}

// RegisterCheckProjectPolicies registers the check_project_policies tool.
func RegisterCheckProjectPolicies(s *mcp.Server, _ backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "check_project_policies",
		Description: "检查项目镜像引用是否符合策略（禁止 latest、必须 digest、Registry 白名单等），返回违规项及所在文件",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input CheckProjectPoliciesInput) (*mcp.CallToolResult, CheckProjectPoliciesOutput, error) {
		if input.Path == "" {
			return nil, CheckProjectPoliciesOutput{}, fmt.Errorf("path 不能为空")
		}
		list, err := extract.FromDirectory(input.Path, nil)
		if err != nil {
			return nil, CheckProjectPoliciesOutput{}, fmt.Errorf("extract: %w", err)
		}
		config := policy.DefaultPolicy()
		if input.NoLatest != nil {
			config.NoLatest = *input.NoLatest
		}
		if input.MustUseDigest != nil {
			config.MustUseDigest = *input.MustUseDigest
		}
		if len(input.RegistryWhitelist) > 0 {
			config.RegistryWhitelist = input.RegistryWhitelist
		}
		result := policy.Check(list, config)
		return nil, CheckProjectPoliciesOutput{
			Passed:     result.Passed,
			Violations: result.Violations,
		}, nil
	})
}
