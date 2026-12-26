// relationships:
//   references: [spec, metadata]

// Package features resolves and stages devcontainer features so they can be
// copied into a build context and executed during image build.
//
// A feature is a small artifact (typically published as an OCI image) that
// contributes an install script plus metadata describing dependencies, the
// installation order, and any options. See
// https://containers.dev/implementors/features/ for the spec.
//
// This package implements just enough of the spec to:
//
//   - Resolve features from OCI references like
//     ghcr.io/devcontainers/features/node:1.
//   - Resolve features from local filesystem paths (./local-feature) or
//     git tarballs delivered as direct file paths.
//   - Resolve features from direct HTTPS archives.
//   - Extract them into a staging directory.
//   - Determine installation order, honoring `installsAfter` and
//     `overrideFeatureInstallOrder`.
package features

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/wyrd-company/devcontainer-builder/pkg/oci"
	"github.com/wyrd-company/devcontainer-builder/pkg/spec"
)

// Metadata is the parsed devcontainer-feature.json bundled inside each
// feature artifact.
type Metadata struct {
	// Customizations holds tool-specific configuration metadata contributed by the feature.
	Customizations map[string]any `json:"customizations,omitempty"`
	// ID is the feature identifier.
	ID string `json:"id"`
	// Version is the semantic version string of the feature.
	Version string `json:"version"`
	// Name is the human-readable display name of the feature.
	Name string `json:"name,omitempty"`
	// Description summarizes what the feature provides.
	Description string `json:"description,omitempty"`
	// DocumentationURL points to external documentation for the feature.
	DocumentationURL string `json:"documentationURL,omitempty"`
	// Options defines the configurable options accepted by the feature.
	Options map[string]Option `json:"options,omitempty"`
	// ContainerEnv sets environment variables injected into the container and install environment.
	ContainerEnv map[string]string `json:"containerEnv,omitempty"`
	// Mounts declares container mount specifications contributed by the feature.
	Mounts []any `json:"mounts,omitempty"`
	// Init requests running an init process inside the container.
	Init *bool `json:"init,omitempty"`
	// Privileged requests running the container in privileged mode.
	Privileged *bool `json:"privileged,omitempty"`
	// CapAdd lists Linux capabilities requested by the feature.
	CapAdd []string `json:"capAdd,omitempty"`
	// SecurityOpt lists container security options requested by the feature.
	SecurityOpt []string `json:"securityOpt,omitempty"`
	// Entrypoint specifies a container entrypoint script contributed by the feature.
	Entrypoint string `json:"entrypoint,omitempty"`
	// InstallsAfter lists feature IDs that should be installed before this feature.
	InstallsAfter []string `json:"installsAfter,omitempty"`
	// CurrentID is the canonical identifier replacing legacy IDs when specified.
	CurrentID string `json:"currentId,omitempty"`
	// DependsOn maps prerequisite feature references to option values that must be installed first.
	DependsOn spec.OrderedMap `json:"dependsOn,omitempty"`
	// LegacyIDs lists older identifiers that also refer to this feature.
	LegacyIDs []string `json:"legacyIds,omitempty"`
	// Deprecated indicates whether the feature is deprecated.
	Deprecated bool `json:"deprecated,omitempty"`
	// OnCreateCommand runs during container creation.
	OnCreateCommand spec.Command `json:"onCreateCommand,omitempty"`
	// UpdateContent runs when updating workspace content in the container.
	UpdateContent spec.Command `json:"updateContentCommand,omitempty"`
	// PostCreateCommand runs after container creation completes.
	PostCreateCommand spec.Command `json:"postCreateCommand,omitempty"`
	// PostStartCommand runs each time the container starts.
	PostStartCommand spec.Command `json:"postStartCommand,omitempty"`
	// PostAttachCommand runs when a client attaches to the container.
	PostAttachCommand spec.Command `json:"postAttachCommand,omitempty"`

	// containerEnvOrder is the declaration order of the ContainerEnv keys,
	// which a JSON object decoded into a map does not keep.
	containerEnvOrder []string
}

