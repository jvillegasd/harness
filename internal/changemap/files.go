package changemap

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/jvillegasd/harness/internal/run"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

var (
	ErrNotRepo     = errors.New("not inside a git repository")
	ErrUnknownBase = errors.New("unknown base ref")
)

// Lines is how many lines a change added and deleted in one file.
type Lines struct {
	Added   int
	Deleted int
}

type Changes struct {
	Base      string
	MergeBase string
	Files     []string
	Lines     map[string]Lines
}

func Root(dir string) (string, error) {
	out, err := run.Git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", ErrNotRepo
	}
	return strings.TrimSpace(out), nil
}

func DefaultBase(root string) string {
	for _, ref := range []string{"origin/HEAD", "main", "master"} {
		if resolves(root, ref) {
			return ref
		}
	}
	return "main"
}

func resolves(root, ref string) bool {
	if strings.HasPrefix(ref, "-") {
		return false
	}
	_, err := run.Git(root, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	return err == nil
}

func Changed(root, base string) (Changes, error) {
	if !resolves(root, base) {
		return Changes{}, fmt.Errorf("%w %q", ErrUnknownBase, base)
	}
	mergeBase, err := run.Git(root, "merge-base", "HEAD", base)
	if err != nil {
		return Changes{}, err
	}
	mergeBase = strings.TrimSpace(mergeBase)
	tracked, err := run.GitRaw(root, "diff", "--name-only", "--no-renames", "-z", mergeBase)
	if err != nil {
		return Changes{}, err
	}
	untracked, err := run.GitRaw(root, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return Changes{}, err
	}
	numstat, err := run.GitRaw(root, "diff", "--numstat", "--no-renames", "-z", mergeBase)
	if err != nil {
		return Changes{}, err
	}
	lines := parseNumstat(numstat)
	var files []string
	for _, listing := range [][]byte{tracked, untracked} {
		for _, name := range strings.Split(string(listing), "\x00") {
			if name != "" {
				files = append(files, name)
			}
		}
	}
	for _, name := range strings.Split(string(untracked), "\x00") {
		if name == "" {
			continue
		}
		lines[name] = countLines(filepath.Join(root, filepath.FromSlash(name)))
	}
	slices.Sort(files)
	files = slices.Compact(files)
	return Changes{Base: base, MergeBase: mergeBase, Files: files, Lines: lines}, nil
}

func parseNumstat(raw []byte) map[string]Lines {
	lines := map[string]Lines{}
	for _, entry := range strings.Split(string(raw), "\x00") {
		if entry == "" {
			continue
		}
		fields := strings.SplitN(entry, "\t", 3)
		if len(fields) != 3 {
			continue
		}
		added, errA := strconv.Atoi(fields[0])
		deleted, errD := strconv.Atoi(fields[1])
		if errA != nil || errD != nil {
			continue
		}
		lines[fields[2]] = Lines{Added: added, Deleted: deleted}
	}
	return lines
}

func countLines(path string) Lines {
	raw, err := os.ReadFile(path)
	if err != nil || bytes.IndexByte(raw, 0) >= 0 {
		return Lines{}
	}
	n := bytes.Count(raw, []byte("\n"))
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		n++
	}
	return Lines{Added: n}
}
