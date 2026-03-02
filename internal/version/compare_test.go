package version

import (
	"testing"
)

func TestParseImageRef(t *testing.T) {
	tests := []struct {
		in   string
		repo string
		tag  string
	}{
		{"nginx:1.21", "nginx", "1.21"},
		{"nginx", "nginx", ""},
		{"gcr.io/foo/bar:1.0", "gcr.io/foo/bar", "1.0"},
		{"alpine:3.18", "alpine", "3.18"},
	}
	for _, tt := range tests {
		repo, tag := ParseImageRef(tt.in)
		if repo != tt.repo || tag != tt.tag {
			t.Errorf("ParseImageRef(%q) = %q, %q; want %q, %q", tt.in, repo, tag, tt.repo, tt.tag)
		}
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.0", "1.1", -1},
		{"1.1", "1.0", 1},
		{"1.0", "1.0", 0},
		{"2.0", "1.9", 1},
		{"1.10", "1.9", 1},
		{"3.18", "3.19", -1},
	}
	for _, tt := range tests {
		got := Compare(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("Compare(%q, %q) = %d; want %d", tt.a, tt.b, got, tt.want)
		}
	}
}
