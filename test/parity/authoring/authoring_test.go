// Package authoring compares the Feature authoring commands with the pinned
// upstream CLI. The golden files under testdata/golden hold upstream's normalized
// results. By default the tests run dcbuild against them and need neither Node nor
// Docker. With -upstream they run the upstream CLI instead, and -update writes
// its results. Registries are in-process servers on localhost.
// relationships:
//
//	references: [../README, ../../../pkg/cli/features_publish, ../../../pkg/cli/features_package]
package authoring

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/wyrd-company/devcontainer-builder/pkg/cli"
	"github.com/wyrd-company/devcontainer-builder/pkg/oci"
)

var (
	upstream = flag.Bool("upstream", false, "run the upstream CLI through npx instead of dcbuild")
	update   = flag.Bool("update", false, "with -upstream, write the golden files")
)

// run executes one command of the selected CLI in dir.
func run(t *testing.T, dir string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	t.Setenv("DOCKER_CONFIG", t.TempDir())
	for _, name := range []string{"DOCKER_AUTH_CONFIG", "DEVCONTAINERS_OCI_AUTH", "GITHUB_TOKEN"} {
		t.Setenv(name, "")
	}
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	if !*upstream {
		code = cli.Run(context.Background(), args, "test-version", nil, &out, &errOut)
		return out.String(), errOut.String(), code
	}
	cmd := exec.Command("npx", append([]string{"--yes", upstreamPackage(t)}, args...)...)
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	t.Logf("upstream %v: %s", args, errOut.String())
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return out.String(), errOut.String(), cmd.ProcessState.ExitCode()
}

// golden compares the selected CLI's normalized result with upstream's.
func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join(goldenDir, name+".txt")
	if *upstream && *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("%s differs from upstream\n--- got\n%s\n--- want\n%s", name, got, want)
	}
}

var goldenDir, collectionDir string

func TestMain(m *testing.M) {
	flag.Parse()
	root, err := filepath.Abs("testdata")
	if err != nil {
		log.Fatal(err)
	}
	goldenDir, collectionDir = filepath.Join(root, "golden"), filepath.Join(root, "collection")
	os.Exit(m.Run())
}

// collection copies the sample collection so a command cannot change it, and
// fixes the file modes, which Git records only in part.
func collection(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	err := filepath.WalkDir(collectionDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(collectionDir, path)
		target := filepath.Join(dir, rel)
		if entry.IsDir() {
			return errors.Join(os.MkdirAll(target, 0o755), os.Chmod(target, 0o755))
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			return errors.Join(err, os.Symlink(link, target))
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		mode := fs.FileMode(0o644)
		if info.Mode()&0o100 != 0 {
			mode = 0o755
		}
		return errors.Join(os.WriteFile(target, data, mode), os.Chmod(target, mode))
	})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// files lists a folder's entries with the digests of its files.
func files(t *testing.T, dir string) string {
	t.Helper()
	var out strings.Builder
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		sum := ""
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sum = digest(data)
		}
		fmt.Fprintf(&out, "%v %s %s\n", info.Mode(), strings.TrimPrefix(path, dir), sum)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func startRegistry(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(registry.New(registry.Logger(log.New(io.Discard, "", 0))))
	t.Cleanup(srv.Close)
	return "localhost:" + srv.URL[strings.LastIndex(srv.URL, ":")+1:]
}

func get(t *testing.T, url string) []byte {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "application/vnd.oci.image.manifest.v1+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: %s %v", url, resp.Status, err)
	}
	return body
}

// archive lists the entries of a Feature archive. Entry order, owners and
// times depend on the tar writer and the checkout, not on the command.
func archive(t *testing.T, data []byte) string {
	t.Helper()
	var entries []string
	r := tar.NewReader(bytes.NewReader(data))
	for {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		mode := fmt.Sprintf("%04o", h.Mode&0o777)
		if h.Typeflag == tar.TypeSymlink {
			mode = "link" // Symlink modes are not portable.
		}
		entries = append(entries, fmt.Sprintf("%s %c %s %q %q\n", mode, h.Typeflag, h.Name, h.Linkname, body))
	}
	sort.Strings(entries)
	return strings.Join(entries, "")
}

