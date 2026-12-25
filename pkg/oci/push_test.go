package oci

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/wyrd-company/devcontainer-builder/pkg/registryauth"
)

// pushTarget is a registry behind middle, recording "METHOD path" requests.
func pushTarget(t *testing.T, middle func(next http.Handler) http.Handler) (*Client, Reference, *[]string) {
	t.Helper()
	requests := &[]string{}
	store := registry.New(registry.Logger(log.New(io.Discard, "", 0)))
	if middle != nil {
		store = middle(store)
	}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requests = append(*requests, r.Method+" "+r.URL.Path)
		store.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	client := NewClient()
	client.HTTP, client.Auth = srv.Client(), nil
	return client, Reference{Registry: strings.TrimPrefix(srv.URL, "https://"), Repository: "example/sample"}, requests
}

func sampleArtifact() (manifest, layer []byte) { return artifact([]byte("layer")) }

func artifact(layer []byte) ([]byte, []byte) {
	return []byte(`{"schemaVersion":2,"mediaType":"` + mediaTypeOCIManifest + `","config":{"mediaType":"application/vnd.devcontainers","digest":"` + sha256Digest([]byte("{}")) + `","size":2},"layers":[{"mediaType":"application/vnd.devcontainers.layer.v1+tar","digest":"` + sha256Digest(layer) + `","size":` + strconv.Itoa(len(layer)) + `}]}`), layer
}

func TestPushArtifactUploadsOnce(t *testing.T) {
	client, ref, requests := pushTarget(t, nil)
	manifest, layer := sampleArtifact()
	digest, err := client.PushArtifact(context.Background(), ref, manifest, [][]byte{[]byte("{}"), layer}, []string{"1", "latest"})
	if err != nil || digest != sha256Digest(manifest) {
		t.Fatalf("digest %s, %v", digest, err)
	}
	for _, tag := range []string{"1", "latest"} {
		tagged := ref
		tagged.Tag = tag
		if body, _, err := client.ReadArtifact(tagged); err != nil || string(body) != string(manifest) {
			t.Fatalf("%s: %s, %v", tag, body, err)
		}
	}
	var blob strings.Builder
	if err := client.FetchBlob(ref, sha256Digest(layer), &blob); err != nil || blob.String() != "layer" {
		t.Fatalf("layer %q, %v", blob.String(), err)
	}

	*requests = nil
	if _, err := client.PushArtifact(context.Background(), ref, manifest, [][]byte{[]byte("{}"), layer}, []string{"2"}); err != nil {
		t.Fatal(err)
	}
	want := "GET /v2/example/sample/manifests/" + digest + ",PUT /v2/example/sample/manifests/2"
	if got := strings.Join(*requests, ","); got != want {
		t.Fatalf("a manifest that is already stored gives requests %s, want %s", got, want)
	}
}

// A read token does not permit an upload, so the client answers the second
// challenge and sends the request body again.
func TestPushArtifactAuthenticatesUploads(t *testing.T) {
	client, ref, _ := pushTarget(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/token" {
				_, _ = io.WriteString(w, `{"token":"`+r.URL.Query().Get("scope")+`"}`)
				return
			}
			scope := "pull"
			if r.Method == http.MethodPut {
				scope = "pull,push"
			}
			if r.Header.Get("Authorization") != "Bearer "+scope {
				w.Header().Set("WWW-Authenticate", `Bearer realm="https://`+r.Host+`/token",service="sample",scope="`+scope+`"`)
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	client.Auth = registryauth.Static{ref.Registry: {Username: "ada", Password: "secret"}}
	// Go's transport replays a small body itself.
	manifest, layer := artifact(bytes.Repeat([]byte("x"), 8<<20))
	if _, err := client.PushArtifact(context.Background(), ref, manifest, [][]byte{[]byte("{}"), layer}, []string{"1"}); err != nil {
		t.Fatal(err)
	}
}

func TestPushArtifactStopsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	client, ref, _ := pushTarget(t, func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cancel()
			<-r.Context().Done()
		})
	})
	manifest, layer := sampleArtifact()
	if _, err := client.PushArtifact(ctx, ref, manifest, [][]byte{layer}, []string{"1"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("push: %v", err)
	}
	if _, err := client.PublishedTagsContext(ctx, ref); err == nil {
		t.Fatal("the tag list ignores its context")
	}
}

func TestPushArtifactRetriesTooManyRequestsOnce(t *testing.T) {
	delay := PushRetryDelay
	PushRetryDelay = time.Millisecond
	t.Cleanup(func() { PushRetryDelay = delay })
	manifest, layer := sampleArtifact()
	for refusals, ok := range map[int]bool{1: true, 2: false} {
		left := refusals
		client, ref, _ := pushTarget(t, func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPut && strings.Contains(r.URL.Path, "/manifests/") && left > 0 {
					left--
					w.WriteHeader(http.StatusTooManyRequests)
					return
				}
				next.ServeHTTP(w, r)
			})
		})
		_, err := client.PushArtifact(context.Background(), ref, manifest, [][]byte{[]byte("{}"), layer}, []string{"1"})
		if (err == nil) != ok {
			t.Errorf("%d refusals: %v", refusals, err)
		}
	}
}

