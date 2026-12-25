// relationships:
//   references: [spec, features]

// Package metadata reads and writes the devcontainer.metadata image label and
// merges its ordered entries using the upstream devcontainers CLI rules.
package metadata

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wyrd-company/devcontainer-builder/pkg/features"
	"github.com/wyrd-company/devcontainer-builder/pkg/spec"
)

// Label is the interoperable image and container label name.
const Label = "devcontainer.metadata"

// Entry is one base-image, feature, or devcontainer.json contribution.
// Feature IDs identify the original user feature reference, not its short ID.
type Entry struct {
	// ID identifies the contributing feature reference or is empty for devcontainer.json.
	ID string `json:"id,omitempty"`
	// Init enables an init process inside the container when true.
	Init *bool `json:"init,omitempty"`
	// Privileged runs the container in privileged mode when true.
	Privileged *bool `json:"privileged,omitempty"`
	// CapAdd lists Linux capabilities to add to the container.
	CapAdd []string `json:"capAdd,omitempty"`
	// SecurityOpt lists container security options such as seccomp or apparmor profiles.
	SecurityOpt []string `json:"securityOpt,omitempty"`
	// Entrypoint names a script or command added by a feature to run at container startup.
	Entrypoint string `json:"entrypoint,omitempty"`
	// Mounts lists additional mounts contributed by the entry.
	Mounts []any `json:"mounts,omitempty"`
	// Customizations holds tool-specific configuration contributed by the entry.
	Customizations map[string]any `json:"customizations,omitempty"`
	// OnCreate is the entry's onCreateCommand lifecycle hook.
	OnCreate spec.Command `json:"onCreateCommand,omitzero"`
	// UpdateContent is the entry's updateContentCommand lifecycle hook.
	UpdateContent spec.Command `json:"updateContentCommand,omitzero"`
	// PostCreate is the entry's postCreateCommand lifecycle hook.
	PostCreate spec.Command `json:"postCreateCommand,omitzero"`
	// PostStart is the entry's postStartCommand lifecycle hook.
	PostStart spec.Command `json:"postStartCommand,omitzero"`
	// PostAttach is the entry's postAttachCommand lifecycle hook.
	PostAttach spec.Command `json:"postAttachCommand,omitzero"`
	// WaitFor names the lifecycle hook to wait for when skipping non-blocking commands.
	WaitFor string `json:"waitFor,omitempty"`
	// RemoteUser selects the user for lifecycle commands and container exec sessions.
	RemoteUser string `json:"remoteUser,omitempty"`
	// ContainerUser selects the user for the container's primary process.
	ContainerUser string `json:"containerUser,omitempty"`
	// UserEnvProbe sets the shell mode used to probe the container user's environment.
	UserEnvProbe string `json:"userEnvProbe,omitempty"`
	// RemoteEnv sets environment variables for lifecycle commands and remote sessions.
	RemoteEnv map[string]any `json:"remoteEnv,omitempty"`
	// ContainerEnv sets environment variables on the container itself.
	ContainerEnv map[string]any `json:"containerEnv,omitempty"`
	// OverrideCommand controls whether the image or service command is replaced with a keepalive loop.
	OverrideCommand *bool `json:"overrideCommand,omitempty"`
	// PortsAttributes defines per-port metadata attributes keyed by port or port range.
	PortsAttributes map[string]any `json:"portsAttributes,omitempty"`
	// OtherPortsAttributes defines fallback metadata attributes for unlisted ports.
	OtherPortsAttributes map[string]any `json:"otherPortsAttributes,omitempty"`
	// ForwardPorts lists ports intended for editor port forwarding.
	ForwardPorts []any `json:"forwardPorts,omitempty"`
	// ShutdownAction records the intended container shutdown action.
	ShutdownAction string `json:"shutdownAction,omitempty"`
	// UpdateRemoteUserUID controls whether a non-root remoteUser's UID and GID are remapped to match the host.
	UpdateRemoteUserUID *bool `json:"updateRemoteUserUID,omitempty"`
	// HostRequirements declares minimum host CPU, memory, storage, and GPU requirements.
	HostRequirements map[string]any `json:"hostRequirements,omitempty"`
}

// Parse accepts the array and legacy single-object forms. Invalid labels return
// an error; callers can log it and continue without metadata, as upstream does.
func Parse(value string) ([]Entry, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	var entries []Entry
	switch value[0] {
	case '[':
		if err := json.Unmarshal([]byte(value), &entries); err != nil {
			return nil, fmt.Errorf("image metadata: %w", err)
		}
	case '{':
		var entry Entry
		if err := json.Unmarshal([]byte(value), &entry); err != nil {
			return nil, fmt.Errorf("image metadata: %w", err)
		}
		entries = []Entry{entry}
	default:
		return nil, fmt.Errorf("image metadata must be an object or array")
	}
	return entries, nil
}

