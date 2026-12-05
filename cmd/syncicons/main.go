// Command syncicons updates the vendored Phosphor icon assets from npm.
//
// It resolves a version of @phosphor-icons/core (a dist-tag such as "latest"
// or an exact version), downloads the published tarball, checks it against the
// registry's integrity hash, and replaces the vendored "regular" SVG set plus
// the upstream LICENSE. A provenance file records exactly what was synced, so
// `task check:icons:upstream` can tell you when a newer release exists.
//
// The command only vendors assets; regenerate the Go table and run the tests
// afterwards (task sync:icons does all three steps).
//
// Usage (from the module root):
//
//	go run ./cmd/syncicons                  # sync the latest release
//	go run ./cmd/syncicons -version 2.1.1   # sync a specific version
//	go run ./cmd/syncicons -check           # only report whether we are current
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gogpu/ui/icon"
)

const (
	// packageName is the npm package that publishes the Phosphor icon assets.
	packageName = "@phosphor-icons/core"
	// registryURL is the npm registry endpoint used to resolve versions.
	registryURL = "https://registry.npmjs.org"
	// weight is the Phosphor weight vendored by this project.
	weight = "regular"
	// provenanceFile records the synced release next to the assets.
	provenanceFile = "upstream.json"
	// maxFileSize bounds a single asset read from the tarball.
	maxFileSize = 1 << 20
	// maxTarballSize bounds the downloaded tarball.
	maxTarballSize = 64 << 20
)

