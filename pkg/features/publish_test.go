package features

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/wyrd-company/devcontainer-builder/pkg/oci"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// GitHub's registry reads a package type from the manifest. A local registry
// answers for it here; the comparison with upstream cannot use this name.
func TestPublishAnnotatesGitHubPackages(t *testing.T) {
	store := registry.New(registry.Logger(log.New(io.Discard, "", 0)))
	client := oci.NewClient().WithAuth(nil)
	client.HTTP = &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "ghcr.io" {
			t.Errorf("request to %s", r.URL)
		}
		r.Host, r.RequestURI = r.URL.Host, r.URL.RequestURI()
		if r.Body == nil {
			r.Body = http.NoBody
		}
		answer := httptest.NewRecorder()
		store.ServeHTTP(answer, r)
		response := answer.Result()
		response.Request = r
		return response, nil
	})}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "devcontainer-feature.json"), []byte(`{"id":"sample","version":"1.0.0","name":"Sample"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Publish(context.Background(), client, PublishOptions{Target: dir, Namespace: "example/collection"}); err != nil {
		t.Fatal(err)
	}
	for repository, want := range map[string]string{
		"example/collection/sample": `"annotations":{"dev.containers.metadata":"{\"id\":\"sample\",\"version\":\"1.0.0\",\"name\":\"Sample\"}","com.github.package.type":"devcontainer_feature"}}`,
		"example/collection":        `"annotations":{"com.github.package.type":"devcontainer_collection"}}`,
	} {
		body, _, err := client.ReadArtifact(oci.Reference{Registry: "ghcr.io", Repository: repository, Tag: "latest"})
		if err != nil || !json.Valid(body) || !strings.HasSuffix(string(body), want) {
			t.Errorf("%s: %s, %v; want suffix %s", repository, body, err, want)
		}
	}
}