// Option models a single configurable feature option.
type Option struct {
	// Type is the expected option value type (such as "string" or "boolean").
	Type string `json:"type,omitempty"`
	// Default is the fallback option value used when none is configured.
	Default any `json:"default,omitempty"`
	// Description explains the purpose of the option.
	Description string `json:"description,omitempty"`
	// Enum lists the allowed string values declared by the Feature metadata (not enforced by dcbuild).
	Enum []string `json:"enum,omitempty"`
	// Proposals suggests recommended values for the option without restricting input.
	Proposals []string `json:"proposals,omitempty"`
}

// Resolved is a single feature ready for inclusion in a build.
type Resolved struct {
	// Source is the original spec key (e.g. ghcr.io/devcontainers/features/node:1).
	Source string
	// Reference is the parsed OCI reference, if Source was an OCI ref.
	Reference *oci.Reference
	// Manifest is the resolved OCI manifest used for configuration reporting.
	Manifest *oci.Manifest
	// Options as supplied in devcontainer.json (raw JSON values).
	Options map[string]any
	// Value is the original option value, including scalar shorthand.
	Value any
	// Metadata loaded from the feature's devcontainer-feature.json.
	Metadata Metadata
	// Dir is the on-disk directory containing the feature contents
	// (devcontainer-feature.json, install.sh, etc.).
	Dir string
	// SafeID is a path-safe identifier used to namespace the feature
	// inside the staging directory.
	SafeID string
	// Digest is the manifest digest of an OCI feature. Empty for local
	// features.
	Digest string
	// Tarball is the direct HTTPS archive URL. Digest hashes its archive bytes.
	Tarball string

	// localPath is the absolute source path of a local feature.
	localPath string
}

// Resolver pulls and stages features.
type Resolver struct {
	// upgradeWorkspace applies the pinned upgrade command local-source contract.
	upgradeWorkspace string
	// SkipAutoMapping leaves legacy shorthand identifiers unchanged.
	SkipAutoMapping bool
	// CacheDir, if non-empty, is used to cache pulled OCI artifacts
	// keyed by digest. Otherwise resolution always re-fetches.
	CacheDir string
	// OCI is the registry client used for OCI-based features.
	OCI *oci.Client
	// Logger receives progress messages. May be nil.
	Logger func(format string, args ...any)
}

// New constructs a Resolver with default configuration.
func New() *Resolver {
	return &Resolver{
		OCI: oci.NewClient(),
	}
}

func (r *Resolver) logf(format string, args ...any) {
	if r.Logger != nil {
		r.Logger(format, args...)
	}
}

// Resolve fetches all features from the given spec into stagingDir. Local
// feature references are resolved relative to localBaseDir when they are not
// absolute. The returned slice is in install order.
func (r *Resolver) Resolve(specFeatures spec.OrderedMap, override []string, stagingDir, localBaseDir string) ([]Resolved, error) {
	return r.ResolveWithLockfile(context.Background(), specFeatures, override, stagingDir, localBaseDir, nil)
}

