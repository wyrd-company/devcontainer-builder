package userdocs

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/wyrd-company/devcontainer-builder/pkg/spec"
	"gopkg.in/yaml.v3"
)

// CheckGenerated verifies that all generated reference pages match committed output
// and that no obsolete generated pages remain. When bless is true, it writes the
// generated pages first.
func CheckGenerated(repoRoot string, root *cobra.Command, bless bool) error {
	dir := filepath.Join(repoRoot, "docs", "user")
	pages, err := GenerateAll(repoRoot, root)
	if err != nil {
		return err
	}

	expectedNames := make(map[string]bool, len(pages))
	for _, p := range pages {
		expectedNames[p.Name] = true
		if bless {
			if err := os.WriteFile(filepath.Join(dir, p.Name), []byte(p.Content), 0o644); err != nil {
				return fmt.Errorf("write %s: %w", p.Name, err)
			}
		}
	}

	var diffs []string
	for _, p := range pages {
		target := filepath.Join(dir, p.Name)
		actualBytes, err := os.ReadFile(target)
		if err != nil {
			diffs = append(diffs, fmt.Sprintf("%s is missing; run `task docs:generate`", filepath.Join("docs/user", p.Name)))
			continue
		}
		actual := strings.ReplaceAll(string(actualBytes), "\r\n", "\n")
		if actual != p.Content {
			diffs = append(diffs, fmt.Sprintf("%s is out of date; run `task docs:generate`", filepath.Join("docs/user", p.Name)))
		}
	}

	mdPages, err := listMarkdownPages(dir)
	if err != nil {
		return err
	}
	for _, full := range mdPages {
		rel, err := filepath.Rel(dir, full)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if expectedNames[rel] {
			continue
		}
		body, err := readLF(full)
		if err != nil {
			return err
		}
		if strings.Contains(body, GeneratedMarker) {
			if bless {
				if err := os.Remove(full); err != nil {
					return fmt.Errorf("remove obsolete generated page %s: %w", rel, err)
				}
			} else {
				diffs = append(diffs, fmt.Sprintf("obsolete generated page: docs/user/%s", rel))
			}
		}
	}

	if len(diffs) > 0 {
		return fmt.Errorf("generated reference drift:\n%s", strings.Join(diffs, "\n"))
	}
	return nil
}

