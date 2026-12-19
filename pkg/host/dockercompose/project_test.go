// relationships:
//
//	references: [project, override]
package dockercompose

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docker/docker/api/types/container"

	"github.com/wyrd-company/devcontainer-builder/pkg/spec"
)

func TestLoadProject_MergesAndAppliesOverride(t *testing.T) {
	dir := t.TempDir()
	composePath := filepath.Join(dir, "docker-compose.yml")
	composeBody := `services:
  app:
    image: alpine:3.20
  sidecar:
    image: busybox:1.36
`
	if err := os.WriteFile(composePath, []byte(composeBody), 0o644); err != nil {
		t.Fatal(err)
	}

	specPath := filepath.Join(dir, "devcontainer.json")
	specBody := `{"dockerComposeFile": "docker-compose.yml", "service": "app"}`
	if err := os.WriteFile(specPath, []byte(specBody), 0o644); err != nil {
		t.Fatal(err)
	}
	dc, err := spec.Load(specPath)
	if err != nil {
		t.Fatalf("spec.Load: %v", err)
	}

	override, err := OverrideYAML(OverrideInputs{
		Spec:            dc,
		PrimaryImage:    "registry/derived:tag",
		ContainerEnv:    map[string]string{"FOO": "bar"},
		OverrideCommand: true,
	})
	if err != nil {
		t.Fatalf("OverrideYAML: %v", err)
	}

	proj, err := LoadProject(context.Background(), LoadInputs{
		Spec:      dc,
		Workspace: dir,
		Override:  override,
	})
	if err != nil {
		t.Fatalf("LoadProject: %v", err)
	}

	app, err := proj.GetService("app")
	if err != nil {
		t.Fatalf("GetService(app): %v", err)
	}
	if app.Image != "registry/derived:tag" {
		t.Errorf("primary image: got %q want %q", app.Image, "registry/derived:tag")
	}
	// Upstream's override leaves working_dir to the Compose file and image.
	if app.WorkingDir != "" {
		t.Errorf("working_dir: got %q want the service's own (unset)", app.WorkingDir)
	}
	if v, ok := app.Environment["FOO"]; !ok || v == nil || *v != "bar" {
		t.Errorf("env FOO: got %v want bar", app.Environment["FOO"])
	}
	if len(app.Volumes) != 0 {
		t.Errorf("override added mounts: %#v", app.Volumes)
	}
	if len(app.Command) == 0 {
		t.Errorf("override command not applied; got empty command")
	}

	// Sidecar is untouched.
	side, err := proj.GetService("sidecar")
	if err != nil {
		t.Fatalf("GetService(sidecar): %v", err)
	}
	if side.Image != "busybox:1.36" {
		t.Errorf("sidecar image changed: got %q want busybox:1.36", side.Image)
	}
}

