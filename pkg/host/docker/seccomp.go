package docker

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// loadSeccompProfiles replaces each seccomp=<file> security option with the file's compacted
// JSON, as the Docker CLI does before it calls the Engine API (docker/cli parseSecurityOpts).
// The Engine reads a seccomp option's value as the profile itself, so a path sent unchanged
// fails container start with "Decoding seccomp profile failed". "unconfined" and "builtin"
// name built-in profiles and pass through, as does a value that is already a JSON profile, which
// earlier dcb releases sent unchanged and the Engine accepts. The file is read where dcb runs, as
// with docker run.
func loadSeccompProfiles(opts []string) ([]string, error) {
	if len(opts) == 0 {
		return opts, nil
	}
	out := make([]string, len(opts))
	for i, opt := range opts {
		out[i] = opt
		k, v, ok := strings.Cut(opt, "=")
		if !ok {
			k, v, ok = strings.Cut(opt, ":")
		}
		if !ok || k != "seccomp" || v == "" || v == "unconfined" || v == "builtin" {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(v), "{") {
			continue // an inline profile, not a path
		}
		raw, err := os.ReadFile(v)
		if err != nil {
			return nil, fmt.Errorf("opening seccomp profile (%s) failed: %w", v, err)
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, raw); err != nil {
			return nil, fmt.Errorf("compacting json for seccomp profile (%s) failed: %w", v, err)
		}
		out[i] = "seccomp=" + compact.String()
	}
	return out, nil
}