// CheckLinks verifies every link, fragment, image, and download across docs/user/**/*.md,
// rejecting root-relative /docs/ links, escaping paths, broken fragments, malformed links,
// unresolved reference labels, and links to design/builder documents (including GitHub URLs).
func CheckLinks(repoRoot string) error {
	dir := filepath.Join(repoRoot, "docs", "user")
	pages, err := listMarkdownPages(dir)
	if err != nil {
		return err
	}

	anchors := make(map[string]map[string]bool, len(pages))
	bodies := make(map[string]string, len(pages))
	for _, p := range pages {
		body, err := readLF(p)
		if err != nil {
			return err
		}
		bodies[p] = body
		anchors[p] = headingAnchors(body)
	}

	var errs []string
	for _, p := range pages {
		relPage, _ := filepath.Rel(repoRoot, p)
		relPage = filepath.ToSlash(relPage)
		links := extractMarkdownLinks(bodies[p])
		for _, m := range links.Malformed {
			errs = append(errs, fmt.Sprintf("%s: malformed Markdown link syntax: %s", relPage, m))
		}
		for _, u := range links.UnresolvedRefs {
			errs = append(errs, fmt.Sprintf("%s: unresolved reference link label [%s]", relPage, u))
		}
		for _, target := range links.AllTargets {
			if strings.HasPrefix(target, "/docs/") || target == "/docs" {
				errs = append(errs, fmt.Sprintf("%s: root-relative docs link must be a relative file link: %s", relPage, target))
				continue
			}
			if isDesignDocumentURL(target) {
				errs = append(errs, fmt.Sprintf("%s: forbidden link to design/builder document: %s", relPage, target))
				continue
			}
			if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			relPart, frag, hasFrag := strings.Cut(target, "#")
			var resolved string
			if relPart == "" {
				resolved = p
			} else {
				resolved = filepath.Clean(filepath.Join(filepath.Dir(p), filepath.FromSlash(relPart)))
			}
			relFromDir, err := filepath.Rel(dir, resolved)
			if err != nil || strings.HasPrefix(relFromDir, "..") {
				errs = append(errs, fmt.Sprintf("%s: relative link escapes docs/user/: %s", relPage, target))
				continue
			}
			info, err := os.Stat(resolved)
			if err != nil || info.IsDir() {
				errs = append(errs, fmt.Sprintf("%s: broken relative link: %s", relPage, target))
				continue
			}
			if hasFrag && strings.HasSuffix(strings.ToLower(resolved), ".md") {
				if !anchors[resolved][frag] {
					errs = append(errs, fmt.Sprintf("%s: broken fragment #%s in %s", relPage, frag, target))
				}
			}
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("documentation link errors:\n%s", strings.Join(errs, "\n"))
	}
	return nil
}

type docsManifest struct {
	SchemaVersion int                    `yaml:"schemaVersion"`
	Assets        []string               `yaml:"assets"`
	Products      map[string]productMeta `yaml:"products"`
}

type productMeta struct {
	Name        string       `yaml:"name"`
	Version     string       `yaml:"version"`
	DocsVersion string       `yaml:"docs-version"`
	Logo        string       `yaml:"logo"`
	LogoDark    string       `yaml:"logo-dark"`
	Favicon     string       `yaml:"favicon"`
	SocialImage string       `yaml:"social-image"`
	Media       []mediaEntry `yaml:"media"`
	Nav         []navSection `yaml:"nav"`
}

type mediaEntry struct {
	Src     string `yaml:"src"`
	Caption string `yaml:"caption"`
	Alt     string `yaml:"alt"`
}

type navSection struct {
	Section string     `yaml:"section"`
	Groups  []navGroup `yaml:"groups"`
}

type navGroup struct {
	Group string   `yaml:"group"`
	Pages []string `yaml:"pages"`
}

type pageFrontMatter struct {
	Title   string `yaml:"title"`
	Product string `yaml:"product"`
	Order   int    `yaml:"order"`
	Install bool   `yaml:"install"`
}

// CheckAssetsAndNav validates docs/user/docs.yml against the user documentation standard
// and wyrd.foo publishing contract, including per-listed-asset used-asset enforcement.
func CheckAssetsAndNav(repoRoot string) error {
	dir := filepath.Join(repoRoot, "docs", "user")
	raw, err := os.ReadFile(filepath.Join(dir, "docs.yml"))
	if err != nil {
		return fmt.Errorf("read docs/user/docs.yml: %w", err)
	}
	var manifest docsManifest
	if err := yaml.Unmarshal(raw, &manifest); err != nil {
		return fmt.Errorf("parse docs/user/docs.yml: %w", err)
	}
	if manifest.SchemaVersion != 1 {
		return fmt.Errorf("docs.yml schemaVersion = %d, want 1", manifest.SchemaVersion)
	}
	product, ok := manifest.Products["dcbuild"]
	if !ok {
		return fmt.Errorf("docs.yml missing products.dcbuild")
	}

	var errs []string
	listedSet := make(map[string]bool, len(manifest.Assets))
	for _, asset := range manifest.Assets {
		if listedSet[asset] {
			errs = append(errs, fmt.Sprintf("duplicate entry in docs.yml assets: %s", asset))
		}
		listedSet[asset] = true
	}

	productFieldAssets := map[string]bool{}
	for _, val := range []string{product.Logo, product.LogoDark, product.Favicon, product.SocialImage} {
		if val != "" {
			productFieldAssets[val] = true
		}
	}
	for _, m := range product.Media {
		if m.Src != "" {
			productFieldAssets[m.Src] = true
		}
	}

	pages, err := listMarkdownPages(dir)
	if err != nil {
		return err
	}

	pageLinkedAssets := map[string]bool{}
	pageReferencedAssets := map[string]bool{}
	pageLiteralAssets := map[string]bool{}

	for _, page := range pages {
		body, err := readLF(page)
		if err != nil {
			return err
		}
		rendered := stripHTMLComments(body)
		links := extractMarkdownLinks(body)
		record := func(target string, kind targetKind) {
			if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "#") {
				return
			}
			rel, _, _ := strings.Cut(target, "#")
			if rel == "" || strings.HasSuffix(strings.ToLower(rel), ".md") {
				return
			}
			resolved := filepath.Clean(filepath.Join(filepath.Dir(page), filepath.FromSlash(rel)))
			stripped, err := filepath.Rel(dir, resolved)
			if err != nil || strings.HasPrefix(stripped, "..") {
				return
			}
			normalized := filepath.ToSlash(stripped)
			pageReferencedAssets[normalized] = true
			validUse := false
			switch kind {
			case kindLink:
				validUse = true
			case kindImage:
				validUse = isImageAsset(normalized)
			case kindOther:
				validUse = false
			}
			if !validUse {
				return
			}
			pageLinkedAssets[normalized] = true
			expectedRel, err := filepath.Rel(filepath.Dir(page), filepath.Join(dir, filepath.FromSlash(normalized)))
			if err == nil {
				expectedLiteral := filepath.ToSlash(expectedRel)
				if rel == expectedLiteral && strings.Contains(rendered, expectedLiteral) {
					pageLiteralAssets[normalized] = true
				}
			}
		}
		for _, t := range links.RenderedLinks {
			record(t, kindLink)
		}
		for _, t := range links.RenderedImages {
			record(t, kindImage)
		}
		for _, t := range links.OtherTargets {
			record(t, kindOther)
		}
	}

	for _, asset := range manifest.Assets {
		full := filepath.Join(dir, filepath.FromSlash(asset))
		info, err := os.Stat(full)
		if err != nil || info.IsDir() {
			errs = append(errs, fmt.Sprintf("listed asset does not exist: %s", asset))
			continue
		}
		usedByField := productFieldAssets[asset]
		usedByPage := pageLinkedAssets[asset]
		if !usedByField && !usedByPage {
			errs = append(errs, fmt.Sprintf("listed asset is neither linked from an owning page nor named by a product field: %s", asset))
		} else if !usedByField && !pageLiteralAssets[asset] {
			errs = append(errs, fmt.Sprintf("listed asset is linked only via a non-literal path that wyrd.foo usedAssets would omit: %s", asset))
		}
	}

	for asset := range productFieldAssets {
		if !listedSet[asset] {
			errs = append(errs, fmt.Sprintf("product-field asset missing from docs.yml assets: %s", asset))
		}
	}
	for asset := range pageReferencedAssets {
		if !listedSet[asset] {
			errs = append(errs, fmt.Sprintf("page-referenced local asset missing from docs.yml assets: %s", asset))
		}
	}

	examplesDir := filepath.Join(dir, "examples")
	if entries, err := os.ReadDir(examplesDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			rel := "examples/" + e.Name()
			if !listedSet[rel] {
				errs = append(errs, fmt.Sprintf("example file missing from docs.yml assets: %s", rel))
			}
		}
	}

	allowedSections := map[string]bool{"Users": true, "Developers": true, "Administration": true, "References": true}
	allowedGroups := map[string]bool{"Tutorials": true, "How-to guides": true, "Explanation": true, "References": true}

	seenNav := map[string]bool{}
	for _, sec := range product.Nav {
		if !allowedSections[sec.Section] {
			errs = append(errs, fmt.Sprintf("unexpected nav section: %s", sec.Section))
		}
		if len(sec.Groups) == 0 {
			errs = append(errs, fmt.Sprintf("empty nav section: %s", sec.Section))
		}
		for _, grp := range sec.Groups {
			if !allowedGroups[grp.Group] {
				errs = append(errs, fmt.Sprintf("unexpected nav group under %s: %s", sec.Section, grp.Group))
			}
			if len(grp.Pages) == 0 {
				errs = append(errs, fmt.Sprintf("empty nav group: %s/%s", sec.Section, grp.Group))
			}
			for _, slug := range grp.Pages {
				if seenNav[slug] {
					errs = append(errs, fmt.Sprintf("page listed more than once in nav: %s", slug))
				}
				seenNav[slug] = true
			}
		}
	}

	slugFiles := map[string]string{}
	for _, page := range pages {
		base := filepath.Base(page)
		slug := strings.TrimSuffix(base, ".md")
		lower := strings.ToLower(slug)
		if lower == "index" || lower == "changelog" {
			errs = append(errs, fmt.Sprintf("reserved page slug: %s", base))
		}
		if prev, exists := slugFiles[slug]; exists {
			errs = append(errs, fmt.Sprintf("duplicate page slug %q: %s and %s", slug, prev, page))
		}
		slugFiles[slug] = page

		if !seenNav[slug] {
			errs = append(errs, fmt.Sprintf("page missing from docs.yml nav: %s.md", slug))
		}
		body, err := readLF(page)
		if err != nil {
			return err
		}
		if !strings.HasPrefix(body, "---\n") {
			errs = append(errs, fmt.Sprintf("%s: missing YAML front matter", base))
			continue
		}
		endIdx := strings.Index(body[4:], "\n---\n")
		if endIdx < 0 {
			errs = append(errs, fmt.Sprintf("%s: unterminated YAML front matter", base))
			continue
		}
		var fm pageFrontMatter
		if err := yaml.Unmarshal([]byte(body[4:4+endIdx]), &fm); err != nil {
			errs = append(errs, fmt.Sprintf("%s: invalid YAML front matter: %v", base, err))
			continue
		}
		if fm.Product != "dcbuild" {
			errs = append(errs, fmt.Sprintf("%s: product = %q, want \"dcbuild\"", base, fm.Product))
		}
		if strings.TrimSpace(fm.Title) == "" {
			errs = append(errs, fmt.Sprintf("%s: missing title in front matter", base))
		}
	}

	for slug := range seenNav {
		if _, ok := slugFiles[slug]; !ok {
			errs = append(errs, fmt.Sprintf("nav references missing page: %s.md", slug))
		}
	}

	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("asset/nav errors:\n%s", strings.Join(errs, "\n"))
	}
	return nil
}

