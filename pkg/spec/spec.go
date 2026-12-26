// relationships:
//   references: [metadata]

package spec

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// DevContainer is a partial model of the devcontainer.json schema. It covers
// the fields needed to drive an image build: base image, build
// context, features, lifecycle hooks, user, and customizations relevant to
// the VS Code remote experience.
//
// The full spec is much larger; unknown fields are preserved through Raw so
// callers can pass data through to downstream tooling untouched.
type DevContainer struct {
	// WaitFor names the lifecycle hook to wait for when --skip-non-blocking-commands is set (default: updateContentCommand).
	WaitFor string `json:"waitFor,omitempty"`
	// UserEnvProbe sets the shell mode used to probe the container user's environment (none, interactiveShell, loginShell, or loginInteractiveShell).
	UserEnvProbe string `json:"userEnvProbe,omitempty"`
	// PortsAttributes defines per-port metadata attributes keyed by port or port range.
	PortsAttributes map[string]any `json:"portsAttributes,omitempty"`
	// OtherPortsAttributes defines fallback metadata attributes for ports not listed in portsAttributes.
	OtherPortsAttributes map[string]any `json:"otherPortsAttributes,omitempty"`
	// HostRequirements declares minimum CPU, memory, storage, and GPU requirements for the host.
	HostRequirements map[string]any `json:"hostRequirements,omitempty"`
	// Name is a human-readable name for the dev container configuration.
	Name string `json:"name,omitempty"`
	// Image selects a prebuilt container image for single-container mode.
	Image string `json:"image,omitempty"`
	// Dockerfile is the top-level legacy path to a Dockerfile relative to devcontainer.json.
	Dockerfile string `json:"dockerFile,omitempty"`
	// Context is the top-level legacy build context path relative to devcontainer.json.
	Context string `json:"context,omitempty"`
	// Build configures a Dockerfile build for single-container mode.
	Build *Build `json:"build,omitempty"`
	// DockerComposeFile selects one or more Docker Compose files relative to devcontainer.json, or an empty array for workspace discovery.
	DockerComposeFile StringOrSlice `json:"dockerComposeFile,omitzero"`
	// Service selects the primary Docker Compose service that runs dev container lifecycle commands.
	Service string `json:"service,omitempty"`
	// RunServices limits which Docker Compose services start in addition to the primary service and its dependencies.
	RunServices []string `json:"runServices,omitempty"`
	// ShutdownAction records the intended shutdown behavior (none, stopContainer in single-container mode, or stopCompose in Compose mode).
	ShutdownAction string `json:"shutdownAction,omitempty"`
	// OverrideCommand overrides the image or service command with a keepalive loop (defaults to true in single-container mode and false in Compose mode).
	OverrideCommand *bool `json:"overrideCommand,omitempty"`
	// Features maps OCI references or local paths to Dev Container Feature option objects, installed as separate cached build steps.
	Features OrderedMap `json:"features,omitempty"`
	// OverrideFeature prioritizes specific Feature identifiers ahead of the default dependency installation order.
	OverrideFeature []string `json:"overrideFeatureInstallOrder,omitempty"`
	// RemoteUser selects the container user for lifecycle commands and dcbuild exec (defaults to the container user).
	RemoteUser string `json:"remoteUser,omitempty"`
	// ContainerUser selects the container user for PID 1 and Feature entrypoints (defaults to Compose user, image USER, or root).
	ContainerUser string `json:"containerUser,omitempty"`
	// UpdateRemoteEnv sets environment variables for lifecycle commands and dcbuild exec (values must be strings or null).
	UpdateRemoteEnv map[string]any `json:"remoteEnv,omitempty"`
	// ContainerEnv sets environment variables on the container itself (values must be strings).
	ContainerEnv map[string]any `json:"containerEnv,omitempty"`
	// WorkspaceFolder sets the working directory inside the container for lifecycle commands and dcbuild exec (defaults to /workspaces/<name> in single-container mode or / in Compose mode).
	WorkspaceFolder string `json:"workspaceFolder,omitempty"`
	// WorkspaceMount overrides the default workspace bind mount in single-container mode; an explicitly empty string disables the default mount.
	WorkspaceMount string `json:"workspaceMount,omitempty"`
	// Mounts adds extra bind, volume, or tmpfs mounts as Docker CSV strings or upstream mount objects with type, source, and target.
	Mounts []any `json:"mounts,omitempty"`
	// ForwardPorts lists ports intended for editor port forwarding (not published by dcbuild, matching upstream).
	ForwardPorts []any `json:"forwardPorts,omitempty"`
	// AppPort publishes ports from the container; numeric values bind to 127.0.0.1 and strings use Docker publish syntax.
	AppPort any `json:"appPort,omitempty"`
	// UpdateRemoteUserUID controls whether dcbuild up remaps a non-root remoteUser's UID and GID to match the local host user.
	UpdateRemoteUserUID *bool `json:"updateRemoteUserUID,omitempty"`
	// Initialize runs on the host in the local workspace folder on every dcbuild up before image build or container startup.
	Initialize Command `json:"initializeCommand,omitempty"`
	// OnCreate runs in the container once on initial container creation.
	OnCreate Command `json:"onCreateCommand,omitempty"`
	// UpdateContent runs in the container after onCreateCommand and reruns under dcbuild up --prebuild.
	UpdateContent Command `json:"updateContentCommand,omitempty"`
	// PostCreate runs in the container once after updateContentCommand and before dotfiles installation.
	PostCreate Command `json:"postCreateCommand,omitempty"`
	// PostStart runs in the container after each container start, including the first.
	PostStart Command `json:"postStartCommand,omitempty"`
	// PostAttach runs in the container on each attach unless --skip-post-attach is set.
	PostAttach Command `json:"postAttachCommand,omitempty"`
	// Init runs an init process inside the container when true.
	Init *bool `json:"init,omitempty"`
	// Privileged starts the container in privileged mode when true.
	Privileged *bool `json:"privileged,omitempty"`
	// CapAdd adds Linux kernel capabilities to the container.
	CapAdd []string `json:"capAdd,omitempty"`
	// SecurityOpt sets container security options such as seccomp or apparmor profiles.
	SecurityOpt []string `json:"securityOpt,omitempty"`
	// RunArgs passes Docker run flags that dcbuild translates to Docker Engine API or Kubernetes Pod settings.
	RunArgs []string `json:"runArgs,omitempty"`
	// Customizations stores tool-specific metadata preserved in devcontainer.metadata and merged configuration results.
	Customizations map[string]any `json:"customizations,omitempty"`

	// Path is the on-disk location the spec was loaded from. Not part of
	// the JSON document itself.
	Path string `json:"-"`
	// Raw retains the original (jsonc-stripped) bytes for round-trip needs.
	Raw json.RawMessage `json:"-"`
}

