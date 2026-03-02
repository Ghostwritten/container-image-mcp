package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/executor"
	"github.com/Ghostwritten/container-image-mcp/internal/extract"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// AggregateProjectSBOMInput is the input for aggregate_project_sbom.
type AggregateProjectSBOMInput struct {
	Path string `json:"path" jsonschema:"项目根路径"`
}

// AggregateProjectSBOMOutput is the output for aggregate_project_sbom.
type AggregateProjectSBOMOutput struct {
	SBOM      map[string]interface{} `json:"sbom"`
	Images    []string               `json:"images"`
	TrivyErr  string                 `json:"trivy_error,omitempty"`
}

// RegisterAggregateProjectSBOM registers the aggregate_project_sbom tool.
func RegisterAggregateProjectSBOM(s *mcp.Server, _ backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "aggregate_project_sbom",
		Description: "聚合项目内所有镜像的 SBOM（CycloneDX），含依赖去重、许可证汇总。依赖 Trivy CLI。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input AggregateProjectSBOMInput) (*mcp.CallToolResult, AggregateProjectSBOMOutput, error) {
		if input.Path == "" {
			return nil, AggregateProjectSBOMOutput{}, fmt.Errorf("path 不能为空")
		}
		list, err := extract.FromDirectory(input.Path, nil)
		if err != nil {
			return nil, AggregateProjectSBOMOutput{}, fmt.Errorf("extract: %w", err)
		}
		if _, err := exec.LookPath("trivy"); err != nil {
			return nil, AggregateProjectSBOMOutput{}, fmt.Errorf("trivy 未安装，请安装 Trivy CLI: https://github.com/aquasecurity/trivy")
		}
		var combined struct {
			BOMFormat    string                   `json:"bomFormat"`
			SpecVersion  string                   `json:"specVersion"`
			Components   []map[string]interface{} `json:"components"`
			Metadata     map[string]interface{}   `json:"metadata"`
		}
		combined.BOMFormat = "CycloneDX"
		combined.SpecVersion = "1.4"
		combined.Components = []map[string]interface{}{}
		combined.Metadata = map[string]interface{}{
			"component": map[string]interface{}{
				"type":    "application",
				"name":    "project-aggregated-sbom",
				"version": "1.0",
			},
		}
		seenPkgs := make(map[string]bool)
		for _, img := range list.Images {
			sbom, err := trivySBOM(ctx, img)
			if err != nil {
				continue
			}
			if comps, ok := sbom["components"].([]interface{}); ok {
				for _, c := range comps {
					comp, ok := c.(map[string]interface{})
					if !ok {
						continue
					}
					name, _ := comp["name"].(string)
					ver, _ := comp["version"].(string)
					purl, _ := comp["purl"].(string)
					key := purl
					if key == "" {
						key = name + "@" + ver
					}
					if seenPkgs[key] {
						continue
					}
					seenPkgs[key] = true
					combined.Components = append(combined.Components, comp)
				}
			}
		}
		out := map[string]interface{}{
			"bomFormat":   combined.BOMFormat,
			"specVersion": combined.SpecVersion,
			"components":  combined.Components,
			"metadata":    combined.Metadata,
		}
		return nil, AggregateProjectSBOMOutput{
			SBOM:   out,
			Images: list.Images,
		}, nil
	})
}

func trivySBOM(ctx context.Context, image string) (map[string]interface{}, error) {
	args := []string{"image", "--format", "cyclonedx", "--output", "-", image}
	stdout, stderr, err := executor.Run(ctx, "trivy", args, nil)
	if err != nil {
		return nil, fmt.Errorf("%w\nstderr: %s", err, stderr)
	}
	stdout = strings.TrimSpace(stdout)
	if stdout == "" {
		return map[string]interface{}{"components": []interface{}{}}, nil
	}
	var sbom map[string]interface{}
	if err := json.Unmarshal([]byte(stdout), &sbom); err != nil {
		return nil, fmt.Errorf("parse trivy sbom: %w", err)
	}
	return sbom, nil
}