// CheckExamples validates every downloadable JSON/JSONC devcontainer example under
// docs/user/examples/ against pkg/spec.Load and ValidateSource, and verifies that
// getting-started.md's embedded JSON matches examples/minimal-devcontainer.json.
func CheckExamples(repoRoot string) error {
	dir := filepath.Join(repoRoot, "docs", "user")
	examplesDir := filepath.Join(dir, "examples")
	entries, err := os.ReadDir(examplesDir)
	if err != nil {
		return fmt.Errorf("read docs/user/examples: %w", err)
	}
	jsonCount := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		jsonCount++
		path := filepath.Join(examplesDir, e.Name())
		dc, err := spec.Load(path)
		if err != nil {
			return fmt.Errorf("example %s failed spec.Load: %w", e.Name(), err)
		}
		if err := dc.ValidateSource(); err != nil {
			return fmt.Errorf("example %s failed ValidateSource: %w", e.Name(), err)
		}
		if df := dc.DockerfileFile(); df != "" {
			if info, err := os.Stat(df); err != nil || info.IsDir() {
				return fmt.Errorf("example %s references missing Dockerfile %q", e.Name(), dc.DockerfilePath())
			}
		}
		for _, cf := range dc.ComposeFiles() {
			if info, err := os.Stat(cf); err != nil || info.IsDir() {
				return fmt.Errorf("example %s references missing Compose file %q", e.Name(), cf)
			}
		}
	}
	if jsonCount == 0 {
		return fmt.Errorf("no downloadable .json examples found in docs/user/examples/")
	}

	minExample, err := readLF(filepath.Join(examplesDir, "minimal-devcontainer.json"))
	if err != nil {
		return fmt.Errorf("read minimal-devcontainer.json: %w", err)
	}
	gettingStarted, err := readLF(filepath.Join(dir, "getting-started.md"))
	if err != nil {
		return fmt.Errorf("read getting-started.md: %w", err)
	}
	wantJSON := strings.TrimSpace(minExample)
	matched := false
	for _, blk := range extractFencedBlocks(gettingStarted, "json") {
		if strings.TrimSpace(blk) == wantJSON {
			matched = true
			break
		}
	}
	if !matched {
		for _, blk := range extractFencedBlocks(gettingStarted, "sh") {
			if strings.Contains(blk, wantJSON) {
				matched = true
				break
			}
		}
	}
	if !matched {
		return fmt.Errorf("getting-started.md embedded JSON drifted from examples/minimal-devcontainer.json")
	}
	return nil
}