// ResolveWithLockfile uses the supplied immutable snapshot for root features
// and transitive dependencies. A lock entry's integrity pins the original
// repository; its resolved URL is descriptive, never a redirect authority.
func (r *Resolver) ResolveWithLockfile(ctx context.Context, specFeatures spec.OrderedMap, override []string, stagingDir, localBaseDir string, lock *Lockfile) ([]Resolved, error) {
	if specFeatures.Len() == 0 {
		return nil, nil
	}
	specFeatures, err := r.upgradeDeprecatedFeatureOptions(specFeatures)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(stagingDir, 0o755); err != nil {
		return nil, err
	}

	type pending struct {
		source string
		raw    json.RawMessage
		parent *node
	}
	worklist := make([]pending, 0, specFeatures.Len())
	for _, source := range specFeatures.Keys {
		worklist = append(worklist, pending{source: source, raw: specFeatures.Values[source]})
	}

	// Resolve user features, then their dependsOn features recursively.
	// A feature equal to one already resolved (same feature and options)
	// is installed once and satisfies every dependency on it.
	var nodes []*node
	link := func(parent, n *node) {
		if parent != nil {
			parent.dependsOn = append(parent.dependsOn, n)
		}
	}
	for len(worklist) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		item := worklist[0]
		worklist = worklist[1:]
		options, optionsValue := decodeOptions(item.raw)

		if existing := findNode(nodes, func(n *node) bool {
			return n.res.Source == item.source && n.options == options
		}); existing != nil {
			link(item.parent, existing)
			continue
		}
		opts, scalar, err := parseOptions(item.raw)
		if err != nil {
			return nil, fmt.Errorf("feature %s: %w", item.source, err)
		}
		integrity := ""
		if lock != nil {
			integrity = lock.Features[item.source].Integrity
		}
		resolved, err := r.resolveOne(ctx, item.source, opts, options, stagingDir, localBaseDir, integrity)
		if err != nil {
			return nil, fmt.Errorf("feature %s: %w", item.source, err)
		}
		if _, ok := resolved.Metadata.Options["version"]; scalar && !ok {
			// Like upstream, a scalar sets "version" only when the
			// feature declares that option.
			resolved.Options = nil
		}
		resolved.Value = optionsValue
		n := &node{res: *resolved, options: options, optionsValue: optionsValue}
		if existing := findNode(nodes, n.equals); existing != nil {
			link(item.parent, existing)
			continue
		}
		nodes = append(nodes, n)
		link(item.parent, n)
		deps := n.res.Metadata.DependsOn
		for _, source := range deps.Keys {
			worklist = append(worklist, pending{source: source, raw: deps.Values[source], parent: n})
		}
	}

	aliases := map[string][]string{}
	lookup := func(id string) ([]string, error) {
		if a, ok := aliases[id]; ok {
			return a, nil
		}
		a, err := r.featureAliases(id, stagingDir)
		if err != nil {
			return nil, err
		}
		aliases[id] = a
		return a, nil
	}
	out, err := installOrder(nodes, override, localBaseDir, lookup)
	if err != nil {
		return nil, fmt.Errorf("feature install order: %w", err)
	}
	return out, nil
}

func findNode(nodes []*node, match func(*node) bool) *node {
	for _, n := range nodes {
		if match(n) {
			return n
		}
	}
	return nil
}