// Read reads labels and falls back to no metadata on invalid input. The optional
// logger receives the parse error, matching upstream's nonfatal label handling.
func Read(labels map[string]string, logf func(string, ...any)) []Entry {
	entries, err := Parse(labels[Label])
	if err != nil && logf != nil {
		logf("warning: %v", err)
	}
	return entries
}

// Encode always emits a JSON array, including for a single entry.
func Encode(entries []Entry) (string, error) {
	if entries == nil {
		entries = []Entry{}
	}
	data, err := json.Marshal(entries)
	return string(data), err
}

// DockerfileLabel escapes a label value for a double-quoted Dockerfile LABEL.
// Empty metadata adds no instruction, preserving the base image labels.
func DockerfileLabel(entries []Entry) (string, error) {
	if len(entries) == 0 {
		return "", nil
	}
	value, err := Encode(entries)
	if err != nil {
		return "", err
	}
	value = strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`).Replace(value)
	return `LABEL ` + Label + `="` + value + `"`, nil
}

// FromConfig picks only the properties upstream persists in image metadata.
func FromConfig(dc *spec.DevContainer) Entry {
	if dc == nil {
		return Entry{}
	}
	return Entry{
		Init: dc.Init, Privileged: dc.Privileged, CapAdd: dc.CapAdd, SecurityOpt: dc.SecurityOpt,
		Mounts: dc.Mounts, Customizations: dc.Customizations, OnCreate: dc.OnCreate,
		UpdateContent: dc.UpdateContent, PostCreate: dc.PostCreate, PostStart: dc.PostStart,
		PostAttach: dc.PostAttach, WaitFor: dc.WaitFor, RemoteUser: dc.RemoteUser,
		ContainerUser: dc.ContainerUser, UserEnvProbe: dc.UserEnvProbe, RemoteEnv: dc.UpdateRemoteEnv,
		ContainerEnv: dc.ContainerEnv, OverrideCommand: dc.OverrideCommand, PortsAttributes: dc.PortsAttributes,
		OtherPortsAttributes: dc.OtherPortsAttributes, ForwardPorts: dc.ForwardPorts,
		ShutdownAction: dc.ShutdownAction, UpdateRemoteUserUID: dc.UpdateRemoteUserUID,
		HostRequirements: dc.HostRequirements,
	}
}

// CollectOptions controls newly persisted contributions, preserving inherited entries.
type CollectOptions struct {
	// SkipFeatureCustomizations omits only newly referenced feature customizations.
	SkipFeatureCustomizations bool
	// OmitConfigRemoteEnv omits only the current config's remoteEnv contribution.
	OmitConfigRemoteEnv bool
}

// Collect appends feature entries in install order, then the config entry.
// Feature containerEnv is image ENV, rather than label metadata, in upstream.
func Collect(base []Entry, resolved []features.Resolved, dc *spec.DevContainer) []Entry {
	return CollectWithOptions(base, resolved, dc, CollectOptions{})
}

// CollectWithOptions filters only the new feature and config contributions.
func CollectWithOptions(base []Entry, resolved []features.Resolved, dc *spec.DevContainer, opts CollectOptions) []Entry {
	entries := append([]Entry(nil), base...)
	for _, f := range resolved {
		m := f.Metadata
		if opts.SkipFeatureCustomizations {
			m.Customizations = nil
		}
		entries = append(entries, Entry{ID: f.Source, Init: m.Init, Privileged: m.Privileged,
			CapAdd: m.CapAdd, SecurityOpt: m.SecurityOpt, Entrypoint: m.Entrypoint,
			Mounts: m.Mounts, Customizations: m.Customizations, OnCreate: m.OnCreateCommand,
			UpdateContent: m.UpdateContent, PostCreate: m.PostCreateCommand,
			PostStart: m.PostStartCommand, PostAttach: m.PostAttachCommand})
	}
	entry := FromConfig(dc)
	if opts.OmitConfigRemoteEnv {
		entry.RemoteEnv = nil
	}
	return appendNonEmpty(entries, entry)
}

// Update appends only the properties upstream permits to change on an existing
// labelled container. Its persisted lifecycle and container settings stay intact.
func Update(entries []Entry, dc *spec.DevContainer) []Entry {
	return appendNonEmpty(append([]Entry(nil), entries...), Entry{RemoteUser: dc.RemoteUser,
		UserEnvProbe: dc.UserEnvProbe, RemoteEnv: dc.UpdateRemoteEnv})
}

// appendNonEmpty omits empty entries, as upstream does.
func appendNonEmpty(entries []Entry, entry Entry) []Entry {
	if data, _ := json.Marshal(entry); string(data) != "{}" {
		entries = append(entries, entry)
	}
	return entries
}
