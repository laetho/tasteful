package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha512"
	"encoding/base64"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const checkSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256" fill="currentColor"><path d="M229.66,77.66l-128,128a8,8,0,0,1-11.32,0l-56-56a8,8,0,0,1,11.32-11.32L96,188.69,218.34,66.34a8,8,0,0,1,11.32,11.32Z"/></svg>`

// tarball builds an in-memory .tgz from a path -> contents map.
func tarball(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		body := files[name]
		hdr := &tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("write header %s: %v", name, err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
	return buf.Bytes()
}

func TestExtractAssets(t *testing.T) {
	data := tarball(t, map[string]string{
		"package/assets/regular/check.svg":     checkSVG,
		"package/assets/regular/thumbs-up.svg": checkSVG,
		"package/assets/regular/notes.txt":     "ignored",
		"package/assets/bold/check.svg":        checkSVG,
		"package/package.json":                 `{"name":"@phosphor-icons/core"}`,
		"package/LICENSE":                      "MIT License",
	})

	got, err := extractAssets(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("extractAssets: %v", err)
	}
	if len(got.svgs) != 2 {
		t.Fatalf("got %d icons, want 2 (%v)", len(got.svgs), got.names())
	}
	if _, ok := got.svgs["check"]; !ok {
		t.Error("check icon missing")
	}
	if _, ok := got.svgs["thumbs-up"]; !ok {
		t.Error("thumbs-up icon missing")
	}
	if got.license == nil || !strings.Contains(string(got.license), "MIT") {
		t.Errorf("license = %q, want MIT text", got.license)
	}
}

func TestExtractAssetsRejectsBadViewBox(t *testing.T) {
	bad := strings.Replace(checkSVG, "0 0 256 256", "0 0 24 24", 1)
	data := tarball(t, map[string]string{
		"package/assets/regular/bad.svg": bad,
		"package/LICENSE":                "MIT License",
	})

	if _, err := extractAssets(bytes.NewReader(data)); err == nil {
		t.Fatal("expected a viewBox error")
	} else if !strings.Contains(err.Error(), "bad") {
		t.Fatalf("error should name the icon, got %v", err)
	}
}

func TestExtractAssetsRejectsInvalidPath(t *testing.T) {
	bad := `<svg viewBox="0 0 256 256"><path d="not a path"/></svg>`
	data := tarball(t, map[string]string{
		"package/assets/regular/broken.svg": bad,
		"package/LICENSE":                   "MIT License",
	})

	if _, err := extractAssets(bytes.NewReader(data)); err == nil {
		t.Fatal("expected an invalid path error")
	}
}

func TestExtractAssetsRequiresLicense(t *testing.T) {
	data := tarball(t, map[string]string{
		"package/assets/regular/check.svg": checkSVG,
	})

	if _, err := extractAssets(bytes.NewReader(data)); err == nil {
		t.Fatal("expected a missing LICENSE error")
	}
}

func TestVerifyIntegrity(t *testing.T) {
	payload := []byte("tarball bytes")
	sum := sha512.Sum512(payload)
	encoded := base64.StdEncoding.EncodeToString(sum[:])

	ok := &release{}
	ok.Dist.Integrity = "sha512-" + encoded
	if err := ok.verify(payload); err != nil {
		t.Fatalf("valid payload rejected: %v", err)
	}

	tampered := &release{}
	tampered.Dist.Integrity = "sha512-" + base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0}, 64))
	if err := tampered.verify(payload); err == nil {
		t.Fatal("tampered payload accepted")
	}

	empty := &release{}
	if err := empty.verify(payload); err != nil {
		t.Fatalf("missing integrity should not fail: %v", err)
	}
}

func TestProvenanceRoundTrip(t *testing.T) {
	dest := t.TempDir()
	want := &provenance{
		Package: packageName,
		Version: "2.1.1",
		Weight:  weight,
		Icons:   1512,
		License: "MIT",
	}
	if err := writeProvenance(dest, want); err != nil {
		t.Fatalf("writeProvenance: %v", err)
	}

	got, err := readProvenance(dest)
	if err != nil {
		t.Fatalf("readProvenance: %v", err)
	}
	if got == nil || *got != *want {
		t.Fatalf("round trip = %+v, want %+v", got, want)
	}

	body, err := os.ReadFile(filepath.Join(dest, provenanceFile))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(body, []byte("\n")) {
		t.Error("provenance file should end with a newline")
	}
}

func TestReplaceAssets(t *testing.T) {
	dest := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dest, weight), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, weight, "stale.svg"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	next := &assets{
		svgs:    map[string][]byte{"check": []byte(checkSVG)},
		license: []byte("MIT License"),
	}
	if err := replaceAssets(dest, next); err != nil {
		t.Fatalf("replaceAssets: %v", err)
	}

	names, err := assetNames(filepath.Join(dest, weight))
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "check" {
		t.Fatalf("vendored icons = %v, want [check]", names)
	}
	if _, err := os.Stat(filepath.Join(dest, "LICENSE")); err != nil {
		t.Errorf("LICENSE not written: %v", err)
	}
	entries, err := os.ReadDir(dest)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".staging-") {
			t.Errorf("staging directory left behind: %s", entry.Name())
		}
	}
}
