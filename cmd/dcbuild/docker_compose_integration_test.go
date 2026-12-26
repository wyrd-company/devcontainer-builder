//go:build docker_integration

// relationships:
//
//	references: [CONTRIBUTING]
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	imagetypes "github.com/docker/docker/api/types/image"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/docker/docker/api/types/container"
)

func isolateDockerConfig(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOCKER_CONFIG", dir)
}

func TestDockerComposeCLI(t *testing.T) {
	cli := hostRequireDocker(t, context.Background())
	t.Cleanup(func() { _ = cli.Close() })
	hostEnsureImage(t, context.Background(), cli, "alpine:3.20")
	workspace := hostPrepareWorkspace(t, "alpine:3.20")
	config := filepath.Join(workspace, ".devcontainer", "devcontainer.json")
	body := `{"dockerComposeFile":"compose.yml","service":"app","workspaceFolder":"/workspace","postCreateCommand":"echo ready > /tmp/cli-created"}`
	if err := os.WriteFile(config, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	projectName := "sample-" + strings.TrimPrefix(filepath.Base(workspace), ".tmp-")
	if err := os.WriteFile(filepath.Join(filepath.Dir(config), "compose.yml"), []byte("name: "+projectName+"\nservices:\n  app:\n    image: alpine:3.20\n    volumes: [\"..:/workspace\"]\n    command: [sleep, infinity]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := hostBuildBinary(t)
	tag := fmt.Sprintf("dcbuild-test/cli-compose:%d", time.Now().UnixNano())
	alias := tag + "-alias"
	t.Cleanup(func() {
		_, _ = cli.ImageRemove(context.Background(), tag, imagetypes.RemoveOptions{})
		_, _ = cli.ImageRemove(context.Background(), alias, imagetypes.RemoveOptions{})
	})
	output := hostRunCommand(t, os.Environ(), bin, "build", "--workspace-folder", workspace, "--image-name", tag, "--image-name", alias, "--label", "example.test=value")
	var buildResult map[string]any
	if err := json.Unmarshal(output, &buildResult); err != nil {
		t.Fatal(err)
	}
	names := buildResult["imageName"].([]any)
	if len(names) != 2 || names[0] != tag || names[1] != alias {
		t.Fatalf("Compose image names=%v", names)
	}
	for _, name := range []string{tag, alias} {
		image, err := cli.ImageInspect(context.Background(), name)
		if err != nil || image.Config.Labels["example.test"] != "value" {
			t.Fatalf("Compose build image %s: %+v %v", name, image, err)
		}
	}

	cacheTag := tag + "-cache"
	t.Cleanup(func() { _, _ = cli.ImageRemove(context.Background(), cacheTag, imagetypes.RemoveOptions{}) })
	cacheOutput := hostRunCommand(t, os.Environ(), bin, "build", "--workspace-folder", workspace, "--image-name", cacheTag, "--load=false")
	var cacheResult map[string]any
	if err := json.Unmarshal(cacheOutput, &cacheResult); err != nil || cacheResult["cacheOnly"] != true || cacheResult["imageName"] != nil {
		t.Fatalf("Compose cache-only result=%s (%v)", cacheOutput, err)
	}
	assertImageAbsent(t, cacheTag)
	// Register exact workspace teardown before up so partial failures are cleaned.
	t.Cleanup(func() { _ = hostRunCommandAllowError(bin, "down", "--workspace-folder", workspace) })
	up := hostRunCommand(t, os.Environ(), bin, "up", "--workspace-folder", workspace)
	var result map[string]any
	if err := json.Unmarshal(up, &result); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"containerId", "remoteUser", "remoteWorkspaceFolder", "composeProjectName"} {
		if value, ok := result[field].(string); !ok || value == "" {
			t.Fatalf("missing %s: %v", field, result)
		}
	}

	for _, field := range []string{"imageName", "cacheOnly", "outputDir"} {
		if _, exists := result[field]; exists {
			t.Fatalf("up leaked build result field %s: %v", field, result)
		}
	}
	if result["composeProjectName"] != projectName {
		t.Fatalf("Compose result project = %v, want %q", result["composeProjectName"], projectName)
	}
	id := result["containerId"].(string)
	t.Cleanup(func() {
		_ = cli.ContainerRemove(context.Background(), id, container.RemoveOptions{Force: true, RemoveVolumes: true})
	})
	// Like upstream, the service keeps its own working directory (alpine's /);
	// exec and lifecycle commands still run in the workspace folder.
	if info, err := cli.ContainerInspect(context.Background(), id); err != nil || info.Config.WorkingDir != "/" {
		t.Fatalf("Compose working dir = %+v (%v), want alpine's /", info.Config, err)
	}
	out := hostRunCommand(t, os.Environ(), bin, "exec", "--workspace-folder", workspace, "--", "sh", "-c", "cat /tmp/cli-created; pwd")
	if !bytes.Equal(out, []byte("ready\n/workspace\n")) {
		t.Fatalf("compose exec=%q", out)
	}
	ttyOut := hostRunCommand(t, os.Environ(), bin, "exec", "--tty", "--workspace-folder", workspace, "--", "cat", "/tmp/cli-created")
	if !bytes.Contains(ttyOut, []byte("ready")) {
		t.Fatalf("Compose TTY output=%q", ttyOut)
	}

	failed := exec.Command(bin, "exec", "--workspace-folder", workspace, "--", "sh", "-c", "echo diagnostic; exit 7")
	var logs bytes.Buffer
	failed.Stderr = &logs
	output, err := failed.Output()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 7 {
		t.Fatalf("exec failure=%v output=%s logs=%s", err, output, logs.String())
	}
	if string(output) != "diagnostic\n" || logs.Len() != 0 {
		t.Fatalf("exec pass-through stdout=%q stderr=%q", output, logs.String())
	}

	if err := os.Remove(config); err != nil {
		t.Fatal(err)
	}
	hostRunCommand(t, os.Environ(), bin, "down", "--workspace-folder", workspace)
	if _, err := cli.ContainerInspect(context.Background(), id); err == nil {
		t.Fatal("Compose primary still exists after down without config")
	}

}

func TestDockerLifecycleCLI(t *testing.T) {
	cli := hostRequireDocker(t, context.Background())
	t.Cleanup(func() { _ = cli.Close() })
	hostEnsureImage(t, context.Background(), cli, "alpine:3.20")
	workspace := hostPrepareWorkspace(t, "alpine:3.20")
	config := filepath.Join(workspace, ".devcontainer", "devcontainer.json")
	if err := os.WriteFile(config, []byte(`{"image":"alpine:3.20","workspaceFolder":"/workspace","workspaceMount":"type=bind,source=${localWorkspaceFolder},target=/workspace","onCreateCommand":"echo create >> /tmp/hooks","postAttachCommand":"echo attach >> /tmp/hooks"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := hostBuildBinary(t)
	t.Cleanup(func() { _ = hostRunCommandAllowError(bin, "down", "--workspace-folder", workspace) })
	output := hostRunCommand(t, os.Environ(), bin, "up", "--workspace-folder", workspace, "--skip-post-create")
	var first map[string]any
	if err := json.Unmarshal(output, &first); err != nil {
		t.Fatal(err)
	}
	hostRunCommand(t, os.Environ(), bin, "exec", "--workspace-folder", workspace, "--", "test", "!", "-e", "/tmp/hooks")
	phaseOutput := hostRunCommand(t, os.Environ(), bin, "run-user-commands", "--workspace-folder", workspace, "--skip-post-attach")
	var phaseResult map[string]json.RawMessage
	if err := json.Unmarshal(phaseOutput, &phaseResult); err != nil {
		t.Fatal(err)
	}
	if string(phaseResult["phasesRun"]) != `[{"hook":"onCreateCommand","origin":"devcontainer.json"}]` {
		t.Fatalf("lifecycle phasesRun=%s", phaseResult["phasesRun"])
	}
	hostRunCommand(t, os.Environ(), bin, "set-up", "--workspace-folder", workspace, "--container-id", first["containerId"].(string), "--skip-post-attach")
	logs := hostRunCommand(t, os.Environ(), bin, "exec", "--workspace-folder", workspace, "--", "cat", "/tmp/hooks")
	if string(logs) != "create\n" {
		t.Fatalf("lifecycle skip/markers: %q", logs)
	}
	output = hostRunCommand(t, os.Environ(), bin, "up", "--workspace-folder", workspace, "--remove-existing-container", "--skip-post-attach")
	var second map[string]any
	if err := json.Unmarshal(output, &second); err != nil {
		t.Fatal(err)
	}
	if first["containerId"] == second["containerId"] {
		t.Fatal("remove-existing-container reused the container")
	}
	logs = hostRunCommand(t, os.Environ(), bin, "exec", "--tty", "--workspace-folder", workspace, "--", "cat", "/tmp/hooks")
	if !bytes.Contains(logs, []byte("create")) {
		t.Fatalf("TTY output=%q", logs)
	}
}

// Without workspaceFolder, upstream reports "/" and runs lifecycle commands
// there; the Compose file owns mounts and no automatic bind is added.
func TestDockerComposeCLIDefaultWorkspaceFolder(t *testing.T) {
	cli := hostRequireDocker(t, context.Background())
	t.Cleanup(func() { _ = cli.Close() })
	hostEnsureImage(t, context.Background(), cli, "alpine:3.20")
	workspace := hostPrepareWorkspace(t, "alpine:3.20")
	config := filepath.Join(workspace, ".devcontainer", "devcontainer.json")
	body := `{"dockerComposeFile":"compose.yml","service":"app","postCreateCommand":"pwd > /tmp/lifecycle-dir"}`
	if err := os.WriteFile(config, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(config), "compose.yml"), []byte("services:\n  app:\n    image: alpine:3.20\n    command: [sleep, infinity]\n    volumes: [./created:/created]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := hostBuildBinary(t)
	t.Cleanup(func() { _ = hostRunCommandAllowError(bin, "down", "--workspace-folder", workspace) })
	var result map[string]any
	if err := json.Unmarshal(hostRunCommand(t, os.Environ(), bin, "up", "--workspace-folder", workspace), &result); err != nil {
		t.Fatal(err)
	}
	if result["remoteWorkspaceFolder"] != "/" {
		t.Fatalf("remoteWorkspaceFolder = %v, want /", result["remoteWorkspaceFolder"])
	}
	// Like docker compose, plain binds use the Bind API: Docker creates a
	// missing host path and reports the access mode.
	info, err := cli.ContainerInspect(context.Background(), result["containerId"].(string))
	if err != nil {
		t.Fatal(err)
	}
	modes := map[string]string{}
	for _, m := range info.Mounts {
		modes[m.Destination] = m.Mode
	}
	if len(modes) != 1 || modes["/created"] != "rw" {
		t.Fatalf("bind modes = %v", modes)
	}
	out := hostRunCommand(t, os.Environ(), bin, "exec", "--workspace-folder", workspace, "--", "sh", "-c", "cat /tmp/lifecycle-dir; pwd")
	if string(out) != "/\n/\n" {
		t.Fatalf("lifecycle and exec dir = %q", out)
	}
}

// Like upstream, remoteEnv reaches exec and lifecycle commands but not the
// service's container environment.
func TestDockerComposeCLIRemoteEnvScope(t *testing.T) {
	cli := hostRequireDocker(t, context.Background())
	t.Cleanup(func() { _ = cli.Close() })
	hostEnsureImage(t, context.Background(), cli, "alpine:3.20")
	workspace := hostPrepareWorkspace(t, "alpine:3.20")
	config := filepath.Join(workspace, ".devcontainer", "devcontainer.json")
	body := `{"dockerComposeFile":"compose.yml","service":"app","workspaceFolder":"/workspace","containerEnv":{"SAMPLE_CONTAINER":"container"},"remoteEnv":{"SAMPLE_REMOTE":"remote"},"postCreateCommand":"echo $SAMPLE_REMOTE > /tmp/lifecycle-env"}`
	if err := os.WriteFile(config, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(config), "compose.yml"), []byte("services:\n  app:\n    image: alpine:3.20\n    volumes: [\"..:/workspace\"]\n    command: [sleep, infinity]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := hostBuildBinary(t)
	t.Cleanup(func() { _ = hostRunCommandAllowError(bin, "down", "--workspace-folder", workspace) })
	var result map[string]any
	if err := json.Unmarshal(hostRunCommand(t, os.Environ(), bin, "up", "--workspace-folder", workspace), &result); err != nil {
		t.Fatal(err)
	}
	info, err := cli.ContainerInspect(context.Background(), result["containerId"].(string))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(info.Config.Env, "SAMPLE_CONTAINER=container") || slices.ContainsFunc(info.Config.Env, func(e string) bool { return strings.HasPrefix(e, "SAMPLE_REMOTE=") }) {
		t.Fatalf("container env = %v, want containerEnv only", info.Config.Env)
	}
	out := hostRunCommand(t, os.Environ(), bin, "exec", "--workspace-folder", workspace, "--", "sh", "-c", "cat /tmp/lifecycle-env; echo $SAMPLE_REMOTE")
	if string(out) != "remote\nremote\n" {
		t.Fatalf("lifecycle and exec remoteEnv = %q", out)
	}
}

func TestDockerComposeObjectCleanupCLI(t *testing.T) {
	ctx := context.Background()
	cli := hostRequireDocker(t, ctx)
	defer cli.Close()
	hostEnsureImage(t, ctx, cli, "alpine:3.20")
	bin := hostBuildBinary(t)
	for _, selected := range []bool{false, true} {
		t.Run(map[bool]string{false: "default", true: "selected"}[selected], func(t *testing.T) {
			workspace := hostPrepareWorkspace(t, "alpine:3.20")
			config := filepath.Join(workspace, ".devcontainer", "devcontainer.json")
			parent := t.TempDir()
			if err := os.WriteFile(filepath.Join(parent, "keep"), []byte("sentinel"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(config, []byte(`{"dockerComposeFile":"compose.yml","service":"app"}`), 0600); err != nil {
				t.Fatal(err)
			}
			body := "services:\n  app:\n    image: alpine:3.20\n    command: [sleep, infinity]\n    configs: [sample]\n    secrets: [token]\nconfigs:\n  sample:\n    content: synthetic-config\nsecrets:\n  token:\n    environment: SAMPLE_TOKEN\n"
			if err := os.WriteFile(filepath.Join(filepath.Dir(config), "compose.yml"), []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = hostRunCommandAllowError(bin, "down", "--workspace-folder", workspace) })
			args := []string{"up", "--workspace-folder", workspace, "--skip-post-create"}
			if selected {
				args = append(args, "--user-data-folder", parent+"/./")
			}
			env := append(os.Environ(), "SAMPLE_TOKEN=synthetic-token")
			output := hostRunCommand(t, env, bin, args...)
			var result map[string]any
			if err := json.Unmarshal(output, &result); err != nil {
				t.Fatal(err)
			}
			info, err := cli.ContainerInspect(ctx, result["containerId"].(string))
			if err != nil {
				t.Fatal(err)
			}
			var paths []string
			root := ""
			for _, m := range info.Mounts {
				if m.Destination == "/sample" || m.Destination == "/run/secrets/token" {
					paths = append(paths, m.Source)
					root = filepath.Dir(filepath.Dir(m.Source))
					want := filepath.Join(os.TempDir(), "dcbuild-compose")
					if selected {
						want = parent
					}
					if filepath.Dir(root) != want {
						t.Fatalf("object path outside selected folder: %s", m.Source)
					}
				}
			}
			if len(paths) != 2 {
				t.Fatalf("object mount count=%d", len(paths))
			}
			values := hostRunCommand(t, env, bin, "exec", "--workspace-folder", workspace, "--", "sh", "-c", "cat /sample; echo; cat /run/secrets/token")
			if string(values) != "synthetic-config\nsynthetic-token" {
				t.Fatal("container-visible object values differ")
			}
			// The next command is a fresh process with neither the secret environment nor
			// the creation-time folder option. Its source config is malformed.
			if err := os.WriteFile(config, []byte("{"), 0600); err != nil {
				t.Fatal(err)
			}
			if selected {
				saved := parent + "-saved"
				if err := os.Rename(parent, saved); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if _, err := os.Stat(saved); err == nil {
						_ = os.Remove(parent)
						_ = os.Rename(saved, parent)
					}
				})
				if err := os.WriteFile(parent, []byte("blocked"), 0600); err != nil {
					t.Fatal(err)
				}
				if err := hostRunCommandAllowError(bin, "down", "--workspace-folder", workspace); err == nil {
					t.Fatal("down claimed successful secret cleanup")
				}
				if err := os.Remove(parent); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(saved, parent); err != nil {
					t.Fatal(err)
				}
				if _, err := cli.ContainerInspect(ctx, info.ID); err == nil {
					t.Fatal("expected container removed before failed cleanup")
				}
			}
			hostRunCommand(t, append(os.Environ(), "TMPDIR="+t.TempDir()), bin, "down", "--workspace-folder", workspace)
			// Missing configuration must permit idempotent teardown too.
			if err := os.Remove(config); err != nil {
				t.Fatal(err)
			}
			hostRunCommand(t, os.Environ(), bin, "down", "--workspace-folder", workspace)
			for _, path := range append(paths, root) {
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Fatalf("secret/config residue at %s: %v", path, err)
				}
			}
			entries, err := os.ReadDir(parent)
			if err != nil || len(entries) != 1 || entries[0].Name() != "keep" {
				t.Fatalf("parent residue: %v %v", entries, err)
			}
		})
	}
}
