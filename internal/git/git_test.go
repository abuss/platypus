package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseStatus(t *testing.T) {
	out := " M a.go\x00A  b.go\x00?? c.go\x00 D d.go\x00R  new.go\x00old.go\x00UU e.go\x00"
	got := parseStatus("/repo", "", out)
	want := map[string]FileStatus{
		"/repo/a.go":   Modified,
		"/repo/b.go":   Added,
		"/repo/c.go":   Untracked,
		"/repo/d.go":   Deleted,
		"/repo/new.go": Renamed,
		"/repo/e.go":   Conflicted,
	}
	for path, status := range want {
		if got[path] != status {
			t.Errorf("%s: got %v want %v", path, got[path], status)
		}
	}
	if len(got) != len(want) {
		t.Errorf("extra entries: %v", got)
	}
}

func TestParseStatusFromSubdirectoryRoot(t *testing.T) {
	got := parseStatus("/repo/sub", "sub/", " M sub/a.go\x00 M other.go\x00")
	if got["/repo/sub/a.go"] != Modified || got["/repo/other.go"] != Modified {
		t.Fatalf("got %v", got)
	}
}

func TestParseHunks(t *testing.T) {
	diff := strings.Join([]string{
		"diff --git a/x b/x",
		"@@ -2,0 +3,2 @@",
		"@@ -5 +7 @@",
		"@@ -9,3 +10,0 @@",
	}, "\n")
	got := parseHunks(diff)
	want := map[int]LineChange{2: LineAdded, 3: LineAdded, 6: LineModified, 9: LinesDeletedBelow}
	for row, change := range want {
		if got[row] != change {
			t.Errorf("row %d: got %v want %v", row, got[row], change)
		}
	}
	if len(got) != len(want) {
		t.Errorf("extra rows: %v", got)
	}
}

func TestAgainstRealRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	gitRun := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	gitRun("init", "-q")
	tracked := filepath.Join(dir, "tracked.txt")
	os.WriteFile(tracked, []byte("one\ntwo\nthree\n"), 0o644)
	gitRun("add", ".")
	gitRun("commit", "-qm", "init")
	os.WriteFile(tracked, []byte("one\nTWO\nthree\nfour\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("x"), 0o644)

	statuses, err := Statuses(dir)
	if err != nil {
		t.Fatal(err)
	}
	if statuses[tracked] != Modified || statuses[filepath.Join(dir, "new.txt")] != Untracked {
		t.Fatalf("statuses %v", statuses)
	}
	lines, err := LineChanges(tracked)
	if err != nil || lines[1] != LineModified || lines[3] != LineAdded {
		t.Fatalf("line changes %v err %v", lines, err)
	}
	diff, err := Diff(tracked)
	if err != nil || !strings.Contains(diff, "-two") || !strings.Contains(diff, "+TWO") {
		t.Fatalf("diff %q err %v", diff, err)
	}
	if branch := Branch(dir); branch == "" {
		t.Fatal("branch name missing")
	}
	if ahead, behind := AheadBehind(dir); ahead != 0 || behind != 0 {
		t.Fatalf("no upstream yet: ahead %d behind %d", ahead, behind)
	}
	gitRun("branch", "base")
	gitRun("branch", "--set-upstream-to=base")
	gitRun("commit", "-qam", "second")
	if ahead, behind := AheadBehind(dir); ahead != 1 || behind != 0 {
		t.Fatalf("one commit past upstream: ahead %d behind %d", ahead, behind)
	}
	if _, err := Statuses(t.TempDir()); err == nil {
		t.Fatal("non-repository should report an error")
	}
}

func TestCleanRepositoryHasNoStatuses(t *testing.T) {
	if got := parseStatus("/repo", "", ""); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestNamesMatchThemeKeys(t *testing.T) {
	if Modified.String() != "modified" || Untracked.String() != "untracked" || Unmodified.String() != "" {
		t.Fatal("file status names")
	}
	if LineAdded.String() != "added" || LinesDeletedBelow.String() != "deleted" || Unchanged.String() != "" {
		t.Fatal("line change names")
	}
}

func TestIgnoredPaths(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	exec.Command("git", "-C", dir, "init", "-q").Run()
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("/bin\n*.log\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "bin"), 0o755)
	os.WriteFile(filepath.Join(dir, "bin", "tool"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, "debug.log"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), nil, 0o644)
	ignored := Ignored(dir)
	if !ignored[filepath.Join(dir, "bin")] || !ignored[filepath.Join(dir, "debug.log")] || ignored[filepath.Join(dir, "main.go")] {
		t.Fatalf("ignored %v", ignored)
	}
	if len(Ignored(t.TempDir())) != 0 {
		t.Fatal("outside a repository nothing is ignored")
	}
}

func TestReadingStatusNeverRewritesTheIndex(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-qm", "init", "--allow-empty"}} {
		exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).Run()
	}
	file := filepath.Join(dir, "a.txt")
	os.WriteFile(file, []byte("a"), 0o644)
	exec.Command("git", "-C", dir, "add", "a.txt").Run()
	future := time.Now().Add(time.Hour)
	os.Chtimes(file, future, future)
	index := filepath.Join(dir, ".git", "index")
	before, _ := os.Stat(index)
	time.Sleep(20 * time.Millisecond)
	Statuses(dir)
	if after, _ := os.Stat(index); !after.ModTime().Equal(before.ModTime()) {
		t.Fatal("reading status rewrote .git/index, which would wake the watcher in a loop")
	}
}

func TestGitFoldersToWatchAreFoundFromASubfolder(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".git", "refs", "heads"), 0o755)
	os.MkdirAll(filepath.Join(root, "src"), 0o755)
	want := []string{filepath.Join(root, ".git"), filepath.Join(root, ".git", "refs", "heads")}
	if got := WatchDirs(filepath.Join(root, "src")); len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %v", got)
	}
	if got := WatchDirs(t.TempDir()); len(got) != 0 {
		t.Fatalf("outside a repo: %v", got)
	}
}
