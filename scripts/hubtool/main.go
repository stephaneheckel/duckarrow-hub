package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	maxPackUncompressedBytes = 50 * 1024 * 1024 // 50 MB
	maxPreviewBytes          = 500 * 1024       // 500 KB
)

type AuthorsConfig struct {
	RequireVerifiedAuthor bool                   `yaml:"require_verified_author"`
	Authors               map[string]AuthorEntry `yaml:"authors"`
}

type AuthorEntry struct {
	Name string `yaml:"name"`
	Tier string `yaml:"tier"` // official | verified_partner
	URL  string `yaml:"url"`
}

type DuckpackManifest struct {
	SchemaVersion       int                  `yaml:"schema_version"`
	ID                  string               `yaml:"id"`
	Name                string               `yaml:"name"`
	Version             string               `yaml:"version"`
	Author              string               `yaml:"author"`
	AuthorHandle        string               `yaml:"author_handle"`
	License             string               `yaml:"license"`
	Category            string               `yaml:"category"`
	Tags                []string             `yaml:"tags"`
	OfflineReady        bool                 `yaml:"offline_ready"`
	MinDuckArrowVersion string               `yaml:"min_duckarrow_version"`
	Summary             string               `yaml:"summary"`
	Entrypoints         []string             `yaml:"entrypoints"`
	RequiredConnections []RequiredConnection `yaml:"required_connections"`
	Bootstrap           *BootstrapConfig     `yaml:"bootstrap,omitempty"`
	Security            *SecurityConfig      `yaml:"security,omitempty"`
}

type RequiredConnection struct {
	ID              string         `yaml:"id" json:"id"`
	Kind            string         `yaml:"kind" json:"kind"`
	Required        bool           `yaml:"required" json:"required"`
	Description     string         `yaml:"description" json:"description"`
	SetupGuide      string         `yaml:"setup_guide,omitempty" json:"setup_guide,omitempty"`
	SuggestedFields map[string]any `yaml:"suggested_fields,omitempty" json:"suggested_fields,omitempty"`
}

type BootstrapConfig struct {
	Optional    bool   `yaml:"optional" json:"optional"`
	Description string `yaml:"description" json:"description"`
	Workflow    string `yaml:"workflow,omitempty" json:"workflow,omitempty"`
	SetupSQL    string `yaml:"setup_sql,omitempty" json:"setup_sql,omitempty"`
}

type SecurityConfig struct {
	ContainsPython        bool `yaml:"contains_python" json:"contains_python"`
	ContainsShell         bool `yaml:"contains_shell" json:"contains_shell"`
	ContainsCustomPlugins bool `yaml:"contains_custom_plugins" json:"contains_custom_plugins"`
}

type HubIndex struct {
	SchemaVersion int             `json:"schema_version"`
	HubName       string          `json:"hub_name"`
	UpdatedAt     string          `json:"updated_at"`
	PublicKey     string          `json:"public_key,omitempty"`
	Submit        SubmitConfig    `json:"submit"`
	Packages      []HubIndexEntry `json:"packages"`
}

type SubmitConfig struct {
	Type string `json:"type"` // github_pr | http_post | none
	URL  string `json:"url,omitempty"`
}

type HubIndexEntry struct {
	ID                     string   `json:"id"`
	Name                   string   `json:"name"`
	Version                string   `json:"version"`
	Author                 string   `json:"author"`
	AuthorHandle           string   `json:"author_handle,omitempty"`
	TrustTier              string   `json:"trust_tier"` // official | verified_partner | community
	License                string   `json:"license,omitempty"`
	Category               string   `json:"category"`
	Tags                   []string `json:"tags"`
	Summary                string   `json:"summary"`
	OfflineReady           bool     `json:"offline_ready"`
	MinDuckArrowVersion    string   `json:"min_duckarrow_version,omitempty"`
	RequiredKinds          []string `json:"required_kinds"`
	SizeBytes              int64    `json:"size_bytes"`
	PreviewURL             string   `json:"preview_url,omitempty"`
	ReadmeURL              string   `json:"readme_url,omitempty"`
	DownloadURL            string   `json:"download_url"`
	SHA256                 string   `json:"sha256"`
	ContainsExecutableCode bool     `json:"contains_executable_code"`
}

