package registryauth

import "testing"

func TestCollectionsCredentialOrder(t *testing.T) {
	t.Setenv("DOCKER_AUTH_CONFIG", `{"auths":{"stored.example":{"auth":"c3RvcmVkOnNlY3JldA=="},"second.example":{"auth":"c3RvcmVkOnNlY3JldA=="},"ghcr.io":{"auth":"c3RvcmVkOnNlY3JldA=="}}}`)
	t.Setenv("DEVCONTAINERS_OCI_AUTH", "first.example|ada|one,malformed,second.example|bob|two")
	t.Setenv("GITHUB_TOKEN", "token")
	t.Setenv("GITHUB_HOST", "")
	source := Collections{Store: New(t.TempDir())}
	for host, want := range map[string]Credentials{
		"first.example":  {Username: "ada", Password: "one"},
		"second.example": {Username: "bob", Password: "two"},
		"stored.example": {Username: "stored", Password: "secret"},
		"ghcr.io":        {Username: "stored", Password: "secret"}, // before GITHUB_TOKEN
		"other.example":  {},
	} {
		if got, err := source.Credentials(host); err != nil || got != want {
			t.Errorf("%s: %+v, %v; want %+v", host, got, err, want)
		}
	}
	t.Setenv("DEVCONTAINERS_OCI_AUTH", "ghcr.io|ada|one")
	if got, err := source.Credentials("ghcr.io"); err != nil || got != (Credentials{Username: "ada", Password: "one"}) {
		t.Errorf("ghcr.io in every source: %+v, %v", got, err)
	}
	t.Setenv("DEVCONTAINERS_OCI_AUTH", "")
	t.Setenv("DOCKER_AUTH_CONFIG", "")
	source = Collections{Store: New(t.TempDir())}
	if got, err := source.Credentials("ghcr.io"); err != nil || got != (Credentials{Username: "USERNAME", Password: "token"}) {
		t.Errorf("ghcr.io with GITHUB_TOKEN alone: %+v, %v", got, err)
	}
	t.Setenv("GITHUB_HOST", "github.example")
	if got, err := source.Credentials("ghcr.io"); err != nil || !got.Anonymous() {
		t.Errorf("ghcr.io with another GitHub host: %+v, %v", got, err)
	}
}
