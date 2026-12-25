package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/registry"
)

type localTransport struct{ http.RoundTripper }

func (l localTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Hostname() != "localhost" {
		return nil, errors.New("request to " + r.URL.Host)
	}
	return l.RoundTripper.RoundTrip(r)
}

func TestFeaturesPublishCommand(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DOCKER_CONFIG", t.TempDir())
	for _, name := range []string{"DOCKER_AUTH_CONFIG", "DEVCONTAINERS_OCI_AUTH", "GITHUB_TOKEN"} {
		t.Setenv(name, "")
	}
	// A regression must not reach a public registry.
	network := http.DefaultTransport
	http.DefaultTransport = localTransport{network}
	t.Cleanup(func() { http.DefaultTransport = network })
	if err := os.WriteFile("devcontainer-feature.json", []byte(`{"id":"sample","version":"1.2.3","name":"Sample"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(registry.New(registry.Logger(log.New(io.Discard, "", 0))))
	t.Cleanup(srv.Close)
	host := "localhost" + srv.URL[strings.LastIndex(srv.URL, ":"):]

	invoke(t, 2, "features", "publish", "--namespace", "example/collection")
	invoke(t, 2, "features", "publish", ".")
	invoke(t, 2, "features", "publish", ".", "-r", "", "-n", "example/collection")
	invoke(t, 2, "features", "publish", ".", "extra", "-n", "example/collection")
	if version, _ := invoke(t, 0, "features", "publish", "--version"); version["version"] != "test-version" {
		t.Fatal(version)
	}
	help, _ := invokeHelp(t, "features", "publish", "--help")
	if !strings.Contains(help, "--registry") || !strings.Contains(help, "--namespace") {
		t.Fatal(help)
	}

	publish := func(want int, args ...string) (string, string) {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), append([]string{"features", "publish"}, args...), "test-version", nil, &stdout, &stderr); code != want {
			t.Fatalf("%v: exit %d, want %d; %s", args, code, want, stderr.String())
		}
		return stdout.String(), stderr.String()
	}
	stdout, stderr := publish(0, ".", "-r", host, "-n", "example/collection")
	if !strings.HasPrefix(stdout, `{"sample":{"publishedTags":["1","1.2","1.2.3","latest"],"digest":"sha256:`) || !strings.Contains(stderr, "example/collection/sample") {
		t.Fatalf("stdout %q, stderr %q", stdout, stderr)
	}
	stdout, stderr = publish(0, ".", "-r", host, "-n", "example/collection")
	if stdout != `{"sample":{}}`+"\n" || !strings.Contains(stderr, "already exists") {
		t.Fatalf("repeated: stdout %q, stderr %q", stdout, stderr)
	}
	srv.Close()
	if stdout, stderr = publish(1, ".", "-r", host, "-n", "example/collection"); stdout != "" || !strings.Contains(stderr, "connection failed") {
		t.Fatalf("unreachable: stdout %q, stderr %q", stdout, stderr)
	}
}