// DeclaresWorkspaceMount reports whether workspaceMount is configured, including
// an explicitly empty value that disables the default workspace mount. Specs
// constructed in Go can set WorkspaceMount or retain the key in Raw.
func (dc *DevContainer) DeclaresWorkspaceMount() bool {
	if dc.WorkspaceMount != "" {
		return true
	}
	var keys map[string]json.RawMessage
	if json.Unmarshal(dc.Raw, &keys) != nil {
		return false
	}
	_, ok := keys["workspaceMount"]
	return ok
}

// Build models the inline build object inside devcontainer.json.
type Build struct {
	// Dockerfile is the path to the Dockerfile relative to devcontainer.json.
	Dockerfile string `json:"dockerfile,omitempty"`
	// Context is the build context directory relative to devcontainer.json (defaults to the Dockerfile's directory).
	Context string `json:"context,omitempty"`
	// Args supplies Dockerfile ARG key-value pairs for the build.
	Args map[string]string `json:"args,omitempty"`
	// Target selects a named stage from a multi-stage Dockerfile.
	Target string `json:"target,omitempty"`
	// CacheFrom supplies one or more BuildKit cache import specifications or image references.
	CacheFrom StringOrSlice `json:"cacheFrom,omitempty"`
	// Options passes supported Docker build flags to native BuildKit controls.
	Options []string `json:"options,omitempty"`
}

// Command models the three forms a devcontainer lifecycle command can
// take in devcontainer.json:
//
//   - String form ("npm install") — runs in a shell.
//   - Array form (["npm", "install"]) — exec'd directly without a shell.
//   - Object form ({"server": "npm start", "watch": ["npm", "watch"]})
//     — multiple named commands run in parallel, each interpreted as
//     string or array per the same rules.
//
// Exactly zero or one of Shell, Args, Parallel will be non-empty for a
// well-formed value.
type Command struct {
	Shell    string             // string form
	Args     []string           // array form
	Parallel map[string]Command // object form; each value is itself a Command
}

