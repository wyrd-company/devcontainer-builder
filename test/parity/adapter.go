// relationships:
//
//	references: README
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
)

// Adapter owns CLI-specific arguments and JSON extraction. Observation,
// scoring, fixture preparation and teardown are shared.
type Adapter interface {
	Name() string
	// Up runs up for the workspace with the fixture's extra up arguments.
	Up(ctx context.Context, r *Runner, workspace string, args []string) ([]byte, error)
}

type DCBUILDAdapter struct{ Binary string }

func (DCBUILDAdapter) Name() string { return "dcbuild (native BuildKit, JSON result)" }

// Up passes only the options upstream up receives. dcbuild up builds a derived
// image for --image-name or --label even when the configuration needs none.
func (a DCBUILDAdapter) Up(ctx context.Context, r *Runner, workspace string, args []string) ([]byte, error) {
	body, err := r.command(ctx, a.Binary, append([]string{"up", "--workspace-folder", workspace}, args...)...)
	if err != nil {
		return body, err
	}
	var result struct {
		Outcome string `json:"outcome"`
	}
	err = json.Unmarshal(body, &result)
	if bytes.Count(body, []byte("\n")) != 1 || err != nil {
		return body, fmt.Errorf("dcbuild up must emit exactly one JSON result line")
	}
	if result.Outcome != "success" {
		return body, fmt.Errorf("dcbuild up reported outcome %q", result.Outcome)
	}
	return body, nil
}

type UpstreamAdapter struct{ Version string }

func (a UpstreamAdapter) Name() string { return "@devcontainers/cli@" + a.Version }
func (a UpstreamAdapter) Up(ctx context.Context, r *Runner, workspace string, args []string) ([]byte, error) {
	return r.command(ctx, "npx", append([]string{"--yes", "@devcontainers/cli@" + a.Version, "up", "--workspace-folder", workspace}, args...)...)
}

func buildAdapter(ctx context.Context, r *Runner) (Adapter, error) {
	a := DCBUILDAdapter{Binary: filepath.Join(r.temp, "dcbuild")}
	if _, err := r.command(ctx, "go", "build", "-o", a.Binary, "./cmd/dcbuild"); err != nil {
		return nil, err
	}
	return a, nil
}
