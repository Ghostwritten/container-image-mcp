package tools

import (
	"context"
	"fmt"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/version"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ImageDriftReportInput is the input for image_drift_report.
type ImageDriftReportInput struct {
	ListAPath string `json:"list_a_path" jsonschema:"清单 A 路径（JSON 文件或目录）"`
	ListBPath string `json:"list_b_path" jsonschema:"清单 B 路径"`
}

// VersionDrift describes version drift between two lists.
type VersionDrift struct {
	Image         string `json:"image"`
	VersionA      string `json:"version_a"`
	VersionB      string `json:"version_b"`
	Recommendation string `json:"recommendation"`
	Reason        string `json:"reason"`
}

// ImageDriftReportOutput is the output for image_drift_report.
type ImageDriftReportOutput struct {
	OnlyInA    []string       `json:"only_in_a"`
	OnlyInB    []string       `json:"only_in_b"`
	VersionDrift []VersionDrift `json:"version_drift"`
}

// RegisterImageDriftReport registers the image_drift_report tool.
func RegisterImageDriftReport(s *mcp.Server, _ backend.Backend) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "image_drift_report",
		Description: "对比两个镜像清单的差异，给出版本漂移及推荐动作（升级、回退、需调查）。支持语义版本比较。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input ImageDriftReportInput) (*mcp.CallToolResult, ImageDriftReportOutput, error) {
		if input.ListAPath == "" || input.ListBPath == "" {
			return nil, ImageDriftReportOutput{}, fmt.Errorf("list_a_path 和 list_b_path 不能为空")
		}
		listA, err := loadImageList(input.ListAPath)
		if err != nil {
			return nil, ImageDriftReportOutput{}, fmt.Errorf("load list A: %w", err)
		}
		listB, err := loadImageList(input.ListBPath)
		if err != nil {
			return nil, ImageDriftReportOutput{}, fmt.Errorf("load list B: %w", err)
		}
		mapA := imageToVersion(listA)
		mapB := imageToVersion(listB)
		var onlyInA, onlyInB []string
		var drifts []VersionDrift
		for imgA, verA := range mapA {
			imgB, verB, inB := findMatchingRef(mapB, imgA)
			if !inB {
				onlyInA = append(onlyInA, imgA)
				continue
			}
			if verA != verB {
				rec, reason := recommendDrift(verA, verB)
				drifts = append(drifts, VersionDrift{
					Image:          imgA,
					VersionA:       verA,
					VersionB:       verB,
					Recommendation: rec,
					Reason:         reason,
				})
				_ = imgB
			}
		}
		for imgB := range mapB {
			if _, inA := findMatchingRefByRef(mapA, imgB); !inA {
				onlyInB = append(onlyInB, imgB)
			}
		}
		return nil, ImageDriftReportOutput{
			OnlyInA:     onlyInA,
			OnlyInB:     onlyInB,
			VersionDrift: drifts,
		}, nil
	})
}

func imageToVersion(images []string) map[string]string {
	m := make(map[string]string)
	for _, img := range images {
		_, tag := version.ParseImageRef(img)
		if tag == "" {
			tag = "latest"
		}
		m[img] = tag
	}
	return m
}

func findMatchingRef(m map[string]string, ref string) (string, string, bool) {
	repoA, _ := version.ParseImageRef(ref)
	for refB, verB := range m {
		repoB, _ := version.ParseImageRef(refB)
		if repoA == repoB {
			return refB, verB, true
		}
	}
	return "", "", false
}

func findMatchingRefByRef(m map[string]string, ref string) (string, bool) {
	repoB, _ := version.ParseImageRef(ref)
	for refA := range m {
		repoA, _ := version.ParseImageRef(refA)
		if repoA == repoB {
			return refA, true
		}
	}
	return "", false
}

func recommendDrift(verA, verB string) (rec, reason string) {
	cmp := version.Compare(verA, verB)
	if cmp < 0 {
		return "sync_to_a", "b is newer, consider upgrading a"
	}
	if cmp > 0 {
		return "sync_to_b", "a is newer, consider upgrading b or investigate rollback"
	}
	return "no_action", "versions match"
}