var (
	viewBoxRe    = regexp.MustCompile(`viewBox\s*=\s*"([^"]+)"`)
	pathRe       = regexp.MustCompile(`<path[^>]*\sd\s*=\s*"([^"]+)"`)
	versionRe    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]*$`)
	errOutOfDate = errors.New("vendored assets are out of date")
)

// release is the subset of the npm registry document this command needs.
type release struct {
	Version string `json:"version"`
	License string `json:"license"`
	Dist    struct {
		Tarball   string `json:"tarball"`
		Integrity string `json:"integrity"`
	} `json:"dist"`
}

// provenance records what was vendored and where it came from.
type provenance struct {
	Package   string `json:"package"`
	Version   string `json:"version"`
	Weight    string `json:"weight"`
	Icons     int    `json:"icons"`
	License   string `json:"license"`
	Tarball   string `json:"tarball"`
	Integrity string `json:"integrity"`
}

// assets is what a tarball contributes to the vendor directory.
type assets struct {
	svgs    map[string][]byte // icon name -> SVG document
	license []byte
}

func (a *assets) names() []string {
	names := make([]string, 0, len(a.svgs))
	for name := range a.svgs {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func main() {
	version := flag.String("version", "latest", "upstream version or dist-tag")
	dest := flag.String("dest", "icons/phosphor/assets", "directory holding the vendored assets")
	check := flag.Bool("check", false, "only report whether the vendored version matches upstream")
	flag.Parse()

	err := run(*version, *dest, *check)
	switch {
	case errors.Is(err, errOutOfDate):
		os.Exit(1)
	case err != nil:
		log.Fatalf("syncicons: %v", err)
	}
}

func run(version, dest string, checkOnly bool) error {
	if !versionRe.MatchString(version) {
		return fmt.Errorf("invalid version %q", version)
	}
	client := &http.Client{Timeout: 90 * time.Second}

	rel, err := fetchRelease(client, version)
	if err != nil {
		return err
	}

	if checkOnly {
		prev, err := readProvenance(dest)
		if err != nil {
			return err
		}
		if prev == nil {
			fmt.Printf("no %s in %s; run task sync:icons\n", provenanceFile, dest)
			return errOutOfDate
		}
		if prev.Version == rel.Version {
			fmt.Printf("%s %s is vendored and current\n", packageName, rel.Version)
			return nil
		}
		fmt.Printf("vendored %s, upstream %s; run task sync:icons\n", prev.Version, rel.Version)
		return errOutOfDate
	}

	data, err := download(client, rel.Dist.Tarball)
	if err != nil {
		return err
	}
	if err := rel.verify(data); err != nil {
		return err
	}

	fetched, err := extractAssets(bytes.NewReader(data))
	if err != nil {
		return err
	}

	previous, err := assetNames(filepath.Join(dest, weight))
	if err != nil {
		return err
	}

	if err := replaceAssets(dest, fetched); err != nil {
		return err
	}
	prov := &provenance{
		Package:   packageName,
		Version:   rel.Version,
		Weight:    weight,
		Icons:     len(fetched.svgs),
		License:   rel.License,
		Tarball:   rel.Dist.Tarball,
		Integrity: rel.Dist.Integrity,
	}
	if err := writeProvenance(dest, prov); err != nil {
		return err
	}

	fmt.Printf("synced %s %s (%d %s icons) into %s\n", packageName, rel.Version, len(fetched.svgs), weight, dest)
	reportDelta(previous, fetched.names())
	return nil
}

// fetchRelease resolves a version or dist-tag to registry metadata.
func fetchRelease(client *http.Client, version string) (*release, error) {
	url := fmt.Sprintf("%s/%s/%s", registryURL, packageName, version)
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("registry returned %s for %q", resp.Status, version)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxFileSize))
	if err != nil {
		return nil, err
	}
	var rel release
	if err := json.Unmarshal(body, &rel); err != nil {
		return nil, fmt.Errorf("parse registry metadata: %w", err)
	}
	if rel.Version == "" || rel.Dist.Tarball == "" {
		return nil, errors.New("registry metadata is incomplete")
	}
	return &rel, nil
}

// download fetches the published tarball.
func download(client *http.Client, url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download returned %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxTarballSize))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, errors.New("downloaded tarball is empty")
	}
	return data, nil
}

// verify checks the tarball against the registry's integrity string.
func (r *release) verify(data []byte) error {
	fields := strings.Fields(r.Dist.Integrity)
	if len(fields) == 0 {
		return nil
	}
	for _, field := range fields {
		algo, encoded, ok := strings.Cut(field, "-")
		if !ok {
			continue
		}
		want, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			continue
		}
		var got []byte
		switch algo {
		case "sha512":
			sum := sha512.Sum512(data)
			got = sum[:]
		case "sha256":
			sum := sha256.Sum256(data)
			got = sum[:]
		default:
			continue
		}
		if !bytes.Equal(got, want) {
			return fmt.Errorf("tarball integrity mismatch (%s)", algo)
		}
		return nil
	}
	return fmt.Errorf("unsupported integrity %q", r.Dist.Integrity)
}

// extractAssets pulls the regular SVGs and the LICENSE out of the tarball.
// Every SVG is validated with the same parser the renderer uses, so a broken
// upstream release is rejected before anything is replaced on disk.
func extractAssets(r io.Reader) (*assets, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("read tarball: %w", err)
	}
	defer gz.Close()

	out := &assets{svgs: make(map[string][]byte)}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read tarball: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		name := path.Clean(hdr.Name)
		switch {
		case name == "package/LICENSE":
			body, err := readLimited(tr)
			if err != nil {
				return nil, err
			}
			out.license = body
		case strings.HasPrefix(name, "package/assets/"+weight+"/") && strings.HasSuffix(name, ".svg"):
			iconName := strings.TrimSuffix(path.Base(name), ".svg")
			body, err := readLimited(tr)
			if err != nil {
				return nil, err
			}
			if err := validateSVG(iconName, body); err != nil {
				return nil, err
			}
			out.svgs[iconName] = body
		}
	}

	if len(out.svgs) == 0 {
		return nil, fmt.Errorf("no %s SVGs in tarball", weight)
	}
	if len(out.license) == 0 {
		return nil, errors.New("no LICENSE in tarball")
	}
	return out, nil
}

// validateSVG rejects icons that are not authored for the shared viewBox or
// carry no path data.
func validateSVG(name string, body []byte) error {
	box := viewBoxRe.FindSubmatch(body)
	if box == nil || strings.TrimSpace(string(box[1])) != "0 0 256 256" {
		return fmt.Errorf("%s: unexpected viewBox", name)
	}
	match := pathRe.FindSubmatch(body)
	if match == nil {
		return fmt.Errorf("%s: no path data", name)
	}
	data := strings.ReplaceAll(string(match[1]), "&#43;", "+")
	if _, err := icon.TryFromSVG(name, 256, data); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func readLimited(r io.Reader) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, maxFileSize))
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return nil, errors.New("empty file in tarball")
	}
	return body, nil
}

// replaceAssets swaps the vendor directory in one step: the new set is written
// to a staging directory first, then renamed into place.
func replaceAssets(dest string, a *assets) error {
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(dest, ".staging-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)

	regular := filepath.Join(staging, weight)
	if err := os.MkdirAll(regular, 0o755); err != nil {
		return err
	}
	for name, body := range a.svgs {
		if err := os.WriteFile(filepath.Join(regular, name+".svg"), body, 0o644); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(staging, "LICENSE"), a.license, 0o644); err != nil {
		return err
	}

	if err := os.RemoveAll(filepath.Join(dest, weight)); err != nil {
		return err
	}
	if err := os.Rename(regular, filepath.Join(dest, weight)); err != nil {
		return err
	}
	return os.Rename(filepath.Join(staging, "LICENSE"), filepath.Join(dest, "LICENSE"))
}

// assetNames lists the icon names currently vendored, or nil when the
// directory does not exist yet.
func assetNames(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".svg") {
			continue
		}
		names = append(names, strings.TrimSuffix(entry.Name(), ".svg"))
	}
	sort.Strings(names)
	return names, nil
}

func readProvenance(dest string) (*provenance, error) {
	body, err := os.ReadFile(filepath.Join(dest, provenanceFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var prov provenance
	if err := json.Unmarshal(body, &prov); err != nil {
		return nil, fmt.Errorf("parse %s: %w", provenanceFile, err)
	}
	return &prov, nil
}

func writeProvenance(dest string, prov *provenance) error {
	body, err := json.MarshalIndent(prov, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	return os.WriteFile(filepath.Join(dest, provenanceFile), body, 0o644)
}

// reportDelta prints which icons appeared or disappeared, so an upstream sync
// is reviewable at a glance.
func reportDelta(previous, current []string) {
	before := make(map[string]bool, len(previous))
	for _, name := range previous {
		before[name] = true
	}
	after := make(map[string]bool, len(current))
	for _, name := range current {
		after[name] = true
	}

	var added, removed []string
	for _, name := range current {
		if !before[name] {
			added = append(added, name)
		}
	}
	for _, name := range previous {
		if !after[name] {
			removed = append(removed, name)
		}
	}

	if len(added) == 0 && len(removed) == 0 {
		fmt.Println("icon set unchanged")
		return
	}
	sort.Strings(added)
	sort.Strings(removed)
	for _, name := range added {
		fmt.Printf("  + %s\n", name)
	}
	for _, name := range removed {
		fmt.Printf("  - %s\n", name)
	}
	fmt.Printf("%d added, %d removed\n", len(added), len(removed))
}
