//go:build docker_integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	dockerclient "github.com/docker/docker/client"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDockerBuildIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping Docker integration test in short mode")
	}
	requireDocker(t)

	root := repoRoot(t)
	bin := buildBinary(t)
	tagBase := fmt.Sprintf("devcontainer-builder/integration-%d", time.Now().UnixNano())

	cases := []struct {
		name       string
		fixture    string
		cacheOnly  bool
		filesystem bool
		assertion  func(*testing.T, string)
	}{
		{
			name:    "buildkit-image",
			fixture: "image",
			assertion: func(t *testing.T, tag string) {
				cfg := inspectImage(t, tag)
				assertEnv(t, cfg.Env, "DCBUILD_SMOKE=image")
				// The base image's WORKDIR survives, as in upstream builds.
				if cfg.WorkingDir != "/" {
					t.Fatalf("working dir = %q, want alpine's /", cfg.WorkingDir)
				}
				if cfg.User != "" {
					t.Fatalf("user = %q, want alpine's default root user", cfg.User)
				}
				runDocker(t, "run", "--rm", tag, "sh", "-lc", "test \"$DCBUILD_SMOKE\" = image && test \"$(id -un)\" = root")
			},
		},
		{
			name:    "buildkit-dockerfile",
			fixture: "dockerfile",
			assertion: func(t *testing.T, tag string) {
				runDocker(t, "run", "--rm", tag, "sh", "-lc", "grep -qx dockerfile-smoke /usr/local/share/dcbuild-smoke-dockerfile")
			},
		},

		{
			name: "cache-only", fixture: "image", cacheOnly: true,
			assertion: func(t *testing.T, tag string) { assertImageAbsent(t, tag) },
		},

		{name: "filesystem-export", fixture: "image", filesystem: true, assertion: func(t *testing.T, tag string) { assertImageAbsent(t, tag) }},
		{
			name:    "buildkit-feature",
			fixture: "features",
			assertion: func(t *testing.T, tag string) {
				runDocker(t, "run", "--rm", tag, "sh", "-lc", "grep -qx feature-smoke /usr/local/share/dcbuild-smoke-feature")
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tag := tagBase + "-" + tc.name + ":latest"
			t.Cleanup(func() {
				removeImage(t, tag)
			})

			args := []string{
				"build",
				"--workspace-folder", filepath.Join(root, "testdata", "smoke", tc.fixture),
				"--image-name", tag,
				"--load",
				"--progress", "plain",
			}

			if tc.cacheOnly {
				args = append(args, "--load=false")
			}
			var outputDir string
			if tc.filesystem {
				outputDir = t.TempDir()
				args = append(args, "--load=false", "--output", outputDir)
			}

			cmd := exec.Command(bin, args...)
			var diagnostics bytes.Buffer
			cmd.Stderr = &diagnostics
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("build: %v, stdout=%s stderr=%s", err, out, diagnostics.String())
			}
			var result map[string]any
			if err := json.Unmarshal(out, &result); err != nil || result["outcome"] != "success" || bytes.Count(out, []byte("\n")) != 1 {
				t.Fatalf("invalid build result: %s (%v)", out, err)
			}

			if tc.filesystem {
				if result["outputDir"] != outputDir || result["imageName"] != nil {
					t.Fatalf("filesystem result=%v", result)
				}
				if _, err := os.Stat(filepath.Join(outputDir, "etc", "alpine-release")); err != nil {
					t.Fatalf("filesystem export missing image file: %v", err)
				}
			} else if tc.cacheOnly {
				if result["cacheOnly"] != true || result["imageName"] != nil {
					t.Fatalf("cache-only result=%v", result)
				}
			} else {
				names, ok := result["imageName"].([]any)
				if !ok || len(names) != 1 || names[0] != tag {
					t.Fatalf("build imageName=%v, want %s", result["imageName"], tag)
				}
			}

			tc.assertion(t, tag)
		})
	}
}

func buildBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "dcbuild")
	runCommand(t, "go", "build", "-o", bin, ".")
	return bin
}

func requireDocker(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("docker"); err != nil {
		skipOrFail(t, "docker is required for Docker integration tests: %v", err)
	}
	cmd := exec.Command("docker", "info")
	if out, err := cmd.CombinedOutput(); err != nil {
		skipOrFail(t, "docker daemon is required for Docker integration tests: %v\n%s", err, out)
	}
}

func skipOrFail(t *testing.T, format string, args ...any) {
	t.Helper()
	if os.Getenv("CI") == "true" {
		t.Fatalf(format, args...)
	}
	t.Skipf(format, args...)
}

func inspectImage(t *testing.T, tag string) imageConfig {
	t.Helper()
	out := runCommand(t, "docker", "image", "inspect", tag)
	writeArtifact(t, safeArtifactName(tag)+"-image-inspect.json", out)
	var images []struct {
		Config imageConfig `json:"Config"`
	}
	if err := json.Unmarshal(out, &images); err != nil {
		t.Fatalf("parse docker image inspect output: %v\n%s", err, out)
	}
	if len(images) != 1 {
		t.Fatalf("docker image inspect returned %d images, want 1", len(images))
	}
	return images[0].Config
}

type imageConfig struct {
	Env        []string `json:"Env"`
	User       string   `json:"User"`
	WorkingDir string   `json:"WorkingDir"`
}

func assertEnv(t *testing.T, env []string, want string) {
	t.Helper()
	for _, got := range env {
		if got == want {
			return
		}
	}
	t.Fatalf("image env missing %q in %v", want, env)
}

func runDocker(t *testing.T, args ...string) []byte {
	t.Helper()
	return runCommand(t, "docker", args...)
}

func runCommand(t *testing.T, name string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = filepath.Join(repoRoot(t), "cmd", "dcbuild")
	out, err := cmd.CombinedOutput()
	if len(out) > 0 {
		t.Logf("%s %s\n%s", name, strings.Join(args, " "), out)
	}
	if err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
	return out
}

func removeImage(t *testing.T, tag string) {
	t.Helper()
	cmd := exec.Command("docker", "image", "rm", "-f", tag)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Logf("cleanup docker image %s failed: %v\n%s", tag, err, out)
	}
}

func writeArtifact(t *testing.T, name string, data []byte) {
	t.Helper()
	dir := os.Getenv("DCBUILD_ARTIFACT_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Logf("create artifact dir %s: %v", dir, err)
		return
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Logf("write artifact %s: %v", path, err)
	}
}

func safeArtifactName(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z',
			r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9':
			return r
		}
		return '-'
	}, s)
}

func assertImageAbsent(t *testing.T, tag string) {
	t.Helper()
	cli, err := dockerclient.NewClientWithOpts(dockerclient.FromEnv, dockerclient.WithAPIVersionNegotiation())
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	if _, err := cli.ImageInspect(context.Background(), tag); !dockerclient.IsErrNotFound(err) {
		t.Fatalf("cache-only image %s unexpectedly exported (error=%v)", tag, err)
	}
}
