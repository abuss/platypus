package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type FileStatus int

const (
	Unmodified FileStatus = iota
	Modified
	Added
	Untracked
	Deleted
	Renamed
	Conflicted
)

type LineChange int

const (
	Unchanged LineChange = iota
	LineAdded
	LineModified
	LinesDeletedBelow
)

func run(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	// Without this, reading status rewrites .git/index, which the git watcher would see as a change.
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

func Statuses(root string) (map[string]FileStatus, error) {
	prefix, err := run(root, "rev-parse", "--show-prefix")
	if err != nil {
		return nil, err
	}
	out, err := run(root, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	return parseStatus(root, strings.TrimSpace(prefix), out), nil
}

func LineChanges(path string) (map[int]LineChange, error) {
	out, err := run(filepath.Dir(path), "diff", "--no-color", "--unified=0", "HEAD", "--", filepath.Base(path))
	return parseHunks(out), err
}

func Diff(path string) (string, error) {
	return run(filepath.Dir(path), "diff", "--no-color", "HEAD", "--", filepath.Base(path))
}

var statusRules = []struct {
	matches func(code string) bool
	status  FileStatus
}{
	{func(c string) bool { return c == "??" }, Untracked},
	{func(c string) bool { return strings.Contains(c, "U") || c == "AA" || c == "DD" }, Conflicted},
	{func(c string) bool { return strings.Contains(c, "D") }, Deleted},
	{func(c string) bool { return c[0] == 'R' || c[0] == 'C' }, Renamed},
	{func(c string) bool { return c[0] == 'A' }, Added},
	{func(c string) bool { return true }, Modified},
}

func statusOf(code string) FileStatus {
	for _, rule := range statusRules {
		if rule.matches(code) {
			return rule.status
		}
	}
	return Unmodified
}

func parseStatus(root, rootPrefix, porcelain string) map[string]FileStatus {
	statuses := map[string]FileStatus{}
	entries := strings.FieldsFunc(porcelain, func(r rune) bool { return r == 0 })
	for i := 0; i < len(entries); i++ {
		code, path := entries[i][:2], entries[i][3:]
		relative, _ := filepath.Rel(filepath.FromSlash(rootPrefix), filepath.FromSlash(path))
		statuses[filepath.Join(root, relative)] = statusOf(code)
		if statusOf(code) == Renamed {
			i++
		}
	}
	return statuses
}

var hunkHeader = regexp.MustCompile(`(?m)^@@ -\d+(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

func parseHunks(diff string) map[int]LineChange {
	changes := map[int]LineChange{}
	for _, h := range hunkHeader.FindAllStringSubmatch(diff, -1) {
		removed, start, added := count(h[1]), atoi(h[2]), count(h[3])
		markHunk(changes, removed, start, added)
	}
	return changes
}

func markHunk(changes map[int]LineChange, removed, start, added int) {
	switch {
	case added == 0:
		changes[max(start-1, 0)] = LinesDeletedBelow
	case removed == 0:
		markRows(changes, start-1, added, LineAdded)
	default:
		markRows(changes, start-1, added, LineModified)
	}
}

func markRows(changes map[int]LineChange, first, n int, change LineChange) {
	for row := first; row < first+n; row++ {
		changes[row] = change
	}
}

func count(s string) int {
	if s == "" {
		return 1
	}
	return atoi(s)
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

var statusNames = [...]string{Unmodified: "", Modified: "modified", Added: "added", Untracked: "untracked", Deleted: "deleted", Renamed: "renamed", Conflicted: "conflicted"}

func (s FileStatus) String() string { return statusNames[s] }

var changeNames = [...]string{Unchanged: "", LineAdded: "added", LineModified: "modified", LinesDeletedBelow: "deleted"}

func (c LineChange) String() string { return changeNames[c] }

func Branch(root string) string {
	out, err := run(root, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func AheadBehind(root string) (ahead, behind int) {
	out, err := run(root, "rev-list", "--left-right", "--count", "HEAD...@{upstream}")
	if err != nil {
		return 0, 0
	}
	fmt.Sscan(out, &ahead, &behind)
	return ahead, behind
}

func Ignored(root string) map[string]bool {
	ignored := map[string]bool{}
	out, err := run(root, "ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "-z")
	if err != nil {
		return ignored
	}
	for _, path := range strings.FieldsFunc(out, func(r rune) bool { return r == 0 }) {
		ignored[filepath.Join(root, strings.TrimSuffix(path, "/"))] = true
	}
	return ignored
}

// WatchDirs are the folders whose changes mean git state moved: HEAD and the index live in
// .git, branch tips in .git/refs/heads. Watching them replaces fast polling.
func WatchDirs(root string) []string {
	for dir := root; ; dir = filepath.Dir(dir) {
		gitDir := filepath.Join(dir, ".git")
		if info, err := os.Stat(gitDir); err == nil && info.IsDir() {
			return []string{gitDir, filepath.Join(gitDir, "refs", "heads")}
		}
		if parent := filepath.Dir(dir); parent == dir {
			return nil
		}
	}
}