func TestPackage(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"package-collection", []string{"src"}},
		{"package-single", []string{"src/color"}},
		{"package-existing-output", []string{"src", "--output-folder", "src"}},
		{"package-forced", []string{"src/greet", "-f", "-o", "previous"}},
		{"package-missing-install", []string{"broken"}},
		{"package-empty", []string{"src/not-a-feature"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := collection(t)
			if err := errors.Join(
				os.MkdirAll(filepath.Join(dir, "previous", "stale"), 0o755),
				os.MkdirAll(filepath.Join(dir, "broken", "sample"), 0o755),
				os.WriteFile(filepath.Join(dir, "broken", "sample", "devcontainer-feature.json"), []byte(`{"id":"sample","version":"1.0.0","name":"Sample"}`), 0o644),
			); err != nil {
				t.Fatal(err)
			}
			sources := files(t, filepath.Join(dir, "src"))
			_, _, code := run(t, dir, append([]string{"features", "package"}, tc.args...)...)
			if got := files(t, filepath.Join(dir, "src")); got != sources {
				t.Errorf("the source folder changed\n--- got\n%s\n--- want\n%s", got, sources)
			}
			var got strings.Builder
			fmt.Fprintf(&got, "exit %d\n", code)
			output := "output"
			if tc.name == "package-forced" {
				output = "previous"
			}
			entries, _ := os.ReadDir(filepath.Join(dir, output))
			for _, file := range entries {
				data, err := os.ReadFile(filepath.Join(dir, output, file.Name()))
				if err != nil {
					t.Fatal(err)
				}
				fmt.Fprintf(&got, "== %s\n", file.Name())
				if strings.HasSuffix(file.Name(), ".tgz") {
					got.WriteString(archive(t, data))
				} else {
					fmt.Fprintf(&got, "%s\n", data)
				}
			}
			golden(t, tc.name, got.String())
		})
	}
}

// contents lists every tag, and each manifest that is not in seen with its
// layer. A Feature archive's digest and size depend on the tar writer, so they
// are replaced after the archive is read; every other byte is upstream's.
func contents(t *testing.T, host string, seen map[string]string) (string, func(string) string) {
	t.Helper()
	var catalog struct{ Repositories []string }
	if err := json.Unmarshal(get(t, "http://"+host+"/v2/_catalog"), &catalog); err != nil {
		t.Fatal(err)
	}
	var out, tags strings.Builder
	sort.Strings(catalog.Repositories)
	for _, repo := range catalog.Repositories {
		base := "http://" + host + "/v2/" + repo
		var list struct{ Tags []string }
		if err := json.Unmarshal(get(t, base+"/tags/list"), &list); err != nil {
			t.Fatal(err)
		}
		for _, tag := range list.Tags {
			data := get(t, base+"/manifests/"+tag)
			var manifest oci.Manifest
			if err := json.Unmarshal(data, &manifest); err != nil {
				t.Fatal(err)
			}
			key := digest(data)
			if seen[key] == "" {
				seen[key] = key
				if blob := get(t, base+"/blobs/"+manifest.Config.Digest); string(blob) != "{}" {
					t.Fatalf("config blob of %s = %q", repo, blob)
				}
				text, layer := string(data), manifest.Layers[0]
				listing := string(get(t, base+"/blobs/"+layer.Digest))
				if layer.Size != int64(len(listing)) {
					t.Errorf("%s:%s declares a layer of %d bytes; it has %d", repo, tag, layer.Size, len(listing))
				}
				if strings.HasSuffix(layer.MediaType, "+tar") {
					seen[key] = fmt.Sprintf("sha256:<manifest %d>", len(seen))
					listing = archive(t, []byte(listing))
					text = strings.NewReplacer(layer.Digest, "sha256:<layer>", fmt.Sprintf(`"size":%d,"annotations"`, layer.Size), `"size":<layer>,"annotations"`).Replace(text)
				}
				fmt.Fprintf(&out, "== %s@%s\n%s\n%s\n", repo, seen[key], text, listing)
			}
			fmt.Fprintf(&tags, "%s:%s %s\n", repo, tag, seen[key])
		}
	}
	return tags.String() + out.String(), func(text string) string {
		for sum, name := range seen {
			text = strings.ReplaceAll(text, sum, name)
		}
		return text
	}
}

