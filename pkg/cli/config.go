// ---
// relationships:
//
//	references: [CONTRIBUTING]
//
// ---
package cli

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/docker/docker/api/types/container"
	dockerclient "github.com/docker/docker/client"
	"github.com/spf13/cobra"
	hostdocker "github.com/wyrd-company/devcontainer-builder/pkg/host/docker"
	"github.com/wyrd-company/devcontainer-builder/pkg/host/dockercompose"
	"github.com/wyrd-company/devcontainer-builder/pkg/spec"
	"github.com/wyrd-company/devcontainer-builder/pkg/substitute"
)

type configOptions struct{ workspace, path, override string }

func (o *configOptions) flags(cmd *cobra.Command) {
	dataFolderFlags(cmd)
	cmd.Flags().StringVar(&o.workspace, "workspace-folder", ".", "Local workspace folder")
	cmd.Flags().StringVar(&o.path, "config", "", "Path to devcontainer.json (default: workspace discovery)")
	cmd.Flags().StringVar(&o.override, "override-config", "", "Read configuration content from this file; resolve relative paths against --config")
}

func (o configOptions) load() (*spec.DevContainer, string, error) {
	workspace, err := filepath.Abs(o.workspace)
	if err != nil {
		return nil, "", err
	}

	var dc *spec.DevContainer
	if o.override != "" {
		dc, err = spec.Load(o.override)
		original := o.path
		if original == "" {
			original = filepath.Join(workspace, ".devcontainer", "devcontainer.json")
			// Discovery uses location only: override content replaces an original
			// configuration even when the original file cannot be parsed.
			for _, candidate := range []string{original, filepath.Join(workspace, ".devcontainer.json")} {
				if _, statErr := os.Stat(candidate); statErr == nil {
					original = candidate
					break
				}
			}
		}
		if err == nil {
			dc.Path, err = filepath.Abs(original)
		}
	} else if o.path == "" {
		dc, err = spec.LoadFromWorkspace(workspace)
	} else {
		p, absErr := filepath.Abs(o.path)
		if absErr != nil {
			return nil, "", absErr
		}
		dc, err = spec.Load(p)
	}

	return dc, workspace, err
}

// optionalLoad lets management and exec discover existing containers even after
// their configuration is removed. An explicit or malformed config still errors.
func (o configOptions) optionalLoad() (*spec.DevContainer, string, error) {
	dc, workspace, err := o.load()
	if err == nil || o.path != "" || o.override != "" {
		return dc, workspace, err
	}
	for _, p := range []string{filepath.Join(workspace, ".devcontainer", "devcontainer.json"), filepath.Join(workspace, ".devcontainer.json")} {
		if _, statErr := os.Stat(p); !os.IsNotExist(statErr) {
			return nil, workspace, err
		}
	}
	return &spec.DevContainer{}, workspace, nil
}

