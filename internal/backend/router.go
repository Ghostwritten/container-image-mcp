package backend

import (
	"context"
	"os/exec"
	"strings"
)

// Router selects and returns an available backend.
type Router struct {
	preferred string
	authFile  string
}

// NewRouter creates a Router with optional preferred backend.
func NewRouter(preferred, authFile string) *Router {
	return &Router{
		preferred: strings.ToLower(strings.TrimSpace(preferred)),
		authFile:  authFile,
	}
}

// Select returns a backend.
func (r *Router) Select(ctx context.Context) (Backend, error) {
	if r.preferred != "" {
		switch r.preferred {
		case "skopeo":
			if r.hasCLI("skopeo") {
				return NewSkopeoBackend(r.authFile), nil
			}
			return nil, ErrBackendNotFound
		case "docker":
			if r.hasCLI("docker") {
				return NewDockerBackend(), nil
			}
			return nil, ErrBackendNotFound
		case "podman":
			if r.hasCLI("podman") {
				return NewPodmanBackend(), nil
			}
			return nil, ErrBackendNotFound
		case "nerdctl":
			if r.hasCLI("nerdctl") {
				return NewNerdctlBackend(), nil
			}
			return nil, ErrBackendNotFound
		case "hpn", "harpoon":
			if r.hasCLI("hpn") {
				return NewHarpoonBackend(r.authFile), nil
			}
			return nil, ErrBackendNotFound
		default:
			return nil, ErrBackendNotFound
		}
	}
	// Auto-detect: prefer skopeo for daemon-less, then docker, podman, nerdctl
	if r.hasCLI("skopeo") {
		return NewSkopeoBackend(r.authFile), nil
	}
	if r.hasCLI("docker") {
		return NewDockerBackend(), nil
	}
	if r.hasCLI("podman") {
		return NewPodmanBackend(), nil
	}
	if r.hasCLI("nerdctl") {
		return NewNerdctlBackend(), nil
	}
	if r.hasCLI("hpn") {
		return NewHarpoonBackend(r.authFile), nil
	}
	return nil, ErrBackendNotFound
}

func (r *Router) hasCLI(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