func TestPublish(t *testing.T) {
	dir, host, seen := collection(t), startRegistry(t), map[string]string{}
	metadata := filepath.Join(dir, "src", "color", "devcontainer-feature.json")
	original, err := os.ReadFile(metadata)
	if err != nil {
		t.Fatal(err)
	}
	steps := []struct{ name, version string }{
		{"publish-first", "1.2.3"},
		{"publish-repeated", "1.2.3"},
		{"publish-newer-major", "2.0.0"},
		{"publish-older-patch", "1.2.4"},
		{"publish-older-minor", "1.1.0"},
		{"publish-prerelease", "2.1.0-rc.1"},
		{"publish-invalid-version", "next"},
	}
	for _, step := range steps {
		data := bytes.Replace(original, []byte(`"1.2.3"`), []byte(`"`+step.version+`"`), 1)
		if err := os.WriteFile(metadata, data, 0o644); err != nil {
			t.Fatal(err)
		}
		stdout, _, code := run(t, dir, "features", "publish", "src", "-r", host, "-n", "Example/collection")
		state, normalize := contents(t, host, seen)
		golden(t, step.name, fmt.Sprintf("exit %d\n%s%s", code, normalize(stdout), state))
	}
}

func TestPublishFailures(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"publish-invalid-namespace", []string{"src", "-n", "example/col lection"}},
		{"publish-missing-target", []string{"missing", "-n", "example/collection"}},
		{"publish-folder-id-mismatch", []string{"renamed", "-n", "example/collection"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, host := collection(t), startRegistry(t)
			if err := errors.Join(os.Mkdir(filepath.Join(dir, "renamed"), 0o755), os.Rename(filepath.Join(dir, "src", "greet"), filepath.Join(dir, "renamed", "other"))); err != nil {
				t.Fatal(err)
			}
			stdout, _, code := run(t, dir, append([]string{"features", "publish", "--registry", host}, tc.args...)...)
			state, _ := contents(t, host, map[string]string{})
			golden(t, tc.name, fmt.Sprintf("exit %d\n%s%s", code, stdout, state))
		})
	}
}

// published pushes sample Features and returns the normalizer for reports about
// them. Metadata that names the registry gives a manifest digest that changes
// with its port.
func published(t *testing.T, host string) func(string) string {
	t.Helper()
	names := []string{}
	client := oci.NewClient().WithAuth(nil)
	for _, feature := range []struct{ id, tags, metadata string }{
		{"color", "1.0.0,1.2.3,1,latest", `{"id":"color","version":"1.2.3","name":"Color <1> & é","options":{"scale":{"type":"string","default":"1.50"}},"currentId":"color","legacyIds":["old-color"]}`},
		{"shape", "2.0.0,2", `{"id":"shape","version":"2.0.0","name":"Shape","dependsOn":{"` + host + `/example/collection/color:1":{"favorite":"gold"}}}`},
		{"scene", "0.1.0,latest", `{"id":"scene","version":"0.1.0","name":"Scene","dependsOn":{"` + host + `/example/collection/shape:2":{}},"installsAfter":["` + host + `/example/collection/color"]}`},
	} {
		layer := []byte("layer of " + feature.id)
		annotation, err := json.Marshal(feature.metadata)
		if err != nil {
			t.Fatal(err)
		}
		manifest := fmt.Sprintf(`{"schemaVersion":2,"mediaType":"application/vnd.oci.image.manifest.v1+json","config":{"mediaType":"application/vnd.devcontainers","digest":"%s","size":2},"layers":[{"mediaType":"application/vnd.devcontainers.layer.v1+tar","digest":"%s","size":%d}],"annotations":{"dev.containers.metadata":%s}}`, digest([]byte("{}")), digest(layer), len(layer), annotation)
		ref := oci.Reference{Registry: host, Repository: "example/collection/" + feature.id}
		if _, err := client.PushArtifact(context.Background(), ref, []byte(manifest), [][]byte{[]byte("{}"), layer}, strings.Split(feature.tags, ",")); err != nil {
			t.Fatal(err)
		}
		names = append(names, digest([]byte(manifest)), "sha256:<"+feature.id+" manifest>")
	}
	return func(text string) string {
		return strings.NewReplacer(names...).Replace(normalizeReport(host, text))
	}
}

