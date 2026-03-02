package models

// ImageInfo represents a local or remote image.
type ImageInfo struct {
	ID       string `json:"id"`
	RepoTags []string `json:"repo_tags"`
	Digest   string `json:"digest,omitempty"`
	Size     int64  `json:"size,omitempty"`
}

// ManifestInfo contains manifest and metadata for an image.
type ManifestInfo struct {
	Digest   string                 `json:"digest"`
	Arch     string                 `json:"arch,omitempty"`
	OS       string                 `json:"os,omitempty"`
	Layers   []string               `json:"layers,omitempty"`
	Config   map[string]interface{} `json:"config,omitempty"`
	RepoTags []string               `json:"repo_tags,omitempty"`
}

// PullOpts holds options for pulling images.
type PullOpts struct {
	AllPlatforms bool   `json:"all_platforms,omitempty"`
	Path         string `json:"path,omitempty"` // output path: dir or .tar file
}

// PushOpts holds options for pushing images.
type PushOpts struct {
	AllPlatforms bool `json:"all_platforms,omitempty"`
}

// ListSource specifies where to list images from.
type ListSource struct {
	Type  string `json:"type"`  // "runtime" | "path" | "file"
	Value string `json:"value"` // path or identifier
}
