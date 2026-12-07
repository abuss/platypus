package update

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const (
	binaryName    = "platypus"
	checksumsName = "checksums.txt"
)

type Release struct {
	Version   string
	Archive   string
	Checksums string
}

func (r Release) archiveName() string { return filepath.Base(r.Archive) }

// MachineArch names the architecture the way `uname -m` does, which is how release archives are named.
func MachineArch() string {
	if runtime.GOARCH == "amd64" {
		return "x86_64"
	}
	return runtime.GOARCH
}

func ArchiveName(arch string) string { return "platypus_Darwin_" + arch + ".tar.gz" }

func Latest(client *http.Client, latestURL, arch string) (Release, error) {
	body, err := fetch(client, latestURL)
	if err != nil {
		return Release{}, err
	}
	var latest struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &latest); err != nil {
		return Release{}, err
	}
	release := Release{Version: latest.Tag}
	for _, asset := range latest.Assets {
		switch asset.Name {
		case ArchiveName(arch):
			release.Archive = asset.URL
		case checksumsName:
			release.Checksums = asset.URL
		}
	}
	if release.Archive == "" || release.Checksums == "" {
		return Release{}, fmt.Errorf("release %s has no %s with checksums", latest.Tag, ArchiveName(arch))
	}
	return release, nil
}

func Newer(current, latest string) bool {
	have, okHave := parseVersion(current)
	want, okWant := parseVersion(latest)
	if !okHave || !okWant {
		return false
	}
	for i := range have {
		if have[i] != want[i] {
			return want[i] > have[i]
		}
	}
	return false
}

func parseVersion(v string) ([3]int, bool) {
	var parts [3]int
	fields := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(fields) != len(parts) {
		return parts, false
	}
	for i, field := range fields {
		n, err := strconv.Atoi(field)
		if err != nil {
			return parts, false
		}
		parts[i] = n
	}
	return parts, true
}

func Install(client *http.Client, r Release, exe string) error {
	archive, err := verifiedArchive(client, r)
	if err != nil {
		return err
	}
	binary, err := binaryFrom(archive)
	if err != nil {
		return err
	}
	return replace(exe, binary)
}

func verifiedArchive(client *http.Client, r Release) ([]byte, error) {
	sums, err := fetch(client, r.Checksums)
	if err != nil {
		return nil, err
	}
	want, found := checksumOf(sums, r.archiveName())
	if !found {
		return nil, fmt.Errorf("%s is not listed in %s", r.archiveName(), checksumsName)
	}
	archive, err := fetch(client, r.Archive)
	if err != nil {
		return nil, err
	}
	if got := sha256.Sum256(archive); hex.EncodeToString(got[:]) != want {
		return nil, fmt.Errorf("%s does not match its checksum", r.archiveName())
	}
	return archive, nil
}

func checksumOf(sums []byte, name string) (string, bool) {
	lines := bufio.NewScanner(bytes.NewReader(sums))
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		if len(fields) == 2 && fields[1] == name {
			return fields[0], true
		}
	}
	return "", false
}

func binaryFrom(archive []byte) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	files := tar.NewReader(gz)
	for {
		header, err := files.Next()
		if err != nil {
			return nil, fmt.Errorf("no %s in the archive: %w", binaryName, err)
		}
		if header.Name == binaryName {
			return io.ReadAll(files)
		}
	}
}

func replace(exe string, binary []byte) error {
	target, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	staged, err := os.CreateTemp(filepath.Dir(target), ".platypus-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(staged.Name())
	_, writeErr := staged.Write(binary)
	closeErr := staged.Close()
	if err := errors.Join(writeErr, closeErr, os.Chmod(staged.Name(), 0o755)); err != nil {
		return err
	}
	return os.Rename(staged.Name(), target)
}

func fetch(client *http.Client, url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}