// IsZero reports whether c carries no command at all.
func (c Command) IsZero() bool {
	return c.Shell == "" && len(c.Args) == 0 && len(c.Parallel) == 0
}

// MarshalJSON preserves the string, argv, or parallel-object command form.
func (c Command) MarshalJSON() ([]byte, error) {
	if c.Shell != "" {
		return json.Marshal(c.Shell)
	}
	if c.Args != nil {
		return json.Marshal(c.Args)
	}
	if c.Parallel != nil {
		return json.Marshal(c.Parallel)
	}
	return []byte("null"), nil
}

// UnmarshalJSON accepts string / []string / object-of-(string|[]string).
func (c *Command) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		return nil
	}
	switch data[0] {
	case '"':
		return json.Unmarshal(data, &c.Shell)
	case '[':
		return json.Unmarshal(data, &c.Args)
	case '{':
		var m map[string]json.RawMessage
		if err := json.Unmarshal(data, &m); err != nil {
			return err
		}
		c.Parallel = make(map[string]Command, len(m))
		for k, raw := range m {
			if len(raw) > 0 && raw[0] == '{' {
				return fmt.Errorf("parallel command %q must be a string or string array", k)
			}
			var sub Command
			if err := sub.UnmarshalJSON(raw); err != nil {
				return fmt.Errorf("parallel command %q: %w", k, err)
			}
			c.Parallel[k] = sub
		}
		return nil
	}
	return fmt.Errorf("unsupported Command value: %s", string(data))
}

// StringOrSlice accepts either a single string or a list of strings, which
// the devcontainer spec allows for dockerComposeFile and build.cacheFrom.
type StringOrSlice []string

// UnmarshalJSON decodes either a JSON string or a JSON array of strings into s.
func (s *StringOrSlice) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		return nil
	}
	if data[0] == '"' {
		var v string
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*s = []string{v}
		return nil
	}
	if data[0] == '[' {
		var v []string
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*s = v
		return nil
	}
	return fmt.Errorf("unsupported StringOrSlice value: %s", string(data))
}

// OrderedMap preserves insertion order while still decoding JSON object
// payloads. It's used for `features`, where install order can matter.
type OrderedMap struct {
	// Keys preserves the decoded JSON object keys in insertion order.
	Keys []string
	// Values maps each key to its raw JSON payload.
	Values map[string]json.RawMessage
}

// UnmarshalJSON decodes a JSON object while recording key insertion order.
func (m *OrderedMap) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		return nil
	}
	dec := json.NewDecoder(bytesReader(data))
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return fmt.Errorf("expected object, got %v", tok)
	}
	m.Values = map[string]json.RawMessage{}
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := keyTok.(string)
		if !ok {
			return fmt.Errorf("non-string object key %v", keyTok)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return err
		}
		m.Keys = append(m.Keys, key)
		m.Values[key] = raw
	}
	return nil
}

// Len returns the number of entries in m.
func (m OrderedMap) Len() int { return len(m.Keys) }

