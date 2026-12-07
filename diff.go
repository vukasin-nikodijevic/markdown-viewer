package main

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// Diff states reported by gitDiff. The page renders Text for diffOK and
// diffNew and a human-readable message for everything else.
const (
	diffOK        = "ok"         // unified diff against HEAD (or the index)
	diffNew       = "new"        // untracked file: whole-file addition against /dev/null
	diffNoChanges = "no-changes" // file matches its base
	diffNoRepo    = "no-repo"    // file is outside a Git repository
	diffNoGit     = "no-git"     // git executable not found
	diffBinary    = "binary"     // file is binary; Git produces no textual diff
	diffError     = "error"      // Git failed
)

// tabDiff is the diff payload sent to the page for one tab.
type tabDiff struct {
	Status string // one of the diff* constants above
	Text   string // raw unified diff, for diffOK and diffNew
	Msg    string // human-readable explanation, for non-diff states
}

// gitResult holds one git invocation's outcome. A non-zero exit code is not
// an error by itself: ls-files signals "untracked" with 1 and --no-index
// signals "differences found" with 1.
type gitResult struct {
	code   int
	stdout string
	stderr string
}

func runGit(dir string, args ...string) (gitResult, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	res := gitResult{stdout: stdout.String(), stderr: stderr.String()}
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			return res, err // git could not be started at all
		}
		res.code = ee.ExitCode()
	}
	return res, nil
}

// gitErrMsg extracts the first line of git's stderr for display.
func gitErrMsg(r gitResult) string {
	msg := strings.TrimSpace(r.stderr)
	if i := strings.IndexByte(msg, '\n'); i >= 0 {
		msg = msg[:i]
	}
	if msg == "" {
		msg = fmt.Sprintf("git exited with code %d", r.code)
	}
	return msg
}

// gitDiff returns the diff source for the page's GitHub-style diff view:
// the unified diff of path against HEAD (staged + unstaged changes). A
// repository without commits has no HEAD, so the index is used instead;
// untracked files are diffed against /dev/null so they render as a
// whole-file addition.
func gitDiff(path string) tabDiff {
	if _, err := exec.LookPath("git"); err != nil {
		return tabDiff{Status: diffNoGit, Msg: "The git executable was not found."}
	}

	res, err := runGit(filepath.Dir(path), "rev-parse", "--show-toplevel")
	if err != nil || res.code != 0 {
		return tabDiff{Status: diffNoRepo}
	}
	root := strings.TrimSpace(res.stdout)
	// Resolve symlinks on both sides so the pathspec stays relative even
	// when the file was opened through a symlinked directory. Git already
	// reports the real top-level path; the file itself may be gone — a
	// deletion diff is exactly that case — and EvalSymlinks then fails, so
	// fall back to resolving its directory (which exists while the repo
	// does) and re-appending the base name. Without this the unresolved
	// path and the resolved root mismatch and git rejects the pathspec.
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	if r, err := filepath.EvalSymlinks(path); err == nil {
		path = r
	} else if r, err := filepath.EvalSymlinks(filepath.Dir(path)); err == nil {
		path = filepath.Join(r, filepath.Base(path))
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return tabDiff{Status: diffError, Msg: err.Error()}
	}

	base := []string{"HEAD"}
	if r, err := runGit(root, "rev-parse", "--verify", "--quiet", "HEAD"); err != nil || r.code != 0 {
		base = []string{"--cached"}
	}

	args := append([]string{"diff", "--no-color", "--no-ext-diff", "--no-textconv", "--unified=3"}, base...)
	args = append(args, "--", rel)
	res, err = runGit(root, args...)
	if err != nil {
		return tabDiff{Status: diffError, Msg: err.Error()}
	}
	if res.code != 0 {
		return tabDiff{Status: diffError, Msg: gitErrMsg(res)}
	}
	if strings.HasPrefix(res.stdout, "Binary files") {
		return tabDiff{Status: diffBinary}
	}
	if res.stdout != "" {
		return tabDiff{Status: diffOK, Text: res.stdout}
	}

	// Empty diff: if the file is untracked, show it as a whole-file
	// addition; --no-index exits 1 when it finds differences.
	tracked, err := runGit(root, "ls-files", "--error-unmatch", "--", rel)
	if err == nil && tracked.code != 0 {
		res, err := runGit(root, "diff", "--no-color", "--no-ext-diff", "--unified=3", "--no-index", "--", "/dev/null", rel)
		if err == nil && res.code == 1 && strings.TrimSpace(res.stdout) != "" {
			return tabDiff{Status: diffNew, Text: res.stdout}
		}
	}
	return tabDiff{Status: diffNoChanges}
}
