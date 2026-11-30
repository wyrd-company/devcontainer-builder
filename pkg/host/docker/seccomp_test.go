package docker

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wyrd-company/devcontainer-builder/pkg/spec"
)

func TestLoadSeccompProfilesReadsFiles(t *testing.T) {
	dir := t.TempDir()
	profile := filepath.Join(dir, "sample-profile.json")
	if err := os.WriteFile(profile, []byte("{\n  \"defaultAction\": \"SCMP_ACT_ERRNO\",\n  \"syscalls\": []\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := loadSeccompProfiles([]string{
		"seccomp=" + profile,
		"seccomp:" + profile,
		"seccomp=unconfined",
		"seccomp=builtin",
		`seccomp={"defaultAction":"SCMP_ACT_ALLOW"}`,
		"seccomp= {\n \"defaultAction\": \"SCMP_ACT_ALLOW\"\n}",
		"apparmor=unconfined",
		"no-new-privileges",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`seccomp={"defaultAction":"SCMP_ACT_ERRNO","syscalls":[]}`,
		`seccomp={"defaultAction":"SCMP_ACT_ERRNO","syscalls":[]}`,
		"seccomp=unconfined",
		"seccomp=builtin",
		`seccomp={"defaultAction":"SCMP_ACT_ALLOW"}`,
		"seccomp= {\n \"defaultAction\": \"SCMP_ACT_ALLOW\"\n}",
		"apparmor=unconfined",
		"no-new-privileges",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("security options:\n got %q\nwant %q", got, want)
	}
}

func TestLoadSeccompProfilesFailsLoudly(t *testing.T) {
	dir := t.TempDir()
	if _, err := loadSeccompProfiles([]string{"seccomp=" + filepath.Join(dir, "missing.json")}); err == nil ||
		!strings.Contains(err.Error(), "opening seccomp profile") {
		t.Fatalf("missing profile: %v", err)
	}
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadSeccompProfiles([]string{"seccomp=" + bad}); err == nil ||
		!strings.Contains(err.Error(), "compacting json") {
		t.Fatalf("invalid profile: %v", err)
	}
}

// Both the securityOpt property and --security-opt in runArgs reach the Engine as profile JSON,
// whether they name a file or hold the profile inline.
func TestContainerConfigSendsSeccompProfileJSON(t *testing.T) {
	profile := filepath.Join(t.TempDir(), "sample-profile.json")
	if err := os.WriteFile(profile, []byte(`{ "defaultAction": "SCMP_ACT_ALLOW" }`), 0o644); err != nil {
		t.Fatal(err)
	}
	dc := &spec.DevContainer{
		SecurityOpt: []string{"seccomp=" + profile, `seccomp={"defaultAction":"SCMP_ACT_LOG"}`},
		RunArgs:     []string{"--security-opt", "seccomp=" + profile},
	}
	_, host, _, err := buildContainerConfig(dc, nil, "alpine", "/workspace", "/host/sample", "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{`seccomp={"defaultAction":"SCMP_ACT_ALLOW"}`, `seccomp={"defaultAction":"SCMP_ACT_ALLOW"}`,
		`seccomp={"defaultAction":"SCMP_ACT_LOG"}`}
	if !reflect.DeepEqual(host.SecurityOpt, want) {
		t.Fatalf("security options: %q", host.SecurityOpt)
	}
}
