package version

import (
	"strconv"
	"strings"
)

// Compare returns: -1 if a < b, 0 if a == b, 1 if a > b
func Compare(a, b string) int {
	partsA := parseVersion(a)
	partsB := parseVersion(b)
	for i := 0; i < len(partsA) || i < len(partsB); i++ {
		var na, nb int
		if i < len(partsA) {
			na = partsA[i]
		}
		if i < len(partsB) {
			nb = partsB[i]
		}
		if na < nb {
			return -1
		}
		if na > nb {
			return 1
		}
	}
	return 0
}

// Less returns true if a < b
func Less(a, b string) bool {
	return Compare(a, b) < 0
}

// Greater returns true if a > b
func Greater(a, b string) bool {
	return Compare(a, b) > 0
}

func parseVersion(s string) []int {
	var parts []int
	for _, p := range strings.Split(s, ".") {
		n, _ := strconv.Atoi(strings.TrimSpace(p))
		parts = append(parts, n)
	}
	return parts
}

// ParseImageRef returns repo and tag from image ref (e.g. nginx:1.21 -> nginx, 1.21)
func ParseImageRef(ref string) (repo, tag string) {
	if idx := strings.LastIndex(ref, ":"); idx >= 0 {
		after := ref[idx+1:]
		if !strings.Contains(after, "/") && after != "" {
			return ref[:idx], after
		}
	}
	return ref, ""
}