func (a *application) readCommand() *cobra.Command {
	var cfg configOptions
	var mounts mountOptions
	var includeMerged, includeFeatures bool
	var containerID, additionalFeatures string
	cmd := &cobra.Command{Use: "read-configuration", Short: "Read and substitute devcontainer configuration", Args: cobra.NoArgs}
	cfg.flags(cmd)
	mounts.flags(cmd)
	cmd.Flags().BoolVar(&includeFeatures, "include-features-configuration", false, "Include resolved features configuration")
	cmd.Flags().BoolVar(&includeMerged, "include-merged-configuration", false, "Include configuration merged with image and feature metadata")
	cmd.Flags().StringVar(&containerID, "container-id", "", "Existing container used for substitution and merged metadata")
	cmd.Flags().StringVar(&additionalFeatures, "additional-features", "", "Additional features as JSON; they contribute to the merged configuration when no container exists")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		if cmd.Flags().Changed("container-id") && containerID == "" {
			return usageError("--container-id must not be empty")
		}
		extra, err := parseAdditionalFeatures(additionalFeatures)
		if err != nil {
			return err
		}
		if err := mounts.prepare(a); err != nil {
			return err
		}
		load := cfg.load
		if a.selectsByLabels(cmd) {
			load = a.labelSelectedConfig
		}
		dc, workspace, err := load()
		if err != nil {
			return err
		}
		if err := a.placeWorkspace(dc, workspace); err != nil {
			return err
		}
		configuration, err := a.readConfiguration(dc, workspace)
		if err != nil {
			return err
		}
		configuration, err = a.readConfigurationSnapshot(cmd, dc, workspace, containerID, configuration, !includeMerged && !includeFeatures)
		if err != nil {
			return err
		}
		if includeFeatures {
			features, err := a.featuresConfiguration(dc, configuration, extra)
			if err != nil {
				return err
			}
			if features != nil {
				a.result["featuresConfiguration"] = features
			}
		}
		if includeMerged {
			merged, err := a.mergedConfiguration(cmd.Context(), dc, workspace, containerID, configuration, extra)
			if err != nil {
				return err
			}
			a.result["mergedConfiguration"] = merged
		}
		a.result["configuration"] = configuration
		if dc.Path != "" {
			a.result["workspace"] = a.workspaceResult(dc, workspace)
		}
		return nil
	}
	return cmd
}

// readConfiguration supplies the loaded snapshot for ordinary and merged output.
// Keep the raw map so fields unknown to the Go model survive read-configuration.
func (a *application) readConfiguration(dc *spec.DevContainer, workspace string) (map[string]any, error) {
	var raw map[string]any
	if err := json.Unmarshal(dc.Raw, &raw); err != nil {
		return nil, err
	}
	ctx := a.substitutionContext(dc, workspace, nil)
	result := substituteValues(raw, ctx).(map[string]any)
	if dc.Path != "" {
		result["configFilePath"] = dc.Path
	}
	return result, nil
}

func substituteValues(value any, ctx substitute.Context) any {
	switch v := value.(type) {
	case string:
		return substitute.Substitute(ctx, v)
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = substituteValues(item, ctx)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, item := range v {
			out[k] = substituteValues(item, ctx)
		}
		return out
	default:
		return value
	}
}

// remoteWorkspaceFolder is the folder reported and used for exec. The
// container's workspace bind mount is the record (mountedWorkspace), unless
// the configuration sets workspaceFolder or is Compose. With a configuration it
// never reads the container's working directory.
func (a *application) remoteWorkspaceFolder(dc *spec.DevContainer, workspace string, info container.InspectResponse) string {
	if folder, ok := a.mountedWorkspace(dc, workspace, info); ok {
		return folder
	}
	if a.noWorkspace || dc.WorkspaceFolder != "" || dc.Path != "" || info.Config == nil {
		return a.containerWorkspace(dc, workspace)
	}
	if info.Config.WorkingDir != "" {
		return info.Config.WorkingDir
	}
	return a.containerWorkspace(dc, workspace)
}

func (a *application) containerWorkspace(dc *spec.DevContainer, workspace string) string {
	folder := dc.WorkspaceFolder
	if folder == "" && a.noWorkspace {
		return ""
	}
	if folder == "" && dc.Mode() == spec.ModeCompose {
		// As upstream getRemoteWorkspaceFolder for Compose configurations.
		folder = "/"
	} else if folder == "" && a.placement != nil && a.placement.WorkspaceFolder != "" {
		// The placement accounts for a mounted Git root (options_mounts.go).
		folder = a.placement.WorkspaceFolder
	} else if folder == "" {
		folder = "/workspaces/" + filepath.Base(workspace)
	}
	return substitute.Substitute(substitute.Context{LocalWorkspaceFolder: workspace, LocalEnv: envMap()}, folder)
}