// CheckResultFields scans pkg/cli/*.go for every `a.result["<key>"]` assignment
// and verifies bidirectional agreement with the JSON result fields table and
// envelope documentation in docs/user/command-line.md.
func CheckResultFields(repoRoot string) error {
	cliDir := filepath.Join(repoRoot, "pkg", "cli")
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, cliDir, func(fi fs.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		return fmt.Errorf("parse pkg/cli: %w", err)
	}
	emitted := map[string]bool{}
	for name, pkgAST := range pkgs {
		if strings.HasSuffix(name, "_test") {
			continue
		}
		for _, file := range pkgAST.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				idx, ok := n.(*ast.IndexExpr)
				if !ok {
					return true
				}
				sel, ok := idx.X.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "result" {
					return true
				}
				lit, ok := idx.Index.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				if key, err := strconv.Unquote(lit.Value); err == nil && key != "" {
					emitted[key] = true
				}
				return true
			})
		}
	}
	if len(emitted) == 0 {
		return fmt.Errorf("no a.result keys extracted from pkg/cli")
	}
	cliDoc, err := readLF(filepath.Join(repoRoot, "docs", "user", "command-line.md"))
	if err != nil {
		return fmt.Errorf("read docs/user/command-line.md: %w", err)
	}
	documented, err := extractDocumentedResultFields(cliDoc)
	if err != nil {
		return err
	}
	var missing, stale []string
	for key := range emitted {
		if !documented[key] {
			missing = append(missing, key)
		}
	}
	for key := range documented {
		if !emitted[key] {
			stale = append(stale, key)
		}
	}
	sort.Strings(missing)
	sort.Strings(stale)
	var errs []string
	if len(missing) > 0 {
		errs = append(errs, fmt.Sprintf("missing emitted CLI result keys: %s", strings.Join(missing, ", ")))
	}
	if len(stale) > 0 {
		errs = append(errs, fmt.Sprintf("documented CLI result keys no longer emitted: %s", strings.Join(stale, ", ")))
	}
	if len(errs) > 0 {
		return fmt.Errorf("docs/user/command-line.md result field drift: %s", strings.Join(errs, "; "))
	}
	return nil
}

