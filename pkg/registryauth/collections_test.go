package registryauth

import "testing"

func TestCollectionsCredentialOrder(t *testing.T) {
	t.Setenv("DOCKER_AUTH_CONFIG", `{"auths":{"stored.example":{"auth":"c3RvcmVkOnNlY3JldA=="}}}`)
	t.Setenv("DEVCONTAINERS_OCI_AUTH", "first.example|ada|one,malformed,second.example|bob|two")
	t.Setenv("GITHUB_TOKEN", "token")
	t.Setenv("GITHUB_HOST", "")
	source := Collections{Store: New(t.TempDir())}
	for host, want := range map[string]Credentials{
		"first.example":  {Username: "ada", Password: "one"},
		"second.example": {Username: "bob", Password: "two"},
		"stored.example": {Username: "stored", Password: "secret"},
		"ghcr.io":        {Username: "USERNAME", Password: "token"},
		"other.example":  {},
	} {
		if got, err := source.Credentials(host); err != nil || got != want {
			t.Errorf("%s: %+v, %v; want %+v", host, got, err, want)
		}
	}
	t.Setenv("GITHUB_HOST", "github.example")
	if got, err := source.Credentials("ghcr.io"); err != nil || !got.Anonymous() {
		t.Errorf("ghcr.io with another GitHub host: %+v, %v", got, err)
	}
}
