package userdocs

import (
	"slices"
	"testing"
)

func TestLinkAndDesignDocumentGuards(t *testing.T) {
	// 1. Bare and inline GitHub URLs into private docs/ folders are rejected.
	for _, bad := range []string{
		"https://github.com/wyrd-company/devcontainer-builder/blob/main/docs/decisions/follow-latest-stable-git-behavior.yml",
		"https://github.com/wyrd-company/devcontainer-builder/blob/main/docs/audits/schema-conformance.md",
		"https://github.com/wyrd-company/devcontainer-builder/blob/main/docs/runbooks/releasing.md",
		"https://github.com/wyrd-company/wyrd.foo/blob/main/docs/technical-designs/publishing.yml",
		"https://github.com/wyrd-company/devcontainer-builder/blob/main/DESIGN.md",
		"../decisions/explicit-git-prefix-setting.yml",
		"docs/decisions/explicit-git-prefix-setting.yml",
	} {
		if !isDesignDocumentURL(bad) {
			t.Errorf("expected design document URL to be rejected: %s", bad)
		}
	}

	// 2. Public product links and published docs/user/ links are allowed.
	for _, good := range []string{
		"https://github.com/wyrd-company/devcontainer-builder",
		"https://github.com/wyrd-company/devcontainer-builder/releases",
		"https://containers.dev/implementors/spec/",
		"https://pkg.go.dev/github.com/wyrd-company/devcontainer-builder",
		"overview.md",
		"examples/minimal-devcontainer.json",
	} {
		if isDesignDocumentURL(good) {
			t.Errorf("expected public URL to be allowed: %s", good)
		}
	}

	// 3. Unused reference definition is checked in AllTargets, not credited in RenderedLinks.
	unused := extractMarkdownLinks("Plain text.\n\n[cfg]: examples/minimal-devcontainer.json\n")
	if !slices.Contains(unused.AllTargets, "examples/minimal-devcontainer.json") {
		t.Fatalf("expected unused ref in AllTargets: %v", unused.AllTargets)
	}
	if slices.Contains(unused.RenderedLinks, "examples/minimal-devcontainer.json") {
		t.Fatalf("unused ref must not count as rendered link: %v", unused.RenderedLinks)
	}

	// 4. HTML comments do not credit links or produce heading anchors.
	commented := "<!--\n## Hidden heading\n[cfg](examples/minimal-devcontainer.json)\n-->\n\n## Real heading\n"
	cLinks := extractMarkdownLinks(commented)
	if len(cLinks.RenderedLinks) != 0 {
		t.Fatalf("commented link must not count: %v", cLinks.RenderedLinks)
	}
	anchors := headingAnchors(commented)
	if anchors["hidden-heading"] {
		t.Fatalf("commented heading must not produce anchor")
	}
	if !anchors["real-heading"] {
		t.Fatalf("expected real-heading anchor: %v", anchors)
	}

	// 5. Image embeds are tracked separately from clickable links.
	img := extractMarkdownLinks("![demo](assets/up-exec-down.png)\n[example](examples/minimal-devcontainer.json)\n")
	if !slices.Equal(img.RenderedImages, []string{"assets/up-exec-down.png"}) {
		t.Fatalf("RenderedImages = %v", img.RenderedImages)
	}
	if !slices.Equal(img.RenderedLinks, []string{"examples/minimal-devcontainer.json"}) {
		t.Fatalf("RenderedLinks = %v", img.RenderedLinks)
	}

	// 6. Malformed links are flagged.
	badLink := extractMarkdownLinks("See [Broken](install.md \"unterminated)\n")
	if len(badLink.Malformed) == 0 {
		t.Fatalf("expected malformed link to be reported")
	}
}
