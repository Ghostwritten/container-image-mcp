package extract

import (
	"path/filepath"
	"testing"
)

func TestFromCompose(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "docker-compose.yml")
	list, err := FromCompose(path)
	if err != nil {
		t.Fatalf("FromCompose: %v", err)
	}
	want := []string{"nginx:1.21", "golang:1.21-alpine"}
	if len(list.Images) != len(want) {
		t.Errorf("got %d images, want %d: %v", len(list.Images), len(want), list.Images)
	}
	for i, img := range list.Images {
		if img != want[i] {
			t.Errorf("images[%d] = %q, want %q", i, img, want[i])
		}
	}
}
