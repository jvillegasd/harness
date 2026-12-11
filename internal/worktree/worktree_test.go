package worktree

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func repo(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, "gitconfig"))
	dir := filepath.Join(t.TempDir(), "main")
	runGit(t, filepath.Dir(dir), "init", "-q", "-b", "main", dir)
	write(t, filepath.Join(dir, ".gitignore"), "*.log\n")
	write(t, filepath.Join(dir, "a.txt"), "one\n")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-q", "-m", "base")
	return dir
}

func branchTree(t *testing.T, dir, branch string) string {
	t.Helper()
	path := filepath.Join(filepath.Dir(dir), strings.ReplaceAll(branch, "/", "-"))
	runGit(t, dir, "worktree", "add", "-q", "-b", branch, path)
	write(t, filepath.Join(path, "a.txt"), "one\n"+branch+"\n")
	runGit(t, path, "commit", "-q", "-am", branch)
	return path
}

func squash(t *testing.T, dir, branch string) {
	t.Helper()
	runGit(t, dir, "merge", "-q", "--squash", branch)
	runGit(t, dir, "commit", "-q", "-m", "squash "+branch)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func hasBranch(t *testing.T, dir, branch string) bool {
	t.Helper()
	return runGit(t, dir, "branch", "--list", branch) != ""
}

func refused(t *testing.T, path string, err error, want string) {
	t.Helper()
	if !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), want) {
		t.Fatalf("got %v, want a refusal naming %q", err, want)
	}
	if !exists(path) {
		t.Fatalf("a refused retirement removed %s", path)
	}
}

func TestRetireRemovesALandedWorktreeFromInsideIt(t *testing.T) {
	dir := repo(t)
	path := branchTree(t, dir, "feat/x")
	squash(t, dir, "feat/x")

	done, err := Retire(path, path, Options{Into: "main"})
	if err != nil {
		t.Fatal(err)
	}
	if exists(path) || hasBranch(t, dir, "feat/x") {
		t.Fatalf("worktree or branch survived: %v", done)
	}

	real, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(done, "; "); got != "removed worktree "+filepath.Join(real, filepath.Base(path))+"; deleted branch feat/x" {
		t.Errorf("reported %q", got)
	}
}

func TestRetireRefusesToLoseBranchWork(t *testing.T) {
	dir := repo(t)
	path := branchTree(t, dir, "task")

	_, err := Retire(dir, path, Options{Into: "main"})
	refused(t, path, err, "not proven landed on main")
	if s, _ := Inspect(tree(t, dir, path), "main"); s.State != "unlanded" {
		t.Errorf("state %q, want unlanded", s.State)
	}
	_, err = Retire(dir, path, Options{})
	refused(t, path, err, "pass --into")

	squash(t, dir, "task")
	write(t, filepath.Join(path, "build.log"), "x")
	_, err = Retire(dir, path, Options{Into: "main"})
	refused(t, path, err, "build.log")
	if s, _ := Inspect(tree(t, dir, path), "main"); s.State != "ignored" {
		t.Errorf("state %q, want ignored", s.State)
	}

	write(t, filepath.Join(path, "new.txt"), "wip\n")
	_, err = Retire(dir, path, Options{Into: "main", AllowIgnored: true})
	refused(t, path, err, "new.txt")
	if s, _ := Inspect(tree(t, dir, path), "main"); s.State != "dirty" {
		t.Errorf("state %q, want dirty", s.State)
	}

	runGit(t, dir, "worktree", "lock", path)
	_, err = Retire(dir, path, Options{Into: "main", AllowIgnored: true, SavePatch: filepath.Join(t.TempDir(), "p")})
	refused(t, path, err, "locked")
	runGit(t, dir, "worktree", "unlock", path)

	patch := filepath.Join(t.TempDir(), "work.patch")
	if _, err := Retire(dir, path, Options{Into: "main", AllowIgnored: true, SavePatch: patch}); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(patch); !strings.Contains(string(raw), "new.txt") {
		t.Errorf("patch lacks the uncommitted file: %q", raw)
	}
	if exists(path) || hasBranch(t, dir, "task") {
		t.Error("worktree or landed branch survived")
	}

	_, err = Retire(dir, dir, Options{Into: "main"})
	refused(t, dir, err, "main worktree")
	if _, err := Retire(dir, t.TempDir(), Options{Into: "main"}); !errors.Is(err, ErrRefused) {
		t.Errorf("a directory outside the repository returned %v", err)
	}
}

func TestRetireKeepsAnUnlandedBranch(t *testing.T) {
	dir := repo(t)
	path := branchTree(t, dir, "task")
	if _, err := Retire(dir, path, Options{KeepBranch: true}); err != nil {
		t.Fatal(err)
	}
	if exists(path) || !hasBranch(t, dir, "task") {
		t.Error("want the worktree gone and the branch kept")
	}
}