func (a *application) substitutionContext(dc *spec.DevContainer, workspace string, labels map[string]string) substitute.Context {
	sub := substitute.Context{LocalWorkspaceFolder: workspace, ContainerWorkspaceFolder: a.containerWorkspace(dc, workspace), LocalEnv: envMap()}
	if len(a.idLabels) > 0 {
		// --id-label replaces the workspace labels as the identity, as upstream.
		sub.IDLabels = a.idLabels
		return sub
	}
	// Only discovery labels participate in the devcontainer identity. Runtime
	// labels, including metadata and Compose state, must not change that identity.
	idLabels := map[string]string{"devcontainer.local_folder": workspace}
	if dc.Path != "" {
		idLabels["devcontainer.config_file"] = dc.Path
	}
	for _, key := range []string{"devcontainer.local_folder", "devcontainer.config_file"} {
		if value := labels[key]; value != "" {
			idLabels[key] = value
		}
	}
	sub.IDLabels = idLabels
	return sub
}

func envMap() map[string]string {
	out := map[string]string{}
	for _, pair := range os.Environ() {
		k, v, ok := strings.Cut(pair, "=")
		if ok {
			out[k] = v
		}
	}
	return out
}

func resolveRemoteEnv(in map[string]any, ctx substitute.Context, containerEnv map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		s, ok := v.(string)
		if v == nil {
			s = "null"
		}
		if !ok && v != nil {
			b, _ := json.Marshal(v)
			s = string(b)
		}
		out[k] = substitute.ContainerSubstitute(substitute.ContainerContext{ContainerEnv: containerEnv}, substitute.Substitute(ctx, s))
	}
	return out
}

// parsePairs reads repeated KEY=VALUE flag values. An error names the flag
// and the value's position, never the value, which can hold a secret.
func parsePairs(flag string, values []string) (map[string]string, error) {
	out := map[string]string{}
	for i, value := range values {
		key, val, ok := strings.Cut(value, "=")
		if !ok || key == "" {
			return nil, usageError("--%s value %d must be KEY=VALUE", flag, i+1)
		}
		out[key] = val
	}
	return out, nil
}

func defaultImage(workspace string) string {
	// A workspace hash avoids collisions between equal basenames.
	id := sha256.Sum256([]byte(workspace))
	return fmt.Sprintf("dcbuild-%x:latest", id[:8])
}

// readConfigurationSnapshot applies existing-container substitutions before any
// read-configuration output is projected (upstream devContainersSpecCLI.ts:1075-1083).
// Ordinary reads retain their offline behavior when discovery cannot connect.
func (a *application) readConfigurationSnapshot(cmd *cobra.Command, dc *spec.DevContainer, workspace, id string, configuration map[string]any, allowOffline bool) (map[string]any, error) {
	cli, err := newDockerClient()
	if err != nil {
		return nil, err
	}
	defer cli.Close()
	containerID, err := a.findContainer(cmd.Context(), cli, dc, workspace, id)
	if id == "" && (errors.Is(err, hostdocker.ErrContainerNotFound) || errors.Is(err, dockercompose.ErrProjectNotFound) || allowOffline && dockerclient.IsErrConnectionFailed(err)) {
		return configuration, nil
	}
	if err != nil {
		return nil, err
	}
	info, err := cli.ContainerInspect(cmd.Context(), containerID)
	if err != nil {
		return nil, err
	}
	labels, env := map[string]string{}, map[string]string{}
	if info.Config != nil {
		labels = info.Config.Labels
		for _, pair := range info.Config.Env {
			k, v, ok := strings.Cut(pair, "=")
			if ok {
				env[k] = v
			}
		}
	}
	var raw map[string]any
	if err := json.Unmarshal(dc.Raw, &raw); err != nil {
		return nil, err
	}
	sub := a.substitutionContext(dc, workspace, labels)
	result := transformConfiguration(raw, func(s string) string {
		return substitute.ContainerSubstitute(substitute.ContainerContext{ContainerEnv: env}, substitute.Substitute(sub, s))
	}).(map[string]any)
	if dc.Path != "" {
		result["configFilePath"] = dc.Path
	}
	return result, nil
}
