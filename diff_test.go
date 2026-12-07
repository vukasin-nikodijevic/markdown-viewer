package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitIn runs a git command inside dir with a fixed identity so commits work
// without any user configuration.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestGitDiffModified(t *testing.T) {
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q")
	file := filepath.Join(repo, "doc.md")
	writeFile(t, file, "one\ntwo\nthree\n")
	gitIn(t, repo, "add", "doc.md")
	gitIn(t, repo, "commit", "-qm", "init")

	// Unmodified file: nothing to show.
	if d := gitDiff(file); d.Status != diffNoChanges {
		t.Errorf("unmodified: status = %q, want %q", d.Status, diffNoChanges)
	}

	writeFile(t, file, "one\ntwo changed\nthree\nfour\n")
	d := gitDiff(file)
	if d.Status != diffOK {
		t.Fatalf("modified: status = %q, want %q", d.Status, diffOK)
	}
	for _, want := range []string{"-two", "+two changed", "+four", "@@"} {
		if !strings.Contains(d.Text, want) {
			t.Errorf("modified diff missing %q in:\n%s", want, d.Text)
		}
	}

	// Deleting a tracked file yields its deletion diff.
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	d = gitDiff(file)
	if d.Status != diffOK || !strings.Contains(d.Text, "-one") {
		t.Errorf("deleted: status = %q, diff missing deletion:\n%s", d.Status, d.Text)
	}
}

func TestGitDiffDeletedViaSymlinkedDir(t *testing.T) {
	// macOS temp dirs live under the /var -> /private/var symlink, and a
	// deleted file cannot be EvalSymlinks'd: gitDiff must fall back to
	// resolving the file's directory, or the pathspec escapes the repo and
	// the deletion diff degrades to an error. Reproduce with an explicit
	// symlink so the case is covered on every platform.
	base := t.TempDir()
	real := filepath.Join(base, "real")
	link := filepath.Join(base, "link")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	repo := filepath.Join(link, "repo")
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "init", "-q")
	file := filepath.Join(repo, "doc.md")
	writeFile(t, file, "one\ntwo\n")
	gitIn(t, repo, "add", "doc.md")
	gitIn(t, repo, "commit", "-qm", "init")

	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	d := gitDiff(file) // path through the symlink, file deleted
	if d.Status != diffOK || !strings.Contains(d.Text, "-one") {
		t.Errorf("deleted via symlinked dir: status = %q, msg = %q, diff:\n%s", d.Status, d.Msg, d.Text)
	}
}

func TestGitDiffUntracked(t *testing.T) {
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q")

	file := filepath.Join(repo, "fresh.md")
	writeFile(t, file, "brand new\ncontent\n")
	d := gitDiff(file)
	if d.Status != diffNew {
		t.Fatalf("untracked: status = %q, want %q", d.Status, diffNew)
	}
	if !strings.Contains(d.Text, "+brand new") || !strings.Contains(d.Text, "+content") {
		t.Errorf("untracked diff missing additions:\n%s", d.Text)
	}
}

func TestGitDiffFreshRepo(t *testing.T) {
	// A repository without commits has no HEAD; staged content is still
	// diffable against the empty tree.
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q")
	file := filepath.Join(repo, "staged.md")
	writeFile(t, file, "staged\n")
	gitIn(t, repo, "add", "staged.md")

	d := gitDiff(file)
	if d.Status != diffOK || !strings.Contains(d.Text, "+staged") {
		t.Errorf("fresh repo: status = %q, diff:\n%s", d.Status, d.Text)
	}
}

func TestGitDiffOutsideRepo(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "loose.md")
	writeFile(t, file, "not versioned\n")
	if d := gitDiff(file); d.Status != diffNoRepo {
		t.Errorf("outside repo: status = %q, want %q", d.Status, diffNoRepo)
	}
}