func TestRetireRemovesStealthHarnessArtifactsWithoutAHold(t *testing.T) {
	dir := repo(t)
	path := branchTree(t, dir, "stealth")
	squash(t, dir, "stealth")

	common := runGit(t, dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err := os.MkdirAll(filepath.Join(common, "harness"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(common, "harness", "harness.json"), `{"mode": "stealth"}`)
	exclude := filepath.Join(common, "info", "exclude")
	write(t, exclude, "/docs/agents/\n")

	if err := os.MkdirAll(filepath.Join(path, "docs", "agents", "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(path, "docs", "agents", "tasks", "note.md"), "task\n")

	s, err := Inspect(tree(t, dir, path), "main")
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Ignored) != 0 || s.State != "safe" {
		t.Errorf("stealth artifacts held the worktree: state %q ignored %v", s.State, s.Ignored)
	}

	write(t, filepath.Join(path, "build.log"), "output\n")
	s, err = Inspect(tree(t, dir, path), "main")
	if err != nil {
		t.Fatal(err)
	}
	if s.State != "ignored" || !strings.Contains(strings.Join(s.Ignored, ","), "build.log") {
		t.Errorf("an unrelated ignored file was not held: state %q ignored %v", s.State, s.Ignored)
	}
	if _, err := Retire(dir, path, Options{Into: "main"}); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "build.log") {
		t.Fatalf("an unrelated ignored file did not refuse: %v", err)
	}
	if err := os.Remove(filepath.Join(path, "build.log")); err != nil {
		t.Fatal(err)
	}

	if _, err := Retire(dir, path, Options{Into: "main"}); err != nil {
		t.Fatalf("stealth artifacts blocked retirement: %v", err)
	}
	if exists(path) {
		t.Error("the worktree survived")
	}
}

func TestRetireDetachedWorktree(t *testing.T) {
	dir := repo(t)
	parent := filepath.Dir(dir)
	add := func(name string) string {
		path := filepath.Join(parent, name)
		runGit(t, dir, "worktree", "add", "-q", "--detach", path, "main")
		return path
	}

	onRef := add("on-ref")
	if _, err := Retire(dir, onRef, Options{}); err != nil || exists(onRef) {
		t.Fatalf("a detached head on a branch was not retired: %v", err)
	}

	loose := add("loose")
	base := runGit(t, loose, "rev-parse", "HEAD")
	write(t, filepath.Join(loose, "b.txt"), "committed\n")
	runGit(t, loose, "add", ".")
	runGit(t, loose, "commit", "-q", "-m", "loose")
	head := runGit(t, loose, "rev-parse", "HEAD")
	if s, _ := Inspect(tree(t, dir, loose), "main"); s.State != "loose" {
		t.Errorf("state %q, want loose", s.State)
	}
	_, err := Retire(dir, loose, Options{})
	refused(t, loose, err, "pass --at")
	_, err = Retire(dir, loose, Options{At: base})
	refused(t, loose, err, "pass --save-patch")
	patch := filepath.Join(t.TempDir(), "loose.patch")
	if _, err := Retire(dir, loose, Options{At: base, SavePatch: patch}); err != nil || exists(loose) {
		t.Fatalf("a moved head was not retired with its patch: %v", err)
	}
	if raw, _ := os.ReadFile(patch); !strings.Contains(string(raw), "b.txt") {
		t.Errorf("patch lacks the loose commit: %q", raw)
	}

	created := filepath.Join(parent, "created")
	runGit(t, dir, "worktree", "add", "-q", "--detach", created, head)
	if _, err := Retire(dir, created, Options{At: head}); err != nil || exists(created) {
		t.Fatalf("a loose head at its creation commit was not retired: %v", err)
	}
}

func TestLanded(t *testing.T) {
	dir := repo(t)
	branchTree(t, dir, "merged")
	if Landed(dir, "refs/heads/merged", "main") {
		t.Error("an unmerged branch read as landed")
	}
	squash(t, dir, "merged")
	if !Landed(dir, "refs/heads/merged", "main") {
		t.Error("a squash-merged branch read as unlanded")
	}
	runGit(t, dir, "branch", "-q", "behind", "main~1")
	if !Landed(dir, "refs/heads/behind", "main") {
		t.Error("an ancestor read as unlanded")
	}
	write(t, filepath.Join(dir, "a.txt"), "one\nrewritten\n")
	runGit(t, dir, "commit", "-q", "-am", "edit the same line")
	if Landed(dir, "refs/heads/merged", "main") {
		t.Error("a branch whose lines main rewrote read as landed")
	}
}

func TestRetireBranch(t *testing.T) {
	dir := repo(t)
	path := branchTree(t, dir, "task")
	if _, err := RetireBranch(dir, "task", "main"); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), path) {
		t.Fatalf("a held branch returned %v", err)
	}
	if _, err := Retire(dir, path, Options{KeepBranch: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := RetireBranch(dir, "task", "main"); !errors.Is(err, ErrRefused) || !hasBranch(t, dir, "task") {
		t.Fatalf("an unlanded branch returned %v", err)
	}
	squash(t, dir, "task")
	if done, err := RetireBranch(dir, "task", "main"); err != nil || len(done) != 1 || hasBranch(t, dir, "task") {
		t.Fatalf("a landed branch was not deleted: %v %v", done, err)
	}
	if done, err := RetireBranch(dir, "task", "main"); err != nil || done != nil {
		t.Errorf("a missing branch returned %v %v", done, err)
	}
}

func TestRetireNeverDeletesTheIntoBranch(t *testing.T) {
	dir := repo(t)
	runGit(t, dir, "switch", "-q", "-c", "elsewhere")
	path := filepath.Join(filepath.Dir(dir), "holds-main")
	runGit(t, dir, "worktree", "add", "-q", path, "main")
	if _, err := Retire(dir, path, Options{Into: "main"}); err != nil || exists(path) {
		t.Fatalf("the worktree holding main was not removed: %v", err)
	}
	if _, err := RetireBranch(dir, "main", "origin/main"); !errors.Is(err, ErrRefused) || !hasBranch(t, dir, "main") {
		t.Fatalf("the into branch was deleted or returned %v", err)
	}
}

func tree(t *testing.T, dir, path string) Tree {
	t.Helper()
	trees, err := List(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, tr := range trees {
		if samePath(tr.Path, path) {
			return tr
		}
	}
	t.Fatalf("no worktree at %s", path)
	return Tree{}
}