var inlineBacktickRe = regexp.MustCompile("`([^`\n]+)`")

// extractDocumentedResultFields extracts every JSON result key documented in
// the envelope paragraph (`outcome`, `message`, `description`) and in the
// `| Command | Result fields | Notes |` table of docs/user/command-line.md.
func extractDocumentedResultFields(cliDoc string) (map[string]bool, error) {
	fields := map[string]bool{}
	for _, envKey := range []string{"outcome", "message", "description"} {
		if strings.Contains(cliDoc, "`"+envKey+"`") {
			fields[envKey] = true
		}
	}
	lines := strings.Split(cliDoc, "\n")
	inTable := false
	foundTable := false
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if trim == "| Command | Result fields | Notes |" {
			inTable = true
			foundTable = true
			continue
		}
		if !inTable {
			continue
		}
		if !strings.HasPrefix(trim, "|") {
			break
		}
		if strings.HasPrefix(trim, "| ---") {
			continue
		}
		cols := strings.Split(strings.Trim(trim, "|"), "|")
		if len(cols) < 2 {
			continue
		}
		for _, m := range inlineBacktickRe.FindAllStringSubmatch(cols[1], -1) {
			key := strings.TrimSpace(m[1])
			if key != "" {
				fields[key] = true
			}
		}
	}
	if !foundTable {
		return nil, fmt.Errorf("docs/user/command-line.md is missing the `| Command | Result fields | Notes |` table")
	}
	return fields, nil
}

// ExtractGoTutorialCode returns the main Go code block from docs/user/go-library-tutorial.md.
func ExtractGoTutorialCode(repoRoot string) (string, error) {
	body, err := readLF(filepath.Join(repoRoot, "docs", "user", "go-library-tutorial.md"))
	if err != nil {
		return "", err
	}
	blocks := extractFencedBlocks(body, "go")
	for _, blk := range blocks {
		if strings.Contains(blk, "package main") {
			return blk, nil
		}
	}
	return "", fmt.Errorf("docs/user/go-library-tutorial.md has no `go` code block containing `package main`")
}

// ---------------------------------------------------------------------------
// Markdown link, heading, and fence extraction
// ---------------------------------------------------------------------------

type targetKind int

const (
	kindLink targetKind = iota
	kindImage
	kindOther
)

type markdownLinks struct {
	AllTargets     []string
	RenderedLinks  []string
	RenderedImages []string
	OtherTargets   []string
	UnresolvedRefs []string
	Malformed      []string
}

var (
	refDefRe    = regexp.MustCompile(`^[ ]{0,3}\[([^\]]+)\]:[ \t]*(.+)$`)
	bareURLRe   = regexp.MustCompile(`https?://[^\s<>()"\x60]+`)
	htmlTagRe   = regexp.MustCompile(`(?i)<([a-z][a-z0-9-]*)(\s[^>]*?)?>`)
	htmlAttrRe  = regexp.MustCompile(`(?i)\b(href|src)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>` + "`" + `]+))`)
	headingRe   = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*#*\s*$`)
	slugStripRe = regexp.MustCompile(`[^\p{L}\p{N}\s-]`)
)

func listMarkdownPages(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		if filepath.ToSlash(rel) == "CHANGELOG.md" {
			return nil
		}
		out = append(out, path)
		return nil
	})
	sort.Strings(out)
	return out, err
}

