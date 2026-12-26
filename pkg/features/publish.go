// relationships:
//
//	references: [package, outdated, info, ../oci/push, ../../reference/cli/src/spec-node/featuresCLI/publish]
package features

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/wyrd-company/devcontainer-builder/pkg/oci"
)

const (
	mediaTypeConfig          = "application/vnd.devcontainers"
	mediaTypeFeatureLayer    = "application/vnd.devcontainers.layer.v1+tar"
	mediaTypeCollectionLayer = "application/vnd.devcontainers.collection.layer.v1+json"
	mediaTypeManifest        = "application/vnd.oci.image.manifest.v1+json"
	collectionFileName       = "devcontainer-collection.json"
)

// PublishOptions selects local Feature sources and the OCI repository prefix
// they are published to: <registry>/<namespace>/<feature id>.
type PublishOptions struct {
	// Target is a Feature folder or a folder of Features. Empty means the
	// current folder.
	Target string
	// Registry defaults to ghcr.io.
	Registry string
	// Namespace is the repository prefix below the registry. Required.
	Namespace string
	// Logger receives progress; a "warning: " prefix marks a skipped version.
	Logger func(format string, args ...any)
}

// PublishedFeature reports one Feature. It is the zero value when the version
// was already in the registry and nothing was pushed.
type PublishedFeature struct {
	// PublishedTags lists the tags that now name the version.
	PublishedTags []string `json:"publishedTags,omitempty"`
	// Digest is the digest of the pushed manifest.
	Digest string `json:"digest,omitempty"`
	// Version is the version in the Feature's metadata.
	Version string `json:"version,omitempty"`
	// PublishedLegacyIDs lists the legacy IDs that the version was also
	// published under.
	PublishedLegacyIDs []string `json:"publishedLegacyIds,omitempty"`
}

// PublishResult maps Feature IDs to their outcome, in packaging order.
type PublishResult struct {
	// Features holds the outcome of each Feature by ID.
	Features map[string]PublishedFeature
	// Order lists the Feature IDs in packaging order.
	Order []string
}

// MarshalJSON writes the upstream object keyed by Feature ID.
func (r PublishResult) MarshalJSON() ([]byte, error) {
	fields := make([]infoField, 0, len(r.Order))
	for _, id := range r.Order {
		fields = append(fields, infoField{id, infoJSON(r.Features[id])})
	}
	return infoNormalize(infoObject(fields...)), nil
}

// Publish packages the target's Features and pushes each version that the
// registry does not have, with its major, minor and latest tags when it is the
// newest version of that range. It then replaces the collection metadata at
// <registry>/<namespace>:latest. Sources and existing versions are unchanged.
// An error can leave earlier Features published. A nil client uses the Docker
// client configuration's registry credentials.
func Publish(ctx context.Context, client *oci.Client, opts PublishOptions) (PublishResult, error) {
	result := PublishResult{Features: map[string]PublishedFeature{}}
	if opts.Registry == "" {
		opts.Registry = "ghcr.io"
	}
	if opts.Logger == nil {
		opts.Logger = func(string, ...any) {}
	}
	if client == nil {
		client = oci.NewClient()
	}
	dir, err := os.MkdirTemp("", "dcbuild-publish-")
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(dir)
	output := filepath.Join(dir, "output")
	collection, err := Package(ctx, PackageOptions{Target: opts.Target, OutputDir: output})
	if err != nil {
		return result, err
	}

	for _, raw := range collection.Features {
		var meta struct {
			ID        string   `json:"id"`
			Version   string   `json:"version"`
			LegacyIDs []string `json:"legacyIds"`
		}
		if err := json.Unmarshal(raw, &meta); err != nil {
			return result, fmt.Errorf("Feature metadata: %w", err)
		}
		archive := filepath.Join(output, "devcontainer-feature-"+meta.ID+".tgz")
		data, err := os.ReadFile(archive)
		if err != nil {
			return result, fmt.Errorf("Feature %q has no archive of that name: its folder and its id must match: %w", meta.ID, err)
		}
		push := func(id string) (PublishedFeature, error) {
			ref, err := publishReference(opts, id)
			if err != nil {
				return PublishedFeature{}, err
			}
			return publishFeature(ctx, client, opts, ref, meta.Version, raw, data, filepath.Base(archive))
		}
		published, err := push(meta.ID)
		if err != nil {
			return result, err
		}
		if len(published.PublishedTags) > 0 {
			for _, legacy := range meta.LegacyIDs {
				alias, err := push(legacy)
				if err != nil {
					return result, err
				}
				if len(alias.PublishedTags) > 0 {
					published.PublishedLegacyIDs = append(published.PublishedLegacyIDs, legacy)
				}
			}
		}
		if _, repeated := result.Features[meta.ID]; !repeated {
			result.Order = append(result.Order, meta.ID)
		}
		result.Features[meta.ID] = published
	}
	return result, publishCollection(ctx, client, opts, filepath.Join(output, collectionFileName))
}