var (
	validIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)
	secretRes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)-----BEGIN [A-Z ]*PRIVATE KEY-----`),
		regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9_]{20,}\b`),
		regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}\b`),
		regexp.MustCompile(`\bAIza[0-9A-Za-z\-_]{30,}\b`),
		regexp.MustCompile(`(?i)"(password|api_key|auth_token|secret_access_key|bearer_token|private_key)"\s*:\s*"([^"${][^"]{7,})"`),
	}
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: hubtool <validate|build> [flags]\n")
		os.Exit(2)
	}
	sub := os.Args[1]
	switch sub {
	case "validate":
		cmdValidate(os.Args[2:])
	case "build":
		cmdBuild(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", sub)
		os.Exit(2)
	}
}

func cmdValidate(args []string) {
	fsFlags := flag.NewFlagSet("validate", flag.ExitOnError)
	rootDir := fsFlags.String("root", ".", "repository root directory")
	packsDirFlag := fsFlags.String("packs-dir", "", "optional override path to packs/ directory (for safe PR inspection)")
	prAuthor := fsFlags.String("pr-author", "", "GitHub username of PR author (optional)")
	_ = fsFlags.Parse(args)

	authors := loadAuthors(*rootDir)

	if *prAuthor != "" && authors.RequireVerifiedAuthor {
		handle := strings.ToLower(strings.TrimSpace(*prAuthor))
		if _, ok := findAuthor(authors, handle); !ok {
			fatalf("PR author %q is not an approved DuckArrow Hub author. Ask the hub maintainer to add your GitHub handle to HUB_VERIFIED_AUTHORS.", *prAuthor)
		}
		fmt.Printf("OK: PR author %q is verified\n", *prAuthor)
	}

	packsDir := filepath.Join(*rootDir, "packs")
	if strings.TrimSpace(*packsDirFlag) != "" {
		packsDir = strings.TrimSpace(*packsDirFlag)
	}
	packDirs, err := listPackDirs(packsDir)
	if err != nil {
		fatalf("failed to list packs/: %v", err)
	}

	if len(packDirs) == 0 {
		fmt.Println("OK: 0 packs in packs/ (empty hub is valid)")
		return
	}

	var failures []string
	for _, dir := range packDirs {
		id := filepath.Base(dir)
		if _, _, err := validatePack(dir, id); err != nil {
			failures = append(failures, fmt.Sprintf("pack %q: %v", id, err))
		} else {
			fmt.Printf("OK: pack %q validated\n", id)
		}
	}

	if len(failures) > 0 {
		for _, f := range failures {
			fmt.Fprintf(os.Stderr, "FAIL: %s\n", f)
		}
		os.Exit(1)
	}
	fmt.Printf("ALL PASS: %d pack(s) validated.\n", len(packDirs))
}

func cmdBuild(args []string) {
	fsFlags := flag.NewFlagSet("build", flag.ExitOnError)
	rootDir := fsFlags.String("root", ".", "repository root directory")
	outDir := fsFlags.String("out", "dist", "output directory for GitHub Pages")
	baseURL := fsFlags.String("base-url", "https://stephaneheckel.github.io/duckarrow-hub", "public base URL of the hub")
	submitURL := fsFlags.String("submit-url", "https://github.com/stephaneheckel/duckarrow-hub/pulls", "submission PR URL")
	hubName := fsFlags.String("hub-name", "DuckArrow Official Hub", "display name of the hub")
	_ = fsFlags.Parse(args)

	authors := loadAuthors(*rootDir)

	pubKey := strings.TrimSpace(readOptionalFile(filepath.Join(*rootDir, "public_key.txt")))
	base := strings.TrimRight(*baseURL, "/")

	if err := os.RemoveAll(*outDir); err != nil {
		fatalf("failed to clean %s: %v", *outDir, err)
	}
	if err := os.MkdirAll(filepath.Join(*outDir, "packs"), 0755); err != nil {
		fatalf("failed to create %s/packs: %v", *outDir, err)
	}

	// Copy static gallery site/* -> dist/
	siteDir := filepath.Join(*rootDir, "site")
	if _, err := os.Stat(siteDir); err == nil {
		if err := copyDir(siteDir, *outDir); err != nil {
			fatalf("failed to copy site/: %v", err)
		}
	}
	if pubKey != "" {
		if err := os.WriteFile(filepath.Join(*outDir, "public_key.txt"), []byte(pubKey+"\n"), 0644); err != nil {
			fatalf("failed to write public_key.txt: %v", err)
		}
	}

	packDirs, err := listPackDirs(filepath.Join(*rootDir, "packs"))
	if err != nil {
		fatalf("failed to list packs/: %v", err)
	}

	entries := make([]HubIndexEntry, 0, len(packDirs))
	for _, dir := range packDirs {
		id := filepath.Base(dir)
		manifest, hasExecCode, err := validatePack(dir, id)
		if err != nil {
			fatalf("pack %q failed validation: %v", id, err)
		}

		packOutDir := filepath.Join(*outDir, "packs", id)
		if err := os.MkdirAll(packOutDir, 0755); err != nil {
			fatalf("mkdir %s: %v", packOutDir, err)
		}

		archiveName := id + ".duckpack.tar.gz"
		archivePath := filepath.Join(packOutDir, archiveName)
		sizeBytes, sumHex, err := buildTarGz(dir, archivePath)
		if err != nil {
			fatalf("archive %s: %v", id, err)
		}

		previewURL := ""
		if previewBytes, err := os.ReadFile(filepath.Join(dir, "preview.png")); err == nil {
			if err := os.WriteFile(filepath.Join(packOutDir, "preview.png"), previewBytes, 0644); err != nil {
				fatalf("write preview.png for %s: %v", id, err)
			}
			previewURL = fmt.Sprintf("%s/packs/%s/preview.png", base, id)
		}

		readmeURL := ""
		if readmeBytes, err := os.ReadFile(filepath.Join(dir, "README.md")); err == nil {
			if err := os.WriteFile(filepath.Join(packOutDir, "README.md"), readmeBytes, 0644); err != nil {
				fatalf("write README.md for %s: %v", id, err)
			}
			readmeURL = fmt.Sprintf("%s/packs/%s/README.md", base, id)
		}

		reqKindsSet := map[string]struct{}{}
		for _, rc := range manifest.RequiredConnections {
			if strings.TrimSpace(rc.Kind) != "" {
				reqKindsSet[strings.TrimSpace(rc.Kind)] = struct{}{}
			}
		}
		reqKinds := make([]string, 0, len(reqKindsSet))
		for k := range reqKindsSet {
			reqKinds = append(reqKinds, k)
		}
		sort.Strings(reqKinds)

		trustTier := resolveTrustTier(authors, manifest)

		tags := manifest.Tags
		if tags == nil {
			tags = []string{}
		}

		entries = append(entries, HubIndexEntry{
			ID:                     manifest.ID,
			Name:                   manifest.Name,
			Version:                manifest.Version,
			Author:                 manifest.Author,
			AuthorHandle:           manifest.AuthorHandle,
			TrustTier:              trustTier,
			License:                manifest.License,
			Category:               manifest.Category,
			Tags:                   tags,
			Summary:                manifest.Summary,
			OfflineReady:           manifest.OfflineReady,
			MinDuckArrowVersion:    manifest.MinDuckArrowVersion,
			RequiredKinds:          reqKinds,
			SizeBytes:              sizeBytes,
			PreviewURL:             previewURL,
			ReadmeURL:              readmeURL,
			DownloadURL:            fmt.Sprintf("%s/packs/%s/%s", base, id, archiveName),
			SHA256:                 sumHex,
			ContainsExecutableCode: hasExecCode,
		})
	}

	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })

	idx := HubIndex{
		SchemaVersion: 1,
		HubName:       *hubName,
		UpdatedAt:     time.Now().UTC().Format(time.RFC3339),
		PublicKey:     pubKey,
		Submit: SubmitConfig{
			Type: "github_pr",
			URL:  *submitURL,
		},
		Packages: entries,
	}

	idxBytes, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		fatalf("marshal index.json: %v", err)
	}
	idxBytes = append(idxBytes, '\n')

	idxPath := filepath.Join(*outDir, "index.json")
	if err := os.WriteFile(idxPath, idxBytes, 0644); err != nil {
		fatalf("write index.json: %v", err)
	}

	// Sign index.json with Ed25519 if HUB_ED25519_PRIVATE_KEY is present
	privKeyB64 := strings.TrimSpace(os.Getenv("HUB_ED25519_PRIVATE_KEY"))
	if privKeyB64 != "" {
		privBytes, err := base64.StdEncoding.DecodeString(privKeyB64)
		if err != nil || len(privBytes) != ed25519.PrivateKeySize {
			fatalf("invalid HUB_ED25519_PRIVATE_KEY (expected base64-encoded 64-byte Ed25519 private key)")
		}
		sig := ed25519.Sign(ed25519.PrivateKey(privBytes), idxBytes)
		sigB64 := base64.StdEncoding.EncodeToString(sig)
		if err := os.WriteFile(filepath.Join(*outDir, "index.json.sig"), []byte(sigB64+"\n"), 0644); err != nil {
			fatalf("write index.json.sig: %v", err)
		}
		fmt.Println("Signed index.json -> index.json.sig (Ed25519)")
	} else {
		fmt.Println("WARN: HUB_ED25519_PRIVATE_KEY not set; skipping index.json.sig")
	}

	fmt.Printf("Built hub in %s (%d package(s)).\n", *outDir, len(entries))
}

func validatePack(dir, folderID string) (*DuckpackManifest, bool, error) {
	if !validIDRe.MatchString(folderID) {
		return nil, false, fmt.Errorf("folder name %q must match ^[a-z0-9][a-z0-9_-]{1,63}$", folderID)
	}

	manifestBytes, err := os.ReadFile(filepath.Join(dir, "duckpack.yaml"))
	if err != nil {
		return nil, false, fmt.Errorf("missing duckpack.yaml: %w", err)
	}
	var m DuckpackManifest
	if err := yaml.Unmarshal(manifestBytes, &m); err != nil {
		return nil, false, fmt.Errorf("invalid duckpack.yaml: %w", err)
	}
	if m.SchemaVersion != 1 {
		return nil, false, fmt.Errorf("schema_version must be 1 (got %d)", m.SchemaVersion)
	}
	if m.ID != folderID {
		return nil, false, fmt.Errorf("duckpack.yaml id %q does not match folder name %q", m.ID, folderID)
	}
	if strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.Version) == "" || strings.TrimSpace(m.Author) == "" || strings.TrimSpace(m.Summary) == "" || strings.TrimSpace(m.Category) == "" {
		return nil, false, fmt.Errorf("name, version, author, category, and summary are required in duckpack.yaml")
	}
	if len(m.Entrypoints) == 0 {
		return nil, false, fmt.Errorf("entrypoints must list at least one workflow file")
	}

	readmeBytes, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil || len(bytes.TrimSpace(readmeBytes)) == 0 {
		return nil, false, fmt.Errorf("missing or empty README.md")
	}

	// Validate preview.png (PNG or WebP, <= 500 KB)
	previewBytes, err := os.ReadFile(filepath.Join(dir, "preview.png"))
	if err != nil {
		return nil, false, fmt.Errorf("missing preview.png (auto-captured during Export Package)")
	}
	if len(previewBytes) > maxPreviewBytes {
		return nil, false, fmt.Errorf("preview.png exceeds 500 KB limit (%d bytes)", len(previewBytes))
	}
	if !isPNGOrWebP(previewBytes) {
		return nil, false, fmt.Errorf("preview.png is not a valid PNG or WebP image")
	}

	// Walk all files: size cap, secret scan, executable-code detection
	var totalBytes int64
	hasExecCode := false
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlinks are forbidden in packs: %s", path)
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		totalBytes += info.Size()
		if totalBytes > maxPackUncompressedBytes {
			return fmt.Errorf("uncompressed pack exceeds 50 MB limit")
		}

		rel, _ := filepath.Rel(dir, path)
		relSlash := filepath.ToSlash(rel)
		lower := strings.ToLower(relSlash)

		if strings.HasPrefix(lower, "envs/") || strings.HasSuffix(lower, ".key") || strings.HasSuffix(lower, ".pem") {
			return fmt.Errorf("forbidden credential/env file in pack: %s", relSlash)
		}
		if strings.HasPrefix(lower, "plugins/") && strings.HasSuffix(lower, ".plugin.yaml") {
			hasExecCode = true
		}
		if strings.HasPrefix(lower, "scripts/") {
			hasExecCode = true
		}

		// Scan text files for accidental secret leaks
		if isTextExt(lower) && info.Size() <= 2*1024*1024 {
			raw, err := os.ReadFile(path)
			if err == nil {
				for _, re := range secretRes {
					if re.Match(raw) {
						return fmt.Errorf("potential hardcoded secret detected in %s (use env://VAR_NAME instead)", relSlash)
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}

	// Validate entrypoints are valid JSON workflows + contain a STICKY_NOTE + detect PYTHON_SCRIPT/SHELL_EXEC
	for _, ep := range m.Entrypoints {
		cleanEP := filepath.Clean(ep)
		if strings.HasPrefix(cleanEP, "..") || filepath.IsAbs(cleanEP) {
			return nil, false, fmt.Errorf("invalid entrypoint path: %s", ep)
		}
		raw, err := os.ReadFile(filepath.Join(dir, cleanEP))
		if err != nil {
			return nil, false, fmt.Errorf("missing entrypoint %s: %w", ep, err)
		}
		var wf struct {
			Nodes []struct {
				Type string `json:"type"`
			} `json:"nodes"`
			Notes []struct {
				Title string `json:"title"`
				Body  string `json:"body"`
			} `json:"notes"`
		}
		if err := json.Unmarshal(raw, &wf); err != nil {
			return nil, false, fmt.Errorf("entrypoint %s is not valid JSON: %w", ep, err)
		}
		hasStickyNote := len(wf.Notes) > 0
		for _, n := range wf.Nodes {
			t := strings.ToUpper(strings.TrimSpace(n.Type))
			if t == "STICKY_NOTE" {
				hasStickyNote = true
			}
			if t == "PYTHON_SCRIPT" || t == "SHELL_EXEC" {
				hasExecCode = true
			}
		}
		if !hasStickyNote {
			return nil, false, fmt.Errorf("entrypoint %s must include at least one Sticky Note (notes[]) describing the use case", ep)
		}
	}

	if m.Security != nil && (m.Security.ContainsPython || m.Security.ContainsShell || m.Security.ContainsCustomPlugins) {
		hasExecCode = true
	}

	return &m, hasExecCode, nil
}

func buildTarGz(srcDir, dstPath string) (int64, string, error) {
	var files []string
	err := filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		return 0, "", err
	}
	sort.Strings(files)

	outFile, err := os.Create(dstPath)
	if err != nil {
		return 0, "", err
	}
	defer outFile.Close()

	hasher := sha256.New()
	mw := io.MultiWriter(outFile, hasher)
	gz := gzip.NewWriter(mw)
	tw := tar.NewWriter(gz)

	for _, fpath := range files {
		rel, err := filepath.Rel(srcDir, fpath)
		if err != nil {
			return 0, "", err
		}
		info, err := os.Stat(fpath)
		if err != nil {
			return 0, "", err
		}
		hdr := &tar.Header{
			Name:    filepath.ToSlash(rel),
			Mode:    0644,
			Size:    info.Size(),
			ModTime: time.Unix(0, 0).UTC(), // deterministic archive
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return 0, "", err
		}
		f, err := os.Open(fpath)
		if err != nil {
			return 0, "", err
		}
		if _, err := io.Copy(tw, f); err != nil {
			f.Close()
			return 0, "", err
		}
		f.Close()
	}

	if err := tw.Close(); err != nil {
		return 0, "", err
	}
	if err := gz.Close(); err != nil {
		return 0, "", err
	}
	stat, err := outFile.Stat()
	if err != nil {
		return 0, "", err
	}
	return stat.Size(), hex.EncodeToString(hasher.Sum(nil)), nil
}

// loadAuthors reads verified authors from the private HUB_VERIFIED_AUTHORS secret env var
// (newline or comma separated: "handle:official", "handle:verified_partner", or bare "handle").
// If HUB_VERIFIED_AUTHORS contains "*", open community PRs are allowed.
// Falls back to authors.yaml (if present) or default owner ("stephaneheckel:official").
func loadAuthors(rootDir string) *AuthorsConfig {
	cfg := &AuthorsConfig{
		RequireVerifiedAuthor: true,
		Authors:               map[string]AuthorEntry{},
	}
	if envRaw := strings.TrimSpace(os.Getenv("HUB_VERIFIED_AUTHORS")); envRaw != "" {
		for _, line := range strings.FieldsFunc(envRaw, func(r rune) bool {
			return r == '\n' || r == '\r' || r == ','
		}) {
			entry := strings.TrimSpace(line)
			if entry == "" || strings.HasPrefix(entry, "#") {
				continue
			}
			if entry == "*" {
				cfg.RequireVerifiedAuthor = false
				continue
			}
			parts := strings.SplitN(entry, ":", 2)
			handle := strings.ToLower(strings.TrimSpace(parts[0]))
			tier := "verified_partner"
			if len(parts) == 2 && strings.TrimSpace(parts[1]) != "" {
				tier = strings.ToLower(strings.TrimSpace(parts[1]))
			}
			if handle != "" {
				cfg.Authors[handle] = AuthorEntry{Name: handle, Tier: tier}
			}
		}
		if len(cfg.Authors) > 0 || !cfg.RequireVerifiedAuthor {
			return cfg
		}
	}
	if raw, err := os.ReadFile(filepath.Join(rootDir, "authors.yaml")); err == nil {
		if err := yaml.Unmarshal(raw, cfg); err == nil && len(cfg.Authors) > 0 {
			return cfg
		}
	}
	cfg.Authors["stephaneheckel"] = AuthorEntry{Name: "Stéphane Heckel · DATANOSCO", Tier: "official"}
	return cfg
}

func findAuthor(cfg *AuthorsConfig, handle string) (AuthorEntry, bool) {
	for k, v := range cfg.Authors {
		if strings.EqualFold(k, handle) {
			return v, true
		}
	}
	return AuthorEntry{}, false
}

func resolveTrustTier(cfg *AuthorsConfig, m *DuckpackManifest) string {
	if m.AuthorHandle != "" {
		if a, ok := findAuthor(cfg, m.AuthorHandle); ok && a.Tier != "" {
			return a.Tier
		}
	}
	if strings.EqualFold(strings.TrimSpace(m.Author), "DATANOSCO") {
		return "official"
	}
	return "community"
}

func listPackDirs(packsDir string) ([]string, error) {
	entries, err := os.ReadDir(packsDir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			dirs = append(dirs, filepath.Join(packsDir, e.Name()))
		}
	}
	sort.Strings(dirs)
	return dirs, nil
}

func isPNGOrWebP(b []byte) bool {
	if len(b) >= 8 && bytes.Equal(b[:8], []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}) {
		return true
	}
	if len(b) >= 12 && bytes.Equal(b[:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")) {
		return true
	}
	return false
}

func isTextExt(lower string) bool {
	for _, ext := range []string{".json", ".yaml", ".yml", ".md", ".sql", ".py", ".sh", ".ps1", ".txt", ".env"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0644)
	})
}

func readOptionalFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "ERROR: "+format+"\n", args...)
	os.Exit(1)
}