func readLF(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n"), nil
}

func stripFrontMatter(body string) string {
	if !strings.HasPrefix(body, "---\n") {
		return body
	}
	idx := strings.Index(body[4:], "\n---\n")
	if idx < 0 {
		return body
	}
	return body[4+idx+5:]
}

func stripHTMLComments(s string) string {
	var out strings.Builder
	for {
		start := strings.Index(s, "<!--")
		if start < 0 {
			out.WriteString(s)
			break
		}
		out.WriteString(s[:start])
		end := strings.Index(s[start+4:], "-->")
		if end < 0 {
			break
		}
		// Preserve newlines so line structure stays intact.
		for range strings.Count(s[start:start+4+end+3], "\n") {
			out.WriteByte('\n')
		}
		s = s[start+4+end+3:]
	}
	return out.String()
}

func headingAnchors(body string) map[string]bool {
	text := stripHTMLComments(stripFrontMatter(body))
	anchors := map[string]bool{}
	counts := map[string]int{}
	inFence := false
	for _, line := range strings.Split(text, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		m := headingRe.FindStringSubmatch(trim)
		if m == nil {
			continue
		}
		base := githubSlug(m[2])
		if base == "" {
			continue
		}
		if n := counts[base]; n == 0 {
			anchors[base] = true
		} else {
			anchors[fmt.Sprintf("%s-%d", base, n)] = true
		}
		counts[base]++
	}
	return anchors
}

func githubSlug(heading string) string {
	// Strip inline code backticks and markdown link formatting `[text](url)` -> `text`.
	s := heading
	for {
		open := strings.Index(s, "[")
		if open < 0 {
			break
		}
		mid := strings.Index(s[open:], "](")
		if mid < 0 {
			break
		}
		closeIdx := strings.Index(s[open+mid+2:], ")")
		if closeIdx < 0 {
			break
		}
		s = s[:open] + s[open+1:open+mid] + s[open+mid+2+closeIdx+1:]
	}
	s = strings.ReplaceAll(s, "`", "")
	s = strings.ToLower(strings.TrimSpace(s))
	s = slugStripRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, " ", "-")
	return s
}

func extractFencedBlocks(body, lang string) []string {
	var out []string
	var cur []string
	inFence := false
	matched := false
	for _, line := range strings.Split(stripFrontMatter(body), "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") {
			if !inFence {
				inFence = true
				info := strings.TrimSpace(strings.TrimPrefix(trim, "```"))
				tag := strings.Fields(info)
				matched = len(tag) > 0 && strings.EqualFold(tag[0], lang)
				cur = nil
			} else {
				if matched {
					out = append(out, strings.Join(cur, "\n"))
				}
				inFence = false
				matched = false
			}
			continue
		}
		if inFence && matched {
			cur = append(cur, line)
		}
	}
	return out
}

func extractMarkdownLinks(body string) markdownLinks {
	var res markdownLinks
	text := stripHTMLComments(stripFrontMatter(body))
	lines := strings.Split(text, "\n")

	// Pass 1: collect reference link definitions outside code fences.
	refDefs := map[string]string{}
	inFence := false
	var proseLines []string
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if m := refDefRe.FindStringSubmatch(line); m != nil {
			label := strings.ToLower(normalizeProse(m[1]))
			dest := parseRefDest(m[2])
			if dest != "" {
				refDefs[label] = dest
				res.AllTargets = append(res.AllTargets, dest)
			} else {
				res.Malformed = append(res.Malformed, strings.TrimSpace(line))
			}
			continue
		}
		proseLines = append(proseLines, line)
	}

	// Pass 2: parse inline links, images, reference links, HTML tags, and bare URLs.
	for _, line := range proseLines {
		cleaned := stripInlineCode(line)
		parseInlineLine(cleaned, refDefs, &res)

		for _, m := range htmlTagRe.FindAllStringSubmatch(cleaned, -1) {
			tag := strings.ToLower(m[1])
			attrs := m[2]
			for _, am := range htmlAttrRe.FindAllStringSubmatch(attrs, -1) {
				attr := strings.ToLower(am[1])
				val := am[2]
				if val == "" {
					val = am[3]
				}
				if val == "" {
					val = am[4]
				}
				if val == "" {
					continue
				}
				res.AllTargets = append(res.AllTargets, val)
				switch {
				case tag == "a" && attr == "href":
					res.RenderedLinks = append(res.RenderedLinks, val)
				case tag == "img" && attr == "src":
					res.RenderedImages = append(res.RenderedImages, val)
				default:
					res.OtherTargets = append(res.OtherTargets, val)
				}
			}
		}

		for _, raw := range bareURLRe.FindAllString(cleaned, -1) {
			trimmed := strings.TrimRight(raw, ".,;:!?")
			res.AllTargets = append(res.AllTargets, trimmed)
		}
	}

	return res
}

