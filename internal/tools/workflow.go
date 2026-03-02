package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/extract"
	"github.com/Ghostwritten/container-image-mcp/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// PrepareOfflineBundleInput is the input for prepare_offline_bundle.
type PrepareOfflineBundleInput struct {
	Source string `json:"source" jsonschema:"源目录（helm/k8s/compose）"`
	Output string `json:"output" jsonschema:"输出 tar 路径"`
}

// PrepareOfflineBundleOutput is the output for prepare_offline_bundle.
type PrepareOfflineBundleOutput struct {
	Images    []string `json:"images"`
	OutputPath string  `json:"output_path"`
	Backend   string   `json:"backend"`
}

// RegisterPrepareOfflineBundle registers the prepare_offline_bundle tool.
func RegisterPrepareOfflineBundle(s *mcp.Server, b backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "prepare_offline_bundle",
		Description: "从源目录提取镜像、拉取并保存为 tar，用于离线部署",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input PrepareOfflineBundleInput) (*mcp.CallToolResult, PrepareOfflineBundleOutput, error) {
		if input.Source == "" || input.Output == "" {
			return nil, PrepareOfflineBundleOutput{}, fmt.Errorf("source 和 output 不能为空")
		}
		list, err := extract.FromDirectory(input.Source, nil)
		if err != nil {
			return nil, PrepareOfflineBundleOutput{}, fmt.Errorf("extract: %w", err)
		}
		if len(list.Images) == 0 {
			return nil, PrepareOfflineBundleOutput{}, fmt.Errorf("未找到镜像引用")
		}
		_ = os.MkdirAll(filepath.Dir(input.Output), 0755)
		_, _, err = b.Save(ctx, list.Images, input.Output)
		if err != nil {
			return nil, PrepareOfflineBundleOutput{}, fmt.Errorf("save: %w", err)
		}
		return nil, PrepareOfflineBundleOutput{
			Images:     list.Images,
			OutputPath: input.Output,
			Backend:    b.Name(),
		}, nil
	})
}

// MirrorImagesInput is the input for mirror_images.
type MirrorImagesInput struct {
	SourceRegistry string   `json:"source_registry" jsonschema:"源 Registry"`
	TargetRegistry string   `json:"target_registry" jsonschema:"目标 Registry"`
	Images         []string `json:"images" jsonschema:"镜像列表"`
}

// MirrorImagesOutput is the output for mirror_images.
type MirrorImagesOutput struct {
	Stdout  string `json:"stdout"`
	Stderr  string `json:"stderr,omitempty"`
	Backend string `json:"backend"`
}

// RegisterMirrorImages registers the mirror_images tool.
func RegisterMirrorImages(s *mcp.Server, b backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "mirror_images",
		Description: "将镜像从源 Registry 复制到目标 Registry",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input MirrorImagesInput) (*mcp.CallToolResult, MirrorImagesOutput, error) {
		if len(input.Images) == 0 {
			return nil, MirrorImagesOutput{}, fmt.Errorf("images 不能为空")
		}
		// Push with target registry = retag and push
		stdout, stderr, err := b.Push(ctx, input.Images, input.TargetRegistry, models.PushOpts{})
		if err != nil {
			return nil, MirrorImagesOutput{}, err
		}
		return nil, MirrorImagesOutput{
			Stdout:  stdout,
			Stderr:  stderr,
			Backend: b.Name(),
		}, nil
	})
}

// ValidateImagesAccessibleInput is the input for validate_images_accessible.
type ValidateImagesAccessibleInput struct {
	Images   []string `json:"images" jsonschema:"镜像列表"`
	Registry string  `json:"registry,omitempty" jsonschema:"目标 Registry"`
}

// ValidateImagesAccessibleOutput is the output for validate_images_accessible.
type ValidateImagesAccessibleOutput struct {
	Failed  []string `json:"failed"`
	Backend string   `json:"backend"`
}

// RegisterValidateImagesAccessible registers the validate_images_accessible tool.
func RegisterValidateImagesAccessible(s *mcp.Server, b backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "validate_images_accessible",
		Description: "验证镜像是否可访问，返回失败的镜像列表",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input ValidateImagesAccessibleInput) (*mcp.CallToolResult, ValidateImagesAccessibleOutput, error) {
		if len(input.Images) == 0 {
			return nil, ValidateImagesAccessibleOutput{}, fmt.Errorf("images 不能为空")
		}
		var failed []string
		for _, img := range input.Images {
			_, err := b.Inspect(ctx, img)
			if err != nil {
				failed = append(failed, img)
			}
		}
		return nil, ValidateImagesAccessibleOutput{
			Failed:  failed,
			Backend: b.Name(),
		}, nil
	})
}

