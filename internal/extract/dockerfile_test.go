package extract

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFromDockerfile(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "Dockerfile")
	list, err := FromDockerfile(path)
	if err != nil {
		t.Fatalf("FromDockerfile: %v", err)
	}
	want := []string{"alpine:3.18", "golang:1.21-alpine"}
	if len(list.Images) != len(want) {
		t.Errorf("got %d images, want %d: %v", len(list.Images), len(want), list.Images)
	}
	for i, img := range list.Images {
		if img != want[i] {
			t.Errorf("images[%d] = %q, want %q", i, img, want[i])
		}
	}
}

func TestFromDockerfile_NotFound(t *testing.T) {
	_, err := FromDockerfile("/nonexistent/path/Dockerfile")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestFromDockerfile_Scratch(t *testing.T) {
	tmp := t.TempDir()
	f := filepath.Join(tmp, "Dockerfile")
	if err := os.WriteFile(f, []byte("FROM scratch\nRUN echo ok\n"), 0644); err != nil {
		t.Fatal(err)
	}
	list, err := FromDockerfile(f)
	if err != nil {
		t.Fatalf("FromDockerfile: %v", err)
	}
	if len(list.Images) != 0 {
		t.Errorf("scratch should be excluded, got %v", list.Images)
	}
}