func publishReference(opts PublishOptions, id string) (oci.Reference, error) {
	resource := opts.Registry + "/" + opts.Namespace + "/" + id
	ref, ok := versionReference(resource)
	if !ok {
		return oci.Reference{}, fmt.Errorf("could not parse the Feature identifier %q", resource)
	}
	return ref, nil
}

func publishFeature(ctx context.Context, client *oci.Client, opts PublishOptions, ref oci.Reference, version string, meta json.RawMessage, archive []byte, title string) (PublishedFeature, error) {
	name := ref.Registry + "/" + ref.Repository
	existing, err := client.PublishedTagsContext(ctx, ref)
	if err != nil {
		return PublishedFeature{}, fmt.Errorf("listing the published versions of %s: %w", name, err)
	}
	tags, err := semanticTags(version, existing)
	if err != nil {
		return PublishedFeature{}, err
	}
	if tags == nil {
		opts.Logger("warning: %s version %s already exists; skipping", name, version)
		return PublishedFeature{}, nil
	}
	annotations := []infoField{{"dev.containers.metadata", infoJSON(string(infoNormalize(meta)))}}
	if ref.Registry == "ghcr.io" {
		annotations = append(annotations, infoField{"com.github.package.type", infoJSON("devcontainer_feature")})
	}
	opts.Logger("publishing %s with tags %s", name, strings.Join(tags, ", "))
	digest, err := pushCollectionArtifact(ctx, client, ref, mediaTypeFeatureLayer, title, archive, annotations, tags)
	if err != nil {
		return PublishedFeature{}, err
	}
	return PublishedFeature{PublishedTags: tags, Digest: digest, Version: version}, nil
}

func publishCollection(ctx context.Context, client *oci.Client, opts PublishOptions, path string) error {
	registry, namespace := strings.ToLower(opts.Registry), strings.ToLower(opts.Namespace)
	if !featurePath.MatchString(namespace) {
		return fmt.Errorf("could not parse the collection identifier %q", registry+"/"+namespace)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var annotations []infoField
	if registry == "ghcr.io" {
		annotations = []infoField{{"com.github.package.type", infoJSON("devcontainer_collection")}}
	}
	ref := oci.Reference{Registry: registry, Repository: namespace}
	opts.Logger("publishing collection metadata to %s/%s:latest", registry, namespace)
	_, err = pushCollectionArtifact(ctx, client, ref, mediaTypeCollectionLayer, collectionFileName, data, annotations, []string{"latest"})
	return err
}

// pushCollectionArtifact pushes one layer in upstream's manifest form. The
// field order is part of the artifact's digest.
func pushCollectionArtifact(ctx context.Context, client *oci.Client, ref oci.Reference, mediaType, title string, layer []byte, annotations []infoField, tags []string) (string, error) {
	config := []byte("{}")
	fields := []infoField{
		{"schemaVersion", infoJSON(2)},
		{"mediaType", infoJSON(mediaTypeManifest)},
		{"config", infoObject(infoField{"mediaType", infoJSON(mediaTypeConfig)}, infoField{"digest", infoJSON(sha256Digest(config))}, infoField{"size", infoJSON(len(config))})},
		{"layers", infoJSON([]json.RawMessage{infoObject(
			infoField{"mediaType", infoJSON(mediaType)},
			infoField{"digest", infoJSON(sha256Digest(layer))},
			infoField{"size", infoJSON(len(layer))},
			infoField{"annotations", infoObject(infoField{"org.opencontainers.image.title", infoJSON(title)})},
		)})},
	}
	if len(annotations) > 0 {
		fields = append(fields, infoField{"annotations", infoObject(annotations...)})
	}
	return client.PushArtifact(ctx, ref, infoObject(fields...), [][]byte{config, layer}, tags)
}

// semanticTags lists the tags of a new version: the major and minor ranges and
// latest move to it only when it is newer than their published versions. It
// returns nil when the version itself is already published.
func semanticTags(version string, published []string) ([]string, error) {
	for _, tag := range published {
		if tag == version {
			return nil, nil
		}
	}
	parsed, err := strictVersion(version)
	if err != nil {
		return nil, fmt.Errorf("version %q is not a valid semantic version", version)
	}
	newest := func(inRange func(*semver.Version) bool) bool {
		for _, tag := range published {
			// Ranges exclude prereleases, as node-semver does.
			other, err := strictVersion(tag)
			if err == nil && other.Prerelease() == "" && inRange(other) && compareReportVersions(parsed, other) <= 0 {
				return false
			}
		}
		return true
	}
	var tags []string
	if newest(func(v *semver.Version) bool { return v.Major() == parsed.Major() }) {
		tags = append(tags, fmt.Sprint(parsed.Major()))
	}
	if newest(func(v *semver.Version) bool { return v.Major() == parsed.Major() && v.Minor() == parsed.Minor() }) {
		tags = append(tags, fmt.Sprintf("%d.%d", parsed.Major(), parsed.Minor()))
	}
	tags = append(tags, version)
	if newest(func(*semver.Version) bool { return true }) {
		tags = append(tags, "latest")
	}
	return tags, nil
}

func sha256Digest(data []byte) string { return fmt.Sprintf("sha256:%x", sha256.Sum256(data)) }