// DiffImageListsInput is the input for diff_image_lists.
type DiffImageListsInput struct {
	ListAPath string `json:"list_a_path" jsonschema:"清单 A 路径（文件或目录）"`
	ListBPath string `json:"list_b_path" jsonschema:"清单 B 路径"`
}

// DiffImageListsOutput is the output for diff_image_lists.
type DiffImageListsOutput struct {
	OnlyInA []string `json:"only_in_a"`
	OnlyInB []string `json:"only_in_b"`
	Common  []string `json:"common"`
}

// RegisterDiffImageLists registers the diff_image_lists tool.
func RegisterDiffImageLists(s *mcp.Server, _ backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "diff_image_lists",
		Description: "对比两个镜像清单的差异",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input DiffImageListsInput) (*mcp.CallToolResult, DiffImageListsOutput, error) {
		if input.ListAPath == "" || input.ListBPath == "" {
			return nil, DiffImageListsOutput{}, fmt.Errorf("list_a_path 和 list_b_path 不能为空")
		}
		listA, err := loadImageList(input.ListAPath)
		if err != nil {
			return nil, DiffImageListsOutput{}, fmt.Errorf("load list A: %w", err)
		}
		listB, err := loadImageList(input.ListBPath)
		if err != nil {
			return nil, DiffImageListsOutput{}, fmt.Errorf("load list B: %w", err)
		}
		setA := make(map[string]bool)
		for _, r := range listA {
			setA[r] = true
		}
		setB := make(map[string]bool)
		for _, r := range listB {
			setB[r] = true
		}
		var onlyInA, onlyInB, common []string
		for _, r := range listA {
			if setB[r] {
				common = append(common, r)
			} else {
				onlyInA = append(onlyInA, r)
			}
		}
		for _, r := range listB {
			if !setA[r] {
				onlyInB = append(onlyInB, r)
			}
		}
		return nil, DiffImageListsOutput{
			OnlyInA: onlyInA,
			OnlyInB: onlyInB,
			Common:  common,
		}, nil
	})
}

func loadImageList(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var list models.ImageRefList
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	return list.Images, nil
}

// CompareLocalRemoteInput is the input for compare_local_remote.
type CompareLocalRemoteInput struct {
	LocalRef  string `json:"local_ref" jsonschema:"本地镜像引用"`
	RemoteRef string `json:"remote_ref" jsonschema:"远程镜像引用"`
}

// CompareLocalRemoteOutput is the output for compare_local_remote.
type CompareLocalRemoteOutput struct {
	LocalDigest  string `json:"local_digest"`
	RemoteDigest string `json:"remote_digest"`
	Match        bool   `json:"match"`
}

// RegisterCompareLocalRemote registers the compare_local_remote tool.
func RegisterCompareLocalRemote(s *mcp.Server, b backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "compare_local_remote",
		Description: "对比本地与远程镜像的 digest",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input CompareLocalRemoteInput) (*mcp.CallToolResult, CompareLocalRemoteOutput, error) {
		if input.LocalRef == "" || input.RemoteRef == "" {
			return nil, CompareLocalRemoteOutput{}, fmt.Errorf("local_ref 和 remote_ref 不能为空")
		}
		local, err := b.Inspect(ctx, input.LocalRef)
		if err != nil {
			return nil, CompareLocalRemoteOutput{}, fmt.Errorf("inspect local: %w", err)
		}
		remote, err := b.Inspect(ctx, input.RemoteRef)
		if err != nil {
			return nil, CompareLocalRemoteOutput{}, fmt.Errorf("inspect remote: %w", err)
		}
		match := local.Digest != "" && remote.Digest != "" && strings.TrimPrefix(local.Digest, "sha256:") == strings.TrimPrefix(remote.Digest, "sha256:")
		return nil, CompareLocalRemoteOutput{
			LocalDigest:  local.Digest,
			RemoteDigest: remote.Digest,
			Match:        match,
		}, nil
	})
}
