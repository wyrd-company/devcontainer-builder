//go:build docker_integration

package authoring

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// testContainers lists the containers that features test labels.
func testContainers(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("docker", "ps", "-aq", "--filter", "label=devcontainer.is_test_run=true").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// removeImages removes the images that the run built for its workspace folders.
// Upstream keeps them, and so does dcb.
func removeImages(t *testing.T, stdout string) {
	t.Helper()
	built := map[string]bool{}
	for _, workspace := range testWorkspace.FindAllString(stdout, -1) {
		sum := sha256.Sum256([]byte(workspace))
		for _, pattern := range []string{fmt.Sprintf("dcb-%x", sum[:8]), "vsc-" + filepath.Base(workspace) + "-*"} {
			out, err := exec.Command("docker", "image", "ls", "--format", "{{.Repository}}:{{.Tag}}", "--filter", "reference="+pattern).Output()
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range strings.Fields(string(out)) {
				built[name] = true
			}
		}
	}
	t.Cleanup(func() {
		for name := range built {
			if out, err := exec.Command("docker", "image", "rm", "-f", name).CombinedOutput(); err != nil {
				t.Errorf("remove %s: %v %s", name, err, out)
			}
		}
	})
}

// TestRun compares whole test runs: containers, scripts, report and exit status.
// Both CLIs remove every labelled container at the end of a run, so it does
// not start while another run has one.
func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"test-all", []string{"--base-image", "debian:12-slim", "--project-folder", "."}},
		{"test-selected", []string{".", "--skip-duplicated", "--filter", "green", "-f", "greet", "color", "-i", "debian:12-slim", "--remote-user", "backup"}},
		{"test-failing", []string{"-p", ".", "-f", "greet", "-i", "debian:12-slim", "--quiet"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if ids := testContainers(t); ids != "" {
				t.Fatalf("another Feature test run has containers: %s", ids)
			}
			dir := collection(t)
			// Resolving a soft dependency would reach its public registry.
			metadata := filepath.Join(dir, "src", "greet", "devcontainer-feature.json")
			data, err := os.ReadFile(metadata)
			if err != nil {
				t.Fatal(err)
			}
			data = bytes.Replace(data, []byte(`"ghcr.io/example/collection/color"`), nil, 1)
			if err := os.WriteFile(metadata, data, 0o644); err != nil {
				t.Fatal(err)
			}
			if tc.name == "test-failing" {
				script := "#!/bin/bash\nsource dev-container-features-test-lib\ncheck \"greeting\" bash -c \"greet | grep absent\"\nreportResults\n"
				if err := os.WriteFile(filepath.Join(dir, "test", "greet", "test.sh"), []byte(script), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			stdout, stderr, code := run(t, dir, append([]string{"features", "test"}, tc.args...)...)
			removeImages(t, stdout)
			// Quiet runs print a dot every half second.
			stdout = regexp.MustCompile(`(?m)^\.+$`).ReplaceAllString(stdout, "<dots>")
			golden(t, tc.name, testReport(dir, stdout, code))
			if t.Failed() {
				t.Logf("stderr:\n%s", stderr)
			}
			// The upstream CLI exits before Docker has removed them all.
			for deadline := time.Now().Add(20 * time.Second); testContainers(t) != ""; time.Sleep(200 * time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatalf("containers remain: %s", testContainers(t))
				}
			}
		})
	}
}