func TestPushArtifactReportsRefusals(t *testing.T) {
	manifest, layer := sampleArtifact()
	for _, method := range []string{http.MethodPost, http.MethodPut} {
		client, ref, _ := pushTarget(t, func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == method {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				next.ServeHTTP(w, r)
			})
		})
		_, err := client.PushArtifact(context.Background(), ref, manifest, [][]byte{[]byte("{}"), layer}, []string{"1"})
		if err == nil || !strings.Contains(err.Error(), "403 Forbidden") {
			t.Errorf("%s refused: %v", method, err)
		}
	}
}

// An upload location on another origin does not receive the registry's
// credentials.
func TestPushArtifactKeepsCredentialsFromOtherOrigins(t *testing.T) {
	var elsewhere *httptest.Server
	client, ref, _ := pushTarget(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") == "" {
				w.Header().Set("WWW-Authenticate", `Basic realm="sample"`)
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if r.Method == http.MethodPost {
				w.Header().Set("Location", elsewhere.URL+"/upload?state=1")
				w.WriteHeader(http.StatusAccepted)
				return
			}
			if r.Method == http.MethodPut {
				w.WriteHeader(http.StatusCreated)
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	uploads := 0
	elsewhere = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("the registry's credentials reached another origin")
		}
		if !strings.HasPrefix(r.URL.RawQuery, "digest=sha256:") || !strings.HasSuffix(r.URL.RawQuery, "&state=1") {
			t.Errorf("upload query %q", r.URL.RawQuery)
		}
		uploads++
		w.WriteHeader(http.StatusCreated)
	}))
	t.Cleanup(elsewhere.Close)
	client.HTTP.Transport.(*http.Transport).TLSClientConfig.InsecureSkipVerify = true
	client.Auth = registryauth.Static{ref.Registry: {Username: "ada", Password: "secret"}}
	manifest, layer := sampleArtifact()
	if _, err := client.PushArtifact(context.Background(), ref, manifest, [][]byte{[]byte("{}"), layer}, []string{"1"}); err != nil {
		t.Fatal(err)
	}
	if uploads != 2 {
		t.Fatalf("%d uploads, want 2", uploads)
	}
}

// A signed upload location stays between the client and the origin that issued
// it, and a relative one starts at the URL that answered.
func TestPushArtifactRedirectedUploads(t *testing.T) {
	uploads := 0
	elsewhere := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if referer := r.Header.Get("Referer"); referer != "" {
			t.Errorf("another origin received Referer %q", referer)
		}
		uploads++
		w.WriteHeader(http.StatusCreated)
	}))
	t.Cleanup(elsewhere.Close)
	client, ref, requests := pushTarget(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/v2/"):
				http.Redirect(w, r, "/moved/start", http.StatusTemporaryRedirect)
			case r.Method == http.MethodPost:
				w.Header().Set("Location", "session?signature=secret")
				w.WriteHeader(http.StatusAccepted)
			case r.URL.Path == "/moved/session":
				http.Redirect(w, r, elsewhere.URL+"/store", http.StatusTemporaryRedirect)
			default:
				next.ServeHTTP(w, r)
			}
		})
	})
	client.HTTP.Transport.(*http.Transport).TLSClientConfig.InsecureSkipVerify = true
	if err := client.pushBlob(context.Background(), ref, []byte("layer")); err != nil {
		t.Fatalf("%v; requests %v", err, *requests)
	}
	if uploads != 1 {
		t.Fatalf("%d uploads, want 1", uploads)
	}
}

func TestUploadURL(t *testing.T) {
	const base = "https://registry.example/v2/a/b/blobs/uploads/"
	for location, want := range map[string]string{
		"/v2/a/b/blobs/uploads/1":               "https://registry.example/v2/a/b/blobs/uploads/1?digest=sha256:0",
		"https://registry.example/u?state=x%3D": "https://registry.example/u?digest=sha256:0&state=x%3D",
		"":                                      "",
		"http://registry.example/u":             "",
		"://":                                   "",
	} {
		got, err := uploadURL(base, location, "sha256:0")
		if got != want || (err == nil) != (want != "") {
			t.Errorf("%q: %q, %v; want %q", location, got, err, want)
		}
	}
}

func TestRegistryURLPlainHTTP(t *testing.T) {
	for registry, scheme := range map[string]string{
		"localhost":                   "http",
		"localhost:5000":              "http",
		"localhost:@registry.example": "https",
		"localhost.example:5000":      "https",
		"127.0.0.1:5000":              "https",
	} {
		want := scheme + "://" + registry + "/v2/a/b/tags/list"
		if got := registryURL(Reference{Registry: registry, Repository: "a/b"}, "tags/list"); got != want {
			t.Errorf("%s: %s, want %s", registry, got, want)
		}
	}
}
