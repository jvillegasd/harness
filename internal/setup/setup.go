// Package setup configures a repository for the harness in tracker, local, or
// stealth mode.
package setup

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"

	"github.com/jvillegasd/harness/internal/changemap"
	"github.com/jvillegasd/harness/internal/cli"
	"github.com/jvillegasd/harness/internal/resume"
	"github.com/jvillegasd/harness/internal/run"
	"github.com/jvillegasd/harness/internal/ui"
)

const usage = `Usage: harness setup [--mode tracker|local|stealth] [--tracker <name>]

Configure this repository for the harness and print what was written.

  --mode     tracker  commit docs/agents/harness.json with a tracker
             local    commit docs/agents/harness.json without one
             stealth  keep the config outside the tree, in
                      <git-common-dir>/harness/harness.json, shared by every
                      linked worktree, and exclude /docs/agents/ in
                      <git-common-dir>/info/exclude
             Without it in a terminal, setup runs interactively. In a
             non-interactive shell, it keeps the existing mode, or picks
             tracker when the repository has a GitHub remote and local
             otherwise.
  --tracker  Tracker name for tracker mode (default: github when detected)

Existing JSON keys are preserved. criticalPaths keeps its entries and gains
globs proposed from the repository's own directories (auth, payments,
migrations, infra, terraform, k8s, schemas, and similar). Every glob is
validated before anything is written.
`

const docsAgents = "/docs/agents/"

var modes = []string{"tracker", "local", "stealth"}

// criticalDirNames are directory names whose presence marks a one-way door.
var criticalDirNames = []string{
	"auth", "payments", "migrations", "infra", "terraform", "k8s",
	"schemas", "schema", "security", "secrets",
}

var skipDirs = []string{
	".git", "node_modules", "vendor", "dist", "build", "target",
	".venv", "venv", "__pycache__", ".next", ".cache", "testdata",
}

var isInteractive = func(stdin io.Reader, stdout io.Writer) bool {
	inFile, okIn := stdin.(*os.File)
	outFile, okOut := stdout.(*os.File)
	return okIn && okOut && term.IsTerminal(inFile.Fd()) && term.IsTerminal(outFile.Fd())
}

type repoContext struct {
	root            string
	github          bool
	existingMode    string
	existingSource  changemap.Source
	existingTracker string
	hasCommitted    bool
}

func probeRepo(root string) repoContext {
	remote, _ := run.Git(root, "remote", "-v")
	ctx := repoContext{
		root:   root,
		github: strings.Contains(remote, "github.com"),
	}
	if existing, source, err := changemap.LoadRepoConfig(root); err == nil {
		ctx.existingMode = existing.Mode
		ctx.existingSource = source
		ctx.existingTracker = existing.Tracker
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(changemap.ConfigPath))); err == nil {
		ctx.hasCommitted = true
	}
	return ctx
}

func (c repoContext) currentMode() string {
	if c.existingMode != "" {
		return c.existingMode
	}
	if c.existingSource == changemap.SourceStealth {
		return "stealth"
	}
	return ""
}

func (c repoContext) defaultMode() string {
	if cur := c.currentMode(); cur != "" {
		return cur
	}
	if c.github {
		return "tracker"
	}
	return "local"
}

func (c repoContext) defaultTracker() string {
	if c.existingTracker != "" {
		return c.existingTracker
	}
	if c.github {
		return "github"
	}
	return ""
}

type plan struct {
	root       string
	mode       string
	tracker    string
	target     string
	paths      []string
	body       []byte
	baseExists bool
	baseRaw    []byte
}

func readRawFile(path string) (bool, []byte, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, err
	}
	return true, raw, nil
}

func planChanged(pl plan) (bool, error) {
	exists, raw, err := readRawFile(pl.target)
	if err != nil {
		return false, err
	}
	return exists != pl.baseExists || !bytes.Equal(raw, pl.baseRaw), nil
}

func preparePlan(ctx repoContext, mode, tracker string) (plan, error) {
	if mode != "tracker" {
		tracker = ""
	}
	target := filepath.Join(ctx.root, filepath.FromSlash(changemap.ConfigPath))
	if mode == "stealth" {
		var err error
		target, err = changemap.StealthPath(ctx.root)
		if err != nil {
			return plan{}, err
		}
	}

	baseExists, baseRaw, err := readRawFile(target)
	if err != nil {
		return plan{}, err
	}
	doc, err := decodeDoc(target, baseExists, baseRaw)
	if err != nil {
		return plan{}, err
	}
	if mode == "tracker" && tracker == "" {
		var existingTracker string
		if raw, ok := doc["tracker"]; ok {
			_ = json.Unmarshal(raw, &existingTracker)
		}
		if existingTracker != "" {
			tracker = existingTracker
		} else if ctx.github {
			tracker = "github"
		} else {
			return plan{}, errors.New("no GitHub remote to detect a tracker from; pass --tracker <name>")
		}
	}
	paths, err := mergeCriticalPaths(doc, ctx.root)
	if err != nil {
		return plan{}, fmt.Errorf("%v; nothing was written", err)
	}

	setString(doc, "mode", mode)
	switch mode {
	case "tracker":
		setString(doc, "tracker", tracker)
	case "local":
		delete(doc, "tracker")
	}
	if len(paths) > 0 {
		raw, err := json.Marshal(paths)
		if err != nil {
			return plan{}, err
		}
		doc["criticalPaths"] = raw
	}

	body, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return plan{}, err
	}
	body = append(body, '\n')
	return plan{
		root:       ctx.root,
		mode:       mode,
		tracker:    tracker,
		target:     target,
		paths:      paths,
		body:       body,
		baseExists: baseExists,
		baseRaw:    baseRaw,
	}, nil
}