func parseRefDest(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "<") {
		end := strings.Index(s, ">")
		if end < 0 {
			return ""
		}
		return s[1:end]
	}
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func stripInlineCode(line string) string {
	var out strings.Builder
	i := 0
	for i < len(line) {
		if line[i] != '`' {
			out.WriteByte(line[i])
			i++
			continue
		}
		ticks := 0
		for i+ticks < len(line) && line[i+ticks] == '`' {
			ticks++
		}
		delim := strings.Repeat("`", ticks)
		closeIdx := strings.Index(line[i+ticks:], delim)
		if closeIdx < 0 {
			out.WriteString(delim)
			i += ticks
			continue
		}
		out.WriteByte(' ')
		i = i + ticks + closeIdx + ticks
	}
	return out.String()
}

func parseInlineLine(line string, refDefs map[string]string, res *markdownLinks) {
	i := 0
	for i < len(line) {
		if line[i] == '\\' && i+1 < len(line) {
			i += 2
			continue
		}
		isImage := false
		start := i
		if line[i] == '!' && i+1 < len(line) && line[i+1] == '[' {
			isImage = true
			i += 2
		} else if line[i] == '[' {
			i++
		} else {
			if line[i] == ']' && i+1 < len(line) && line[i+1] == '(' {
				res.Malformed = append(res.Malformed, strings.TrimSpace(line))
			}
			i++
			continue
		}
		// Find matching closing ']'.
		depth := 1
		labelStart := i
		for i < len(line) && depth > 0 {
			if line[i] == '\\' && i+1 < len(line) {
				i += 2
				continue
			}
			if line[i] == '[' {
				depth++
			} else if line[i] == ']' {
				depth--
				if depth == 0 {
					break
				}
			}
			i++
		}
		if depth != 0 {
			i = start + 1
			continue
		}
		label := line[labelStart:i]
		i++ // consume ']'

		if i < len(line) && line[i] == '(' {
			dest, consumed, ok := parseInlineDest(line[i+1:])
			if !ok {
				res.Malformed = append(res.Malformed, strings.TrimSpace(line[start:]))
				i++
				continue
			}
			res.AllTargets = append(res.AllTargets, dest)
			if isImage {
				res.RenderedImages = append(res.RenderedImages, dest)
			} else {
				res.RenderedLinks = append(res.RenderedLinks, dest)
			}
			i = i + 1 + consumed
			continue
		}

		if i < len(line) && line[i] == '[' {
			endRef := strings.IndexByte(line[i+1:], ']')
			if endRef >= 0 {
				refLabel := strings.TrimSpace(line[i+1 : i+1+endRef])
				if refLabel == "" {
					refLabel = label
				}
				key := strings.ToLower(normalizeProse(refLabel))
				if dest, ok := refDefs[key]; ok {
					res.AllTargets = append(res.AllTargets, dest)
					if isImage {
						res.RenderedImages = append(res.RenderedImages, dest)
					} else {
						res.RenderedLinks = append(res.RenderedLinks, dest)
					}
				} else {
					res.UnresolvedRefs = append(res.UnresolvedRefs, refLabel)
				}
				i = i + 1 + endRef + 1
				continue
			}
		}

		// Shortcut reference link `[label]` only when defined.
		key := strings.ToLower(normalizeProse(label))
		if dest, ok := refDefs[key]; ok {
			res.AllTargets = append(res.AllTargets, dest)
			if isImage {
				res.RenderedImages = append(res.RenderedImages, dest)
			} else {
				res.RenderedLinks = append(res.RenderedLinks, dest)
			}
		}
	}
}

