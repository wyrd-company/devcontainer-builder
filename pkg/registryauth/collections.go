package registryauth

import (
	"os"
	"strings"
)

// Collections supplies the credentials the Dev Container CLI uses to publish
// a collection: an entry of DEVCONTAINERS_OCI_AUTH, then Store, then, for
// ghcr.io, GITHUB_TOKEN unless GITHUB_HOST names another GitHub.
// DEVCONTAINERS_OCI_AUTH holds comma-separated "registry|user|token" entries.
type Collections struct {
	// Store supplies the credentials of the Docker client configuration.
	Store *Store
}

// Credentials returns the credentials for the registry host. An error of the
// Store is returned only when the environment has no credentials either.
func (c Collections) Credentials(host string) (Credentials, error) {
	for _, entry := range strings.Split(os.Getenv("DEVCONTAINERS_OCI_AUTH"), ",") {
		if parts := strings.Split(entry, "|"); len(parts) >= 3 && parts[0] == host {
			return Credentials{Username: parts[1], Password: parts[2]}, nil
		}
	}
	creds, err := c.Store.Credentials(host)
	if err == nil && !creds.Anonymous() {
		return creds, nil
	}
	token, github := os.Getenv("GITHUB_TOKEN"), os.Getenv("GITHUB_HOST")
	if host == "ghcr.io" && token != "" && (github == "" || github == "github.com") {
		return Credentials{Username: "USERNAME", Password: token}, nil
	}
	return creds, err
}
