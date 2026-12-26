package cli

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wyrd-company/devcontainer-builder/internal/userdocs"
)

func repoRootDir(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestUserDocsGeneratedReference(t *testing.T) {
	a := &application{stdin: strings.NewReader(""), stdout: io.Discard, stderr: io.Discard}
	bless := os.Getenv("DCBUILD_BLESS") != ""
	if err := userdocs.CheckGenerated(repoRootDir(t), a.command(), bless); err != nil {
		t.Fatal(err)
	}
}

func TestUserDocsLinks(t *testing.T) {
	if err := userdocs.CheckLinks(repoRootDir(t)); err != nil {
		t.Fatal(err)
	}
}

func TestUserDocsAssetsAndNav(t *testing.T) {
	if err := userdocs.CheckAssetsAndNav(repoRootDir(t)); err != nil {
		t.Fatal(err)
	}
}

func TestUserDocsExamples(t *testing.T) {
	if err := userdocs.CheckExamples(repoRootDir(t)); err != nil {
		t.Fatal(err)
	}
}

func TestUserDocsResultFields(t *testing.T) {
	if err := userdocs.CheckResultFields(repoRootDir(t)); err != nil {
		t.Fatal(err)
	}
}

func TestUserDocsGoTutorialCompiles(t *testing.T) {
	root := repoRootDir(t)
	src, err := userdocs.ExtractGoTutorialCode(root)
	if err != nil {
		t.Fatal(err)
	}
	// Compile inside a temporary file under a scratch dir while resolving the
	// local module so the tutorial code is checked against the real packages.
	tmpDir := t.TempDir()
	mainPath := filepath.Join(tmpDir, "main.go")
	if err := os.WriteFile(mainPath, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	outBin := filepath.Join(tmpDir, "tutorial-check")
	cmd := exec.Command("go", "build", "-o", outBin, mainPath)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go-library-tutorial.md Go code failed to compile: %v\n%s", err, out)
	}
}
