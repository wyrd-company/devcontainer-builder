package cli

import (
	"strings"
	"testing"
)

func TestFeaturesTestInvocation(t *testing.T) {
	t.Chdir(t.TempDir())
	invoke(t, 2, "features", "test", "--global-scenarios-only", "--features", "a")
	invoke(t, 2, "features", "test", "--global-scenarios-only", "--skip-scenarios")
	invoke(t, 2, "features", "test", "one", "two")
	invoke(t, 2, "features", "test", "--features", "--global-scenarios-only")
	if version, _ := invoke(t, 0, "features", "test", "--version"); version["version"] != "test-version" {
		t.Fatal(version)
	}
	help, _ := invokeHelp(t, "features", "test", "--help")
	if !strings.Contains(help, "--project-folder") || !strings.Contains(help, "deprecated") {
		t.Fatal(help)
	}
}

func TestFeaturesTestListOption(t *testing.T) {
	root := (&application{}).command()
	for args, want := range map[string]string{
		"features test -f a b --quiet .":         "features test --features=a --features=b --quiet .",
		"features test . --features=a b -q":      "features test . --features=a --features=b -q",
		"features test -f a -f b":                "features test --features=a --features=b",
		"features test --features --quiet":       "features test --features= --quiet",
		"features test -f":                       "features test --features=",
		"features test --features a -- rest --x": "features test --features=a -- rest --x",
	} {
		if got := strings.Join(booleanOptionArgs(root, strings.Fields(args)), " "); got != want {
			t.Errorf("%s: %s, want %s", args, got, want)
		}
	}
}
