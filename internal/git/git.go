package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Run executes a git command and returns stdout as a string
func Run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), stderr.String())
	}
	return strings.TrimSpace(out.String()), nil
}

// CurrentBranch returns the name of the current branch
func CurrentBranch() (string, error) {
	return Run("rev-parse", "--abbrev-ref", "HEAD")
}

// MergedBranches returns local branches that have been merged into the given base branch
func MergedBranches(base string) ([]string, error) {
	out, err := Run("branch", "--merged", base)
	if err != nil {
		return nil, err
	}
	var branches []string
	for _, b := range strings.Split(out, "\n") {
		b = strings.TrimSpace(b)
		// Skip the current branch (marked with *) and the base itself
		if b == "" || strings.HasPrefix(b, "*") || b == base {
			continue
		}
		branches = append(branches, b)
	}
	return branches, nil
}

// DeleteBranch deletes a local branch
func DeleteBranch(branch string) error {
	_, err := Run("branch", "-d", branch)
	return err
}

// BranchLastCommitTime returns the last commit time for a branch
func BranchLastCommitTime(branch string) (time.Time, error) {
	out, err := Run("log", "-1", "--format=%ci", branch)
	if err != nil {
		return time.Time{}, err
	}
	// git outputs: 2024-01-15 10:30:00 -0700
	t, err := time.Parse("2006-01-02 15:04:05 -0700", out)
	if err != nil {
		return time.Time{}, fmt.Errorf("parsing time %q: %w", out, err)
	}
	return t, nil
}

// AllLocalBranches returns all local branch names
func AllLocalBranches() ([]string, error) {
	out, err := Run("branch")
	if err != nil {
		return nil, err
	}
	var branches []string
	for _, b := range strings.Split(out, "\n") {
		b = strings.TrimSpace(strings.TrimPrefix(b, "* "))
		if b != "" {
			branches = append(branches, b)
		}
	}
	return branches, nil
}

// CommitsSince returns commit messages between the current HEAD and a base branch
func CommitsSince(base string) (string, error) {
	return Run("log", fmt.Sprintf("%s..HEAD", base), "--pretty=format:- %s")
}

// Diff returns the current staged+unstaged diff
func Diff() (string, error) {
	staged, _ := Run("diff", "--cached")
	unstaged, _ := Run("diff")
	combined := strings.TrimSpace(staged + "\n" + unstaged)
	if combined == "" || combined == "\n" {
		return "", fmt.Errorf("no changes detected — make sure you have staged or unstaged changes")
	}
	return combined, nil
}

// CommitsBetweenTags returns commit messages between two git tags
func CommitsBetweenTags(from, to string) (string, error) {
	return Run("log", fmt.Sprintf("%s..%s", from, to), "--pretty=format:- %s (%h)")
}

// Tags returns all git tags sorted by version
func Tags() ([]string, error) {
	out, err := Run("tag", "--sort=-version:refname")
	if err != nil {
		return nil, err
	}
	var tags []string
	for _, t := range strings.Split(out, "\n") {
		if t != "" {
			tags = append(tags, t)
		}
	}
	return tags, nil
}