// Load reads and parses a devcontainer.json file (with JSONC support).
func Load(path string) (*DevContainer, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	// Raw holds the migrated document, which upstream reports as the configuration.
	stripped, _, err := MigrateLegacyVSCode(StripJSONC(data), true)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	var dc DevContainer
	if err := json.Unmarshal(stripped, &dc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	dc.Path = path
	dc.Raw = stripped
	if err := dc.Validate(); err != nil {
		return nil, fmt.Errorf("validate %s: %w", path, err)
	}
	return &dc, nil
}

// Mode reports which container model the spec describes.
type Mode int

const (
	// ModeSingle is the single-container model: image / build / dockerFile.
	ModeSingle Mode = iota
	// ModeCompose is the docker-compose model: dockerComposeFile + service.
	ModeCompose
)

// String returns the human-readable name for m.
func (m Mode) String() string {
	switch m {
	case ModeSingle:
		return "single"
	case ModeCompose:
		return "compose"
	}
	return "unknown"
}

// Allowed shutdownAction values per the devcontainer spec. "none" is valid
// in both modes; "stopContainer" only in single-container mode;
// "stopCompose" only in compose mode.
const (
	ShutdownNone          = "none"
	ShutdownStopContainer = "stopContainer"
	ShutdownStopCompose   = "stopCompose"
)

// Mode returns the container model the spec describes. Only valid after
// Validate has succeeded; otherwise the result is whichever mode the
// compose discriminator fields suggest.
func (d *DevContainer) Mode() Mode {
	if d.DockerComposeFile != nil || d.Service != "" {
		return ModeCompose
	}
	return ModeSingle
}

// Validate checks environment values, mount objects and source discriminators.
// Common-only configurations are valid for reading. Compose and single-container
// sources cannot mix. Validate is invoked from Load
// so callers using Load never see a malformed spec; tests and other
// in-memory construction paths can call it directly.
func (d *DevContainer) Validate() error {
	if err := d.ValidateEnvironment(); err != nil {
		return err
	}
	if err := d.ValidateMounts(); err != nil {
		return err
	}
	hasCompose := d.DockerComposeFile != nil || d.Service != ""
	hasSingle := d.Image != "" || d.Dockerfile != "" || d.Build != nil

	if hasCompose && hasSingle {
		return fmt.Errorf("spec mixes compose fields (dockerComposeFile/service) with single-container fields (image/build/dockerFile); choose one")
	}
	if hasCompose {
		if d.DockerComposeFile == nil {
			return fmt.Errorf("service is set but dockerComposeFile is missing")
		}
		if d.Service == "" {
			return fmt.Errorf("dockerComposeFile is set but service is missing")
		}
	}

	switch d.ShutdownAction {
	case "", ShutdownNone:
	case ShutdownStopContainer:
		if hasCompose {
			return fmt.Errorf("shutdownAction %q is not valid in compose mode", d.ShutdownAction)
		}
	case ShutdownStopCompose:
		if !hasCompose {
			return fmt.Errorf("shutdownAction %q is only valid in compose mode", d.ShutdownAction)
		}
	default:
		return fmt.Errorf("unknown shutdownAction %q (want none, stopContainer, or stopCompose)", d.ShutdownAction)
	}

	return nil
}

// ComposeFiles returns the docker-compose file paths declared by the spec,
// resolved relative to the devcontainer.json directory. Returns nil when
// the spec is not in compose mode.
func (d *DevContainer) ComposeFiles() []string {
	if len(d.DockerComposeFile) == 0 {
		return nil
	}
	specDir := filepath.Dir(d.Path)
	out := make([]string, 0, len(d.DockerComposeFile))
	for _, p := range d.DockerComposeFile {
		if filepath.IsAbs(p) {
			out = append(out, filepath.Clean(p))
			continue
		}
		out = append(out, filepath.Clean(filepath.Join(specDir, p)))
	}
	return out
}

// LoadFromWorkspace finds and loads the conventional devcontainer.json from
// a workspace directory. It checks .devcontainer/devcontainer.json first,
// then .devcontainer.json.
func LoadFromWorkspace(workspace string) (*DevContainer, error) {
	candidates := []string{
		filepath.Join(workspace, ".devcontainer", "devcontainer.json"),
		filepath.Join(workspace, ".devcontainer.json"),
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return Load(p)
		}
	}
	return nil, fmt.Errorf("no devcontainer.json found in %s (looked for %v)", workspace, candidates)
}

// BuildContextDir resolves the build context directory relative to the
// devcontainer.json location. Without a context it is the Dockerfile's
// directory, as in upstream. If the spec uses an `image`, the empty string
// is returned with no error.
func (d *DevContainer) BuildContextDir() (string, error) {
	switch {
	case d.Dockerfile != "" && d.Context != "":
		return resolveFromSpecDir(d.Path, d.Context), nil
	case d.Dockerfile == "" && d.Build != nil && d.Build.Context != "":
		return resolveFromSpecDir(d.Path, d.Build.Context), nil
	case d.DockerfilePath() != "":
		return filepath.Dir(d.DockerfileFile()), nil
	case d.Image != "":
		return "", nil
	}
	return "", fmt.Errorf("spec has no image, build, or dockerFile field")
}

// DockerfilePath returns the Dockerfile path indicated by the spec, if any.
func (d *DevContainer) DockerfilePath() string {
	if d.Build != nil && d.Build.Dockerfile != "" {
		return d.Build.Dockerfile
	}
	return d.Dockerfile
}

// DockerfileFile resolves DockerfilePath relative to the devcontainer.json
// location, independent of the build context. It is empty when the spec
// names no Dockerfile.
func (d *DevContainer) DockerfileFile() string {
	if df := d.DockerfilePath(); df != "" {
		return resolveFromSpecDir(d.Path, df)
	}
	return ""
}

func resolveFromSpecDir(specPath, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(filepath.Dir(specPath), p)
}

// BaseImage returns the directly-specified image, if any.
func (d *DevContainer) BaseImage() string { return d.Image }
