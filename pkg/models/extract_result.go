package models

// ImageRefList is the unified output format for extract tools.
type ImageRefList struct {
	Images  []string     `json:"images"`
	Sources []SourceInfo `json:"sources,omitempty"`
}

// SourceInfo describes where each image ref was found.
type SourceInfo struct {
	File string   `json:"file"`
	Refs []string `json:"refs"`
}

// DedupeImages deduplicates and normalizes image references.
func DedupeImages(refs []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, r := range refs {
		r = normalizeRef(r)
		if r == "" || seen[r] {
			continue
		}
		seen[r] = true
		out = append(out, r)
	}
	return out
}

func normalizeRef(ref string) string {
	ref = trimSpace(ref)
	if ref == "" || ref == "-" {
		return ""
	}
	return ref
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}
