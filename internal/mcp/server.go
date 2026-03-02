package mcp

import (
	"context"

	"github.com/Ghostwritten/container-image-mcp/internal/backend"
	"github.com/Ghostwritten/container-image-mcp/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// NewServer creates an MCP server with the given backend and registers all tools and resources.
func NewServer(b backend.Backend) *mcp.Server {
	impl := &mcp.Implementation{
		Name:    "container-image-mcp",
		Version: "0.0.1",
	}
	s := mcp.NewServer(impl, nil)
	tools.RegisterPullImages(s, b)
	tools.RegisterPushImages(s, b)
	tools.RegisterInspectImage(s, b)
	tools.RegisterSaveImages(s, b)
	tools.RegisterLoadImages(s, b)
	tools.RegisterListImages(s, b)
	tools.RegisterExtractFromDockerfile(s, b)
	tools.RegisterExtractFromManifests(s, b)
	tools.RegisterExtractFromCompose(s, b)
	tools.RegisterExtractFromHelm(s, b)
	tools.RegisterExtractFromDirectory(s, b)
	tools.RegisterListRegistryTags(s, b)
	tools.RegisterGetImageManifest(s, b)
	tools.RegisterCheckImageExists(s, b)
	tools.RegisterCompareLocalRemote(s, b)
	tools.RegisterPrepareOfflineBundle(s, b)
	tools.RegisterMirrorImages(s, b)
	tools.RegisterValidateImagesAccessible(s, b)
	tools.RegisterDiffImageLists(s, b)
	tools.RegisterCheckProjectPolicies(s, b)
	tools.RegisterScanProjectVulnerabilities(s, b)
	tools.RegisterImageDriftReport(s, b)
	tools.RegisterRecommendBaseImageUpdates(s, b)
	tools.RegisterAggregateProjectSBOM(s, b)
	RegisterResources(s, b)
	return s
}

// RunStdio runs the server over stdio until the client disconnects.
func RunStdio(ctx context.Context, s *mcp.Server) error {
	return s.Run(ctx, &mcp.StdioTransport{})
}
