package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/executor"
	"github.com/Ghostwritten/container-image-mcp/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var errPathTraversal = errors.New("path traversal not allowed")

// RegisterResources registers MCP Resources.
func RegisterResources(s *mcp.Server, b backend.Backend) {
	s.AddResource(&mcp.Resource{
		URI:         "container-image://local",
		MIMEType:    "application/json",
		Name:        "Local Images",
		Description: "本地 runtime 镜像列表",
	}, newLocalImagesHandler(b))

	s.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate:  "container-image://tar-files{?path}",
		MIMEType:     "application/json",
		Name:         "Tar Files",
		Description:  "指定目录下 tar 文件列表",
	}, newTarFilesHandler())

	s.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate:  "registry://{registry}/{repo}/tags",
		MIMEType:     "application/json",
		Name:         "Registry Tags",
		Description:  "某镜像的 tag 列表",
	}, newRegistryTagsHandler())
}

func newLocalImagesHandler(be backend.Backend) mcp.ResourceHandler {
	return func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		list, err := be.List(ctx, models.ListSource{Type: "runtime", Value: ""})
		if err != nil {
			return nil, err
		}
		data, err := json.MarshalIndent(list, "", "  ")
		if err != nil {
			return nil, err
		}
		txt := string(data)
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{
					URI:      req.Params.URI,
					MIMEType: "application/json",
					Text:     txt,
				},
			},
		}, nil
	}
}

func newTarFilesHandler() mcp.ResourceHandler {
	return func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		u, err := url.Parse(req.Params.URI)
		if err != nil {
			return nil, err
		}
		path := u.Query().Get("path")
		if path == "" {
			path = "."
		}
		if strings.Contains(path, "..") {
			return nil, errPathTraversal
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil, err
		}
		var files []string
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			ext := strings.ToLower(filepath.Ext(name))
			if ext == ".tar" || strings.HasSuffix(strings.ToLower(name), ".tar.gz") {
				files = append(files, filepath.Join(path, name))
			}
		}
		data, err := json.MarshalIndent(map[string]interface{}{"files": files}, "", "  ")
		if err != nil {
			return nil, err
		}
		txt := string(data)
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{
					URI:      req.Params.URI,
					MIMEType: "application/json",
					Text:     txt,
				},
			},
		}, nil
	}
}

func listRegistryTags(ctx context.Context, registry, repo string) ([]string, error) {
	ref := strings.TrimSuffix(registry, "/") + "/" + repo
	if !strings.HasPrefix(ref, "docker://") {
		ref = "docker://" + ref
	}
	args := []string{"list-tags", ref}
	stdout, _, err := executor.Run(ctx, "skopeo", args, nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Tags []string `json:"Tags"`
	}
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		return nil, err
	}
	return result.Tags, nil
}

func newRegistryTagsHandler() mcp.ResourceHandler {
	return func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		// URI: registry://{registry}/{repo}/tags
		// Parse: registry://docker.io/library/nginx/tags -> registry=docker.io, repo=library/nginx
		u, err := url.Parse(req.Params.URI)
		if err != nil {
			return nil, err
		}
		path := strings.TrimPrefix(u.Path, "/")
		path = strings.TrimSuffix(path, "/tags")
		if path == "" {
			return nil, errors.New("missing repo in URI")
		}
		registry := u.Host
		if registry == "" {
			registry = "docker.io"
		}
		repo := path
		// Call list_registry_tags via skopeo
		tags, err := listRegistryTags(ctx, registry, repo)
		if err != nil {
			return nil, err
		}
		data, err := json.MarshalIndent(map[string]interface{}{"tags": tags}, "", "  ")
		if err != nil {
			return nil, err
		}
		txt := string(data)
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{
					URI:      req.Params.URI,
					MIMEType: "application/json",
					Text:     txt,
				},
			},
		}, nil
	}
}