func TestLoadProject_PrimaryNotFound(t *testing.T) {
	dir := t.TempDir()
	composePath := filepath.Join(dir, "docker-compose.yml")
	if err := os.WriteFile(composePath, []byte("services:\n  other:\n    image: alpine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	specPath := filepath.Join(dir, "devcontainer.json")
	if err := os.WriteFile(specPath, []byte(`{"dockerComposeFile": "docker-compose.yml", "service": "missing"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	dc, err := spec.Load(specPath)
	if err != nil {
		t.Fatalf("spec.Load: %v", err)
	}
	_, err = LoadProject(context.Background(), LoadInputs{Spec: dc, Workspace: dir})
	if err == nil {
		t.Fatal("LoadProject: expected error, got nil")
	}
	if !errors.Is(err, ErrPrimaryNotFound) {
		t.Errorf("LoadProject: error = %v, want wrap of ErrPrimaryNotFound", err)
	}
}

func TestLoadProject_RejectsSingleMode(t *testing.T) {
	dc := &spec.DevContainer{Image: "alpine"}
	_, err := LoadProject(context.Background(), LoadInputs{Spec: dc})
	if err == nil {
		t.Fatal("LoadProject: expected error for non-compose spec")
	}
	if !strings.Contains(err.Error(), "not in compose mode") {
		t.Errorf("LoadProject error = %q, want substring %q", err.Error(), "not in compose mode")
	}
}

func TestLoadProjectTranslatesRestartPolicyRetries(t *testing.T) {
	dir := t.TempDir()
	compose := `services:
  app:
    image: alpine
    restart: unless-stopped
    deploy:
      restart_policy:
        condition: on-failure
        max_attempts: 3
  sidecar:
    image: alpine
    restart: on-failure:2
`
	if err := os.WriteFile(filepath.Join(dir, "docker-compose.yml"), []byte(compose), 0o644); err != nil {
		t.Fatal(err)
	}
	proj, err := LoadProject(context.Background(), LoadInputs{
		Spec:      &spec.DevContainer{DockerComposeFile: spec.StringOrSlice{}, Service: "app"},
		Workspace: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for service, retries := range map[string]int{"app": 3, "sidecar": 2} {
		svc, err := proj.GetService(service)
		if err != nil {
			t.Fatal(err)
		}
		tr, err := translateService(proj, svc, service, nil, nil, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := container.RestartPolicy{Name: container.RestartPolicyOnFailure, MaximumRetryCount: retries}
		if got := tr.HostConfig.RestartPolicy; got != want {
			t.Errorf("%s restart policy = %+v, want %+v", service, got, want)
		}
	}
}

// Docker Compose resolves relative paths against the first file's directory,
// not the devcontainer workspace.
func TestLoadProjectResolvesPathsFromComposeFileDirectory(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".devcontainer")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "compose.yml"), []byte("services:\n  app:\n    image: alpine:3.20\n    volumes: [./data:/data, ..:/workspace]\n    env_file: [sample.env]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sample.env"), []byte("SAMPLE=value\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "devcontainer.json"), []byte(`{"dockerComposeFile":"compose.yml","service":"app"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	dc, err := spec.Load(filepath.Join(dir, "devcontainer.json"))
	if err != nil {
		t.Fatal(err)
	}
	proj, err := LoadProject(context.Background(), LoadInputs{Spec: dc, Workspace: root, LocalEnv: map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	app := proj.Services["app"]
	sources := map[string]string{}
	for _, v := range app.Volumes {
		sources[v.Target] = v.Source
	}
	if proj.WorkingDir != dir || sources["/data"] != filepath.Join(dir, "data") || sources["/workspace"] != root {
		t.Fatalf("working dir %s, sources %v", proj.WorkingDir, sources)
	}
	if v := app.Environment["SAMPLE"]; v == nil || *v != "value" {
		t.Fatalf("env_file not read from the Compose file directory: %v", app.Environment)
	}
}

func TestLoadProjectResolvesNestedIncludeAndExtendsPaths(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"docker-compose.yml": "include: [outer/compose.yml]\nservices:\n  app: {image: alpine}\n",
		"outer/compose.yml": `include:
  - path: nested/compose.yml
    project_directory: nested
    env_file: nested/settings.env
`,
		"outer/nested/settings.env": "NESTED_TAG=3.20\n",
		"outer/nested/compose.yml": `services:
  sidecar:
    image: alpine:${NESTED_TAG:?missing nested env}
    extends: {file: shared/base.yml, service: base}
    volumes: ["./data:/data"]
`,
		"outer/nested/shared/base.yml": `services:
  base:
    image: alpine
    volumes: ["./inherited:/inherited"]
`,
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	proj, err := LoadProject(context.Background(), LoadInputs{
		Spec:      &spec.DevContainer{DockerComposeFile: spec.StringOrSlice{}, Service: "app"},
		Workspace: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	svc, err := proj.GetService("sidecar")
	if err != nil {
		t.Fatal(err)
	}
	if svc.Image != "alpine:3.20" {
		t.Errorf("sidecar image = %q, want alpine:3.20 from the included env file", svc.Image)
	}
	sources := map[string]string{}
	for _, volume := range svc.Volumes {
		sources[volume.Target] = volume.Source
	}
	if sources["/data"] != filepath.Join(dir, "outer", "nested", "data") ||
		sources["/inherited"] != filepath.Join(dir, "outer", "nested", "shared", "inherited") {
		t.Errorf("sidecar bind sources resolve to %v, want paths relative to the declaring Compose files", sources)
	}
}