func writePlan(pl plan) error {
	if err := os.MkdirAll(filepath.Dir(pl.target), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(pl.target, pl.body, 0o644); err != nil {
		return err
	}
	if pl.mode == "stealth" {
		if err := resume.ExcludePath(pl.root, docsAgents); err != nil {
			return fmt.Errorf("wrote %s but could not exclude %s: %v", pl.target, docsAgents, err)
		}
	}
	return nil
}

func printSummary(stdout io.Writer, ctx repoContext, pl plan) {
	fmt.Fprintf(stdout, "harness setup: mode %s\n", pl.mode)
	fmt.Fprintf(stdout, "config: %s\n", pl.target)
	fmt.Fprintf(stdout, "tracker: %s\n", orNone(pl.tracker))
	fmt.Fprintf(stdout, "criticalPaths: %s\n", orNone(strings.Join(pl.paths, ", ")))
	if pl.mode == "stealth" && ctx.hasCommitted {
		fmt.Fprintf(stdout, "note: %s still takes precedence over the stealth config; remove it to switch\n", changemap.ConfigPath)
	}
}

func Command(args []string, stdout, stderr io.Writer) int {
	return runCommand(args, os.Stdin, stdout, stderr)
}

func runCommand(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("setup", flag.ContinueOnError)
	mode := flags.String("mode", "", "")
	tracker := flags.String("tracker", "", "")
	positional, code := cli.Parse("harness setup", flags, args, usage, stdout, stderr)
	if code >= 0 {
		return code
	}
	if len(positional) != 0 {
		fmt.Fprintf(stderr, "harness setup: unexpected argument %q; run harness setup --help\n", positional[0])
		return 2
	}
	if *mode != "" && !slices.Contains(modes, *mode) {
		fmt.Fprintf(stderr, "harness setup: unknown mode %q; use tracker, local, or stealth\n", *mode)
		return 2
	}
	if *tracker != "" && *mode != "" && *mode != "tracker" {
		fmt.Fprintf(stderr, "harness setup: --tracker applies only to tracker mode, not %s\n", *mode)
		return 2
	}

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "harness setup: %v\n", err)
		return 1
	}
	root, err := changemap.Root(cwd)
	if err != nil {
		fmt.Fprintf(stderr, "harness setup: %v; run it inside the repository to configure\n", err)
		return 2
	}

	ctx := probeRepo(root)
	var pl plan
	if *mode == "" && isInteractive(stdin, stdout) {
		p := newPicker(ctx, *tracker)
		p.style = ui.For(stdout)
		final, err := tea.NewProgram(p, tea.WithOutput(stdout), tea.WithInput(stdin)).Run()
		if err != nil {
			fmt.Fprintf(stderr, "harness setup: %v\n", err)
			return 1
		}
		res := final.(picker)
		if !res.done {
			fmt.Fprintln(stdout, "nothing written")
			return 0
		}
		pl = res.plan
	} else {
		selectedMode := *mode
		if selectedMode == "" {
			if *tracker != "" {
				selectedMode = "tracker"
			} else {
				selectedMode = ctx.defaultMode()
			}
		}
		pl, err = preparePlan(ctx, selectedMode, *tracker)
		if err != nil {
			fmt.Fprintf(stderr, "harness setup: %v\n", err)
			return 2
		}
	}

	if err := writePlan(pl); err != nil {
		fmt.Fprintf(stderr, "harness setup: %v\n", err)
		return 1
	}
	printSummary(stdout, ctx, pl)
	return 0
}

func orNone(value string) string {
	if value == "" {
		return "none"
	}
	return value
}

func setString(doc map[string]json.RawMessage, key, value string) {
	raw, _ := json.Marshal(value)
	doc[key] = raw
}

func decodeDoc(path string, exists bool, raw []byte) (map[string]json.RawMessage, error) {
	if !exists {
		return map[string]json.RawMessage{}, nil
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	if doc == nil {
		doc = map[string]json.RawMessage{}
	}
	return doc, nil
}

func mergeCriticalPaths(doc map[string]json.RawMessage, root string) ([]string, error) {
	var paths []string
	if raw, ok := doc["criticalPaths"]; ok {
		if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return nil, fmt.Errorf("criticalPaths must be an array of glob strings, got null")
		}
		if err := json.Unmarshal(raw, &paths); err != nil {
			return nil, fmt.Errorf("criticalPaths must be an array of glob strings: %v", err)
		}
	}
	paths = append(paths, ProposeCriticalPaths(root)...)
	seen := map[string]bool{}
	kept := paths[:0]
	for _, glob := range paths {
		if err := changemap.ValidateGlob(glob); err != nil {
			return nil, fmt.Errorf("criticalPaths entry %q: %v", glob, err)
		}
		if !seen[glob] {
			seen[glob] = true
			kept = append(kept, glob)
		}
	}
	return kept, nil
}

// ProposeCriticalPaths lists repo-relative globs for existing directories that
// usually hold one-way-door code.
func ProposeCriticalPaths(root string) []string {
	var found []string
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !entry.IsDir() {
			return nil
		}
		if path == root {
			return nil
		}
		name := entry.Name()
		if strings.HasPrefix(name, ".") || slices.Contains(skipDirs, name) {
			return fs.SkipDir
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		if slices.Contains(criticalDirNames, name) {
			found = append(found, filepath.ToSlash(rel)+"/**")
			return fs.SkipDir
		}
		return nil
	})
	sort.Strings(found)
	return slices.Compact(found)
}