func parseInlineDest(s string) (string, int, bool) {
	j := 0
	for j < len(s) && (s[j] == ' ' || s[j] == '\t') {
		j++
	}
	if j >= len(s) {
		return "", 0, false
	}
	var dest string
	if s[j] == '<' {
		j++
		start := j
		for j < len(s) && s[j] != '>' {
			if s[j] == '\\' && j+1 < len(s) {
				j += 2
				continue
			}
			j++
		}
		if j >= len(s) {
			return "", 0, false
		}
		dest = s[start:j]
		j++ // consume '>'
	} else {
		start := j
		parens := 0
		for j < len(s) {
			c := s[j]
			if c == ' ' || c == '\t' {
				break
			}
			if c == '\\' && j+1 < len(s) {
				j += 2
				continue
			}
			if c == '(' {
				parens++
			} else if c == ')' {
				if parens == 0 {
					break
				}
				parens--
			}
			j++
		}
		if parens != 0 {
			return "", 0, false
		}
		dest = s[start:j]
	}
	if dest == "" {
		return "", 0, false
	}
	for j < len(s) && (s[j] == ' ' || s[j] == '\t') {
		j++
	}
	if j < len(s) && s[j] == ')' {
		return dest, j + 1, true
	}
	// Optional title ("..." or '...')
	if j < len(s) && (s[j] == '"' || s[j] == '\'') {
		q := s[j]
		j++
		for j < len(s) && s[j] != q {
			if s[j] == '\\' && j+1 < len(s) {
				j += 2
				continue
			}
			j++
		}
		if j >= len(s) {
			return "", 0, false
		}
		j++ // consume closing quote
		for j < len(s) && (s[j] == ' ' || s[j] == '\t') {
			j++
		}
		if j < len(s) && s[j] == ')' {
			return dest, j + 1, true
		}
	}
	return "", 0, false
}

func isImageAsset(rel string) bool {
	ext := strings.ToLower(filepath.Ext(rel))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp":
		return true
	default:
		return false
	}
}

func isDesignDocumentURL(target string) bool {
	lower := strings.ToLower(target)
	withoutFrag, _, _ := strings.Cut(lower, "#")
	withoutQuery, _, _ := strings.Cut(withoutFrag, "?")

	if pos := strings.Index(withoutQuery, "/docs/"); pos >= 0 {
		after := withoutQuery[pos+len("/docs/"):]
		isOwnRepo := (!strings.HasPrefix(withoutQuery, "http://") && !strings.HasPrefix(withoutQuery, "https://")) ||
			strings.Contains(withoutQuery, "wyrd-company/devcontainer-builder/")
		if isOwnRepo && !strings.HasPrefix(after, "user/") && after != "user" {
			return true
		}
	}
	if after, ok := strings.CutPrefix(withoutQuery, "docs/"); ok {
		if !strings.HasPrefix(after, "user/") && after != "user" {
			return true
		}
	}
	if strings.HasPrefix(withoutQuery, "../") {
		for _, segment := range []string{"/ideas/", "/concepts/", "/jobs/", "/personas/", "/domain-models/", "/specifications/", "/technical-designs/", "/features/", "/behaviors/", "/spikes/", "/decisions/", "/assumptions/", "/risks/", "/terms/", "/audits/", "/runbooks/", "/designs/", "/design/", "/specs/", "/plans/", "/adr/", "/adrs/", "/rfcs/", "/rfc/"} {
			if strings.Contains("/"+withoutQuery, segment) {
				return true
			}
		}
	}

	isSourceHost := strings.HasPrefix(withoutQuery, "https://github.com/") ||
		strings.HasPrefix(withoutQuery, "http://github.com/") ||
		strings.HasPrefix(withoutQuery, "https://raw.githubusercontent.com/") ||
		strings.HasPrefix(withoutQuery, "https://gitlab.com/") ||
		strings.HasPrefix(withoutQuery, "https://bitbucket.org/")
	if isSourceHost {
		if strings.HasSuffix(withoutQuery, "/design.md") {
			return true
		}
		for _, segment := range []string{
			"/docs/ideas",
			"/docs/concepts",
			"/docs/jobs",
			"/docs/personas",
			"/docs/domain-models",
			"/docs/specifications",
			"/docs/technical-designs",
			"/docs/features",
			"/docs/behaviors",
			"/docs/spikes",
			"/docs/decisions",
			"/docs/assumptions",
			"/docs/risks",
			"/docs/terms",
			"/docs/audits",
			"/docs/runbooks",
			"/docs/designs",
			"/docs/design",
			"/docs/specs",
			"/docs/plans",
			"/docs/adr",
			"/docs/adrs",
			"/docs/rfcs",
			"/docs/rfc",
		} {
			if strings.HasSuffix(withoutQuery, segment) || strings.Contains(withoutQuery, segment+"/") {
				return true
			}
		}
	}
	return false
}