func TestInfo(t *testing.T) {
	host := startRegistry(t)
	normalize := published(t, host)
	for _, mode := range []string{"manifest", "tags", "dependencies", "verbose"} {
		for _, format := range []string{"text", "json"} {
			name := "info-" + mode + "-" + format
			t.Run(name, func(t *testing.T) {
				stdout, _, code := run(t, t.TempDir(), "features", "info", mode, host+"/example/collection/scene", "--output-format", format)
				golden(t, name, fmt.Sprintf("exit %d\n%s", code, normalize(stdout)))
			})
		}
	}
	for name, feature := range map[string]string{
		"info-missing": host + "/example/collection/missing",
		"info-invalid": "not a reference",
	} {
		t.Run(name, func(t *testing.T) {
			stdout, _, code := run(t, t.TempDir(), "features", "info", "manifest", feature)
			golden(t, name, fmt.Sprintf("exit %d\n%s", code, normalize(stdout)))
		})
	}
}

func TestResolveDependencies(t *testing.T) {
	host := startRegistry(t)
	normalize := published(t, host)
	for name, config := range map[string]string{
		"resolve-dependencies": `{
			"image": "debian:12",
			// Declaration order differs from installation order.
			"features": {"` + host + `/example/collection/scene:0.1.0": {}, "./greet": {"greeting": "hello"}, "` + host + `/example/collection/color:1": "red"},
			"overrideFeatureInstallOrder": ["./greet"]
		}`,
		"resolve-dependencies-none": `{"image": "debian:12"}`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := collection(t)
			greet := filepath.Join(dir, "src", "greet", "devcontainer-feature.json")
			metadata, err := os.ReadFile(greet)
			if err != nil {
				t.Fatal(err)
			}
			metadata = bytes.ReplaceAll(metadata, []byte("ghcr.io/"), []byte(host+"/"))
			if err := errors.Join(
				os.WriteFile(greet, metadata, 0o644),
				os.Rename(filepath.Join(dir, "src"), filepath.Join(dir, ".devcontainer")),
				os.WriteFile(filepath.Join(dir, ".devcontainer", "devcontainer.json"), []byte(config), 0o644),
			); err != nil {
				t.Fatal(err)
			}
			stdout, _, code := run(t, dir, "features", "resolve-dependencies", "--workspace-folder", dir)
			golden(t, name, fmt.Sprintf("exit %d\n%s", code, strings.ReplaceAll(normalize(stdout), dir, "<workspace>")))
		})
	}
}

func TestGenerateDocs(t *testing.T) {
	dir := collection(t)
	_, _, code := run(t, dir, "features", "generate-docs", "-p", "src", "-r", "registry.example", "-n", "example/collection", "--github-owner", "example", "--github-repo", "collection")
	var got strings.Builder
	fmt.Fprintf(&got, "exit %d\n", code)
	for _, name := range []string{"color", "greet", "not-a-feature", ".hidden"} {
		data, err := os.ReadFile(filepath.Join(dir, "src", name, "README.md"))
		if err != nil {
			data = []byte("none")
		}
		fmt.Fprintf(&got, "== %s\n%s\n", name, data)
	}
	golden(t, "generate-docs", got.String())
}

func digest(data []byte) string { return fmt.Sprintf("sha256:%x", sha256.Sum256(data)) }

// upstreamPackage is the CLI version of the pinned reference/cli submodule.
func upstreamPackage(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(goldenDir, "../../../../../reference/cli/package.json"))
	if err != nil {
		t.Fatalf("%v; run task reference:init", err)
	}
	var pkg struct{ Name, Version string }
	if err := json.Unmarshal(data, &pkg); err != nil {
		t.Fatal(err)
	}
	return pkg.Name + "@" + pkg.Version
}

// The short hashes in a Mermaid graph cover the registry address, whose port
// changes with each run. Each is numbered by its first use.
var graphHash = regexp.MustCompile(`(?m)\b[0-9a-f]{6}\[`)

func normalizeReport(host, text string) string {
	seen := map[string]string{}
	text = graphHash.ReplaceAllStringFunc(text, func(hash string) string {
		if seen[hash] == "" {
			seen[hash] = fmt.Sprintf("node%d[", len(seen)+1)
		}
		return seen[hash]
	})
	return strings.ReplaceAll(text, host, "localhost:<port>")
}
