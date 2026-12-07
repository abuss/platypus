package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestPlatypusBrandingInReleaseNames(t *testing.T) {
	if got := ArchiveName("arm64"); got != "platypus_Darwin_arm64.tar.gz" {
		t.Fatalf("archive name %q", got)
	}
	if binaryName != "platypus" {
		t.Fatalf("binary name %q", binaryName)
	}
}

func TestNewerComparesVersionsNumerically(t *testing.T) {
	cases := []struct {
		current, latest string
		newer           bool
	}{
		{"v1.0.0", "v1.1.0", true},
		{"v1.0.0", "v1.0.0", false},
		{"v1.9.0", "v1.10.0", true},
		{"v2.0.0", "v1.9.9", false},
		{"1.0.0", "v1.0.1", true},
		{"dev", "v1.0.0", false},
		{"v1.0.0", "nightly", false},
	}
	for _, c := range cases {
		if got := Newer(c.current, c.latest); got != c.newer {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.current, c.latest, got, c.newer)
		}
	}
}

func TestLatestFindsTheArchiveForThisMachine(t *testing.T) {
	server := fakeGitHub(t, "v1.1.0", "arm64", []byte("new"))
	release, err := Latest(server.Client(), server.URL+"/latest", "arm64")
	if err != nil {
		t.Fatal(err)
	}
	if release.Version != "v1.1.0" || release.Archive != server.URL+"/platypus_Darwin_arm64.tar.gz" {
		t.Fatalf("got %+v", release)
	}
}

func TestLatestFailsWithoutAnArchiveForThisMachine(t *testing.T) {
	server := fakeGitHub(t, "v1.1.0", "arm64", []byte("new"))
	if _, err := Latest(server.Client(), server.URL+"/latest", "x86_64"); err == nil {
		t.Fatal("a release without an x86_64 archive should not be offered")
	}
}

func TestInstallReplacesTheBinary(t *testing.T) {
	server := fakeGitHub(t, "v1.1.0", "arm64", []byte("new"))
	exe := writeExecutable(t, "old")
	release, _ := Latest(server.Client(), server.URL+"/latest", "arm64")

	if err := Install(server.Client(), release, exe); err != nil {
		t.Fatal(err)
	}
	content, _ := os.ReadFile(exe)
	info, _ := os.Stat(exe)
	if string(content) != "new" || info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("binary is %q with mode %v", content, info.Mode())
	}
}

func TestInstallKeepsTheBinaryWhenTheChecksumIsWrong(t *testing.T) {
	server := fakeGitHub(t, "v1.1.0", "arm64", []byte("new"))
	exe := writeExecutable(t, "old")
	release, _ := Latest(server.Client(), server.URL+"/latest", "arm64")
	release.Checksums = server.URL + "/wrong-checksums.txt"

	if err := Install(server.Client(), release, exe); err == nil {
		t.Fatal("a mismatched checksum should fail the install")
	}
	content, _ := os.ReadFile(exe)
	entries, _ := os.ReadDir(filepath.Dir(exe))
	if string(content) != "old" || len(entries) != 1 {
		t.Fatalf("binary is %q and the folder holds %d files", content, len(entries))
	}
}

func writeExecutable(t *testing.T, content string) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "platypus")
	if err := os.WriteFile(exe, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	return exe
}

func fakeGitHub(t *testing.T, version, arch string, binary []byte) *httptest.Server {
	t.Helper()
	archive := tarGz(t, binary)
	sum := sha256.Sum256(archive)
	name := "platypus_Darwin_" + arch + ".tar.gz"
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	mux.HandleFunc("/latest", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"tag_name": %q, "assets": [
			{"name": %q, "browser_download_url": %q},
			{"name": "checksums.txt", "browser_download_url": %q}]}`,
			version, name, server.URL+"/"+name, server.URL+"/checksums.txt")
	})
	mux.HandleFunc("/"+name, func(w http.ResponseWriter, _ *http.Request) { w.Write(archive) })
	mux.HandleFunc("/checksums.txt", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%s  %s\n", hex.EncodeToString(sum[:]), name)
	})
	mux.HandleFunc("/wrong-checksums.txt", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%064d  %s\n", 0, name)
	})
	return server
}

func tarGz(t *testing.T, binary []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, f := range []struct {
		name string
		body []byte
	}{{"README.md", []byte("readme")}, {"platypus", binary}} {
		tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0o755, Size: int64(len(f.body))})
		tw.Write(f.body)
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func TestCheckOffersANewerReleaseEveryTime(t *testing.T) {
	server := fakeGitHub(t, "v1.1.0", "arm64", []byte("new"))
	for range 2 {
		release, found := Check(server.Client(), server.URL+"/latest", "v1.0.0", "arm64")
		if !found || release.Version != "v1.1.0" {
			t.Fatalf("got %+v, %v", release, found)
		}
	}
}

func TestCheckStaysQuietWhenUpToDate(t *testing.T) {
	server := fakeGitHub(t, "v1.0.0", "arm64", []byte("same"))
	if _, found := Check(server.Client(), server.URL+"/latest", "v1.0.0", "arm64"); found {
		t.Fatal("the running version should not be offered")
	}
}
