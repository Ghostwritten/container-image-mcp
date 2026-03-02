package tools

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/executor"
	"github.com/Ghostwritten/container-image-mcp/internal/extract"
	"github.com/Ghostwritten/container-image-mcp/internal/version"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// RecommendBaseImageUpdatesInput is the input for recommend_base_image_updates.
type RecommendBaseImageUpdatesInput struct {
	Path string `json:"path" jsonschema:"项目根路径"`
}

// BaseImageRecommendation describes a recommended update.
type BaseImageRecommendation struct {
	Current    string `json:"current"`
	Recommended string `json:"recommended"`
	Reason     string `json:"reason"`
}

// RecommendBaseImageUpdatesOutput is the output for recommend_base_image_updates.
type RecommendBaseImageUpdatesOutput struct {
	Recommendations []BaseImageRecommendation `json:"recommendations"`
	SkopeoErr       string                    `json:"skopeo_error,omitempty"`
}

// RegisterRecommendBaseImageUpdates registers the recommend_base_image_updates tool.
func RegisterRecommendBaseImageUpdates(s *mcp.Server, _ backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "recommend_base_image_updates",
		Description: "分析项目基础镜像，推荐可升级的版本。需拉取 Registry tag 列表并做语义版本比较。依赖 skopeo。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input RecommendBaseImageUpdatesInput) (*mcp.CallToolResult, RecommendBaseImageUpdatesOutput, error) {
		if input.Path == "" {
			return nil, RecommendBaseImageUpdatesOutput{}, fmt.Errorf("path 不能为空")
		}
		list, err := extract.FromDirectory(input.Path, nil)
		if err != nil {
			return nil, RecommendBaseImageUpdatesOutput{}, fmt.Errorf("extract: %w", err)
		}
		var recs []BaseImageRecommendation
		for _, img := range list.Images {
			r, err := recommendForImage(ctx, img)
			if err != nil {
				continue
			}
			if r != nil {
				recs = append(recs, *r)
			}
		}
		return nil, RecommendBaseImageUpdatesOutput{
			Recommendations: recs,
		}, nil
	})
}

func recommendForImage(ctx context.Context, img string) (*BaseImageRecommendation, error) {
	repo, currentTag := version.ParseImageRef(img)
	if currentTag == "" {
		currentTag = "latest"
	}
	registry, repoPath := parseRegistryRepo(img)
	ref := strings.TrimSuffix(registry, "/") + "/" + repoPath
	if !strings.HasPrefix(ref, "docker://") {
		ref = "docker://" + ref
	}
	args := []string{"list-tags", ref}
	stdout, stderr, err := executor.Run(ctx, "skopeo", args, nil)
	if err != nil {
		return nil, fmt.Errorf("skopeo list-tags: %w\nstderr: %s", err, stderr)
	}
	var result struct {
		Tags []string `json:"Tags"`
	}
	if err := parseJSON(stdout, &result); err != nil {
		return nil, err
	}
	tags := filterNumericTags(result.Tags)
	if len(tags) == 0 {
		return nil, nil
	}
	sort.Slice(tags, func(i, j int) bool {
		return version.Less(tags[i], tags[j])
	})
	latest := tags[len(tags)-1]
	if version.Greater(latest, currentTag) {
		return &BaseImageRecommendation{
			Current:    img,
			Recommended: repo + ":" + latest,
			Reason:     fmt.Sprintf("%s has newer version %s available", currentTag, latest),
		}, nil
	}
	return nil, nil
}

func parseRegistryRepo(img string) (registry, repo string) {
	tagIdx := strings.LastIndex(img, ":")
	var namePart string
	if tagIdx >= 0 && !strings.Contains(img[tagIdx:], "/") {
		namePart = img[:tagIdx]
	} else {
		namePart = img
	}
	parts := strings.SplitN(namePart, "/", 2)
	if len(parts) == 1 {
		return "docker.io", "library/" + parts[0]
	}
	first := parts[0]
	if strings.Contains(first, ".") || strings.Contains(first, ":") {
		return first, parts[1]
	}
	return "docker.io", namePart
}

func filterNumericTags(tags []string) []string {
	var out []string
	for _, t := range tags {
		if t == "latest" {
			continue
		}
		if looksLikeVersion(t) {
			out = append(out, t)
		}
	}
	return out
}

func looksLikeVersion(s string) bool {
	for _, c := range s {
		if c != '.' && c != '-' && (c < '0' || c > '9') && (c < 'a' || c > 'z') {
			return false
		}
	}
	return len(s) > 0 && s[0] >= '0' && s[0] <= '9'
}