func (r *Resolver) resolveOne(ctx context.Context, source string, opts map[string]any, options, stagingDir, localBaseDir, integrity string) (*Resolved, error) {
	// The same feature may be installed more than once with different
	// options (via dependsOn), so the staging directory is keyed by both.
	safeID := safeIdent(source, options)
	dir := filepath.Join(stagingDir, safeID)

	if isLocalSource(source) {
		if r.upgradeWorkspace != "" {
			if err := validateUpgradeLocalSource(source, localBaseDir, r.upgradeWorkspace); err != nil {
				return nil, err
			}
		}
		abs, err := localSourcePath(source, localBaseDir)
		if err != nil {
			return nil, err
		}
		if err := copyTree(abs, dir); err != nil {
			return nil, err
		}
		meta, err := readMetadata(dir)
		if err != nil {
			return nil, err
		}
		return &Resolved{
			Source: source, Options: opts, Metadata: meta, Dir: dir, SafeID: safeID, localPath: abs,
		}, nil
	}
	if strings.HasPrefix(source, "https://") {
		return r.resolveTarball(ctx, source, opts, dir, safeID, integrity)
	}

	identifier := r.featureIdentifier(source)
	// Upstream rejects unmapped legacy shorthand before registry acquisition.
	if !strings.ContainsAny(identifier, `/\`) {
		return nil, fmt.Errorf("legacy feature %q is not supported; use a fully qualified reference or prepend ./ for a local feature", identifier)
	}
	ref, err := oci.ParseReference(identifier)
	if err != nil {
		return nil, fmt.Errorf("not a local path and not a valid OCI ref: %w", err)
	}
	pullRef := ref
	if integrity != "" {
		pullRef.Tag, pullRef.Digest = "", integrity
	}
	r.logf("pulling feature %s", pullRef)
	manifest, rawManifest, err := r.OCI.FetchManifest(pullRef)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(rawManifest)
	digest := "sha256:" + hex.EncodeToString(sum[:])
	if pullRef.Digest != "" && digest != pullRef.Digest {
		return nil, fmt.Errorf("feature manifest does not match its digest")
	}
	if len(manifest.Layers) == 0 {
		return nil, fmt.Errorf("feature manifest has no layers")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	for _, layer := range manifest.Layers {
		if err := r.fetchAndExtractLayer(ref, layer, dir); err != nil {
			return nil, err
		}
	}
	meta, err := readMetadata(dir)
	if err != nil {
		return nil, err
	}
	return &Resolved{
		Source: source, Reference: &ref, Manifest: manifest, Options: opts, Metadata: meta, Dir: dir, SafeID: safeID,
		Digest: digest,
	}, nil
}

func (r *Resolver) fetchAndExtractLayer(ref oci.Reference, layer oci.Descriptor, dir string) error {
	var buf bytes.Buffer
	if err := r.OCI.FetchBlob(ref, layer.Digest, &buf); err != nil {
		return err
	}
	return extractTarMaybeGz(buf.Bytes(), dir)
}

// aliases returns the feature's current id (currentId, else id)
// followed by its legacy ids.
func (m Metadata) aliases() []string {
	var out []string
	switch {
	case m.CurrentID != "":
		out = append(out, m.CurrentID)
	case m.ID != "":
		out = append(out, m.ID)
	}
	return append(out, m.LegacyIDs...)
}

// featureAliases reads the aliases of the OCI feature id references, from
// the manifest's dev.containers.metadata annotation when present, else
// from the feature's devcontainer-feature.json.
func (r *Resolver) featureAliases(id, stagingDir string) ([]string, error) {
	ref, err := oci.ParseReference(id)
	if err != nil {
		return nil, err
	}
	r.logf("reading feature metadata %s", ref)
	manifest, _, err := r.OCI.FetchManifest(ref)
	if err != nil {
		return nil, err
	}
	if annotation := manifest.Annotations["dev.containers.metadata"]; annotation != "" {
		var meta Metadata
		if err := json.Unmarshal(spec.StripJSONC([]byte(annotation)), &meta); err != nil {
			return nil, fmt.Errorf("parse dev.containers.metadata: %w", err)
		}
		return meta.aliases(), nil
	}
	dir, err := os.MkdirTemp(stagingDir, ".metadata-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	for _, layer := range manifest.Layers {
		if err := r.fetchAndExtractLayer(ref, layer, dir); err != nil {
			return nil, err
		}
	}
	meta, err := readMetadata(dir)
	if err != nil {
		return nil, err
	}
	return meta.aliases(), nil
}

func readMetadata(dir string) (Metadata, error) {
	path := filepath.Join(dir, "devcontainer-feature.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return Metadata{}, fmt.Errorf("read %s: %w", path, err)
	}
	stripped := spec.StripJSONC(data)
	data, _, err = spec.MigrateLegacyVSCode(stripped, false)
	if err != nil {
		return Metadata{}, fmt.Errorf("parse %s: %w", path, err)
	}
	var meta Metadata
	if err := json.Unmarshal(data, &meta); err != nil {
		return Metadata{}, fmt.Errorf("parse %s: %w", path, err)
	}
	// The legacy migration re-encodes the document through a map, so the
	// key order comes from the file as written.
	if meta.containerEnvOrder, err = containerEnvOrder(stripped); err != nil {
		return Metadata{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if meta.ID == "" {
		return Metadata{}, fmt.Errorf("%s: missing id", path)
	}
	return meta, nil
}

// isLocalSource returns true for spec sources that should be loaded from
// the local filesystem (./, ../, or /absolute paths).
func isLocalSource(s string) bool {
	if strings.HasPrefix(s, "./") || strings.HasPrefix(s, "../") || strings.HasPrefix(s, "/") {
		return true
	}
	if strings.HasPrefix(s, "file://") {
		return true
	}
	return false
}

func localSourcePath(source, baseDir string) (string, error) {
	var p string
	if strings.HasPrefix(source, "file://") {
		u, err := url.Parse(source)
		if err != nil {
			return "", fmt.Errorf("parse file URL: %w", err)
		}
		if u.Scheme != "file" {
			return "", fmt.Errorf("unsupported local feature URL scheme %q", u.Scheme)
		}
		if u.Host != "" && u.Host != "localhost" {
			return "", fmt.Errorf("file URL host %q is not supported", u.Host)
		}
		if u.Path == "" {
			return "", fmt.Errorf("file URL has no path")
		}
		p = u.Path
	} else {
		p = source
	}
	if !filepath.IsAbs(p) {
		if baseDir == "" {
			var err error
			baseDir, err = os.Getwd()
			if err != nil {
				return "", err
			}
		}
		p = filepath.Join(baseDir, p)
	}
	return filepath.Abs(p)
}
