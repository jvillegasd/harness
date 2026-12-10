package install

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/jvillegasd/harness"
	"github.com/jvillegasd/harness/internal/checkout"
	"github.com/jvillegasd/harness/internal/models"
	"github.com/jvillegasd/harness/internal/statefile"
)

const assetsEnv = "HARNESS_ASSETS"

const stateVersion = 1

var (
	allClients = []string{"claude", "codex", "opencode", "antigravity"}

	allComponents    = []string{"packages", "mcps", "skills", "agents", "floor", "settings", "aliases"}
	configComponents = []string{"agents", "aliases", "floor", "mcps", "settings", "skills"}
)

var renamed = map[string]string{"policy": "floor", "mcp": "mcps"}

type entry struct {
	Path      string   `json:"path"`
	Component string   `json:"component"`
	Clients   []string `json:"clients"`
	Digest    string   `json:"sha256"`
	source    string
}

type state struct {
	Version   int                 `json:"version"`
	Installed map[string][]string `json:"installed"`
	Files     []entry             `json:"files"`

	Tools map[string]string `json:"tools,omitempty"`

	OpenCodeDefaults []string `json:"opencode_external_directory,omitempty"`

	Models json.RawMessage `json:"models,omitempty"`
	Review json.RawMessage `json:"review,omitempty"`
}

func (in *installer) updateState(change func(*state)) {
	s := in.loadState()
	change(&s)
	in.saveState(s)
}

func (s state) empty() bool {
	return len(s.Installed) == 0 && len(s.Tools) == 0
}

func (in *installer) codexHome() string { return filepath.Join(in.home, ".codex") }

func (in *installer) antigravityConfig() string { return filepath.Join(in.home, ".gemini", "config") }

func (in *installer) codex(args ...string) *exec.Cmd {
	cmd := models.CodexCommand(in.home, args...)
	cmd.Stderr = in.stderr
	return cmd
}

func (in *installer) stateDir() string { return filepath.Join(in.home, ".harness") }

func (in *installer) statePath() string { return filepath.Join(in.stateDir(), "state.json") }

func (in *installer) aliasesPath() string { return filepath.Join(in.stateDir(), "aliases.sh") }

func (in *installer) loadState() state {
	s := state{Version: stateVersion, Installed: map[string][]string{}, Tools: map[string]string{}}
	data, err := os.ReadFile(in.statePath())
	if errors.Is(err, fs.ErrNotExist) {
		return s
	}
	must(err)
	if err := json.Unmarshal(data, &s); err != nil || s.Version != stateVersion {
		die("Unreadable harness state %s; fix or delete it and re-run.", in.statePath())
	}
	if s.Installed == nil {
		s.Installed = map[string][]string{}
	}
	if s.Tools == nil {
		s.Tools = map[string]string{}
	}
	for _, name := range clientTools {
		delete(s.Tools, name)
	}

	for client, components := range s.Installed {
		for i, c := range components {
			if now, ok := renamed[c]; ok {
				components[i] = now
			}
		}
		s.Installed[client] = slices.Compact(sorted(components))
	}
	for i := range s.Files {
		if now, ok := renamed[s.Files[i].Component]; ok {
			s.Files[i].Component = now
		}
	}
	return s
}

func sorted(list []string) []string {
	out := slices.Clone(list)
	slices.Sort(out)
	return out
}

func (in *installer) saveState(s state) {
	must(statefile.Write(in.statePath(), s))
}

func (in *installer) extractAssets() func() {
	var assets fs.FS = harness.Assets
	if dir := os.Getenv(assetsEnv); dir != "" {
		assets = os.DirFS(dir)
	}
	tmp, err := os.MkdirTemp("", "harness-assets-*")
	must(err)

	if resolved, err := filepath.EvalSymlinks(tmp); err == nil {
		tmp = resolved
	}
	if err := os.CopyFS(tmp, assets); err != nil {
		_ = os.RemoveAll(tmp)
		die("Extracting the harness assets failed: %v", err)
	}
	in.dir = checkout.Checkout{Root: tmp}
	return func() { _ = os.RemoveAll(tmp) }
}

func digest(path string) string {
	info, err := os.Lstat(path)
	if err != nil {
		return ""
	}
	h := sha256.New()
	switch {
	case info.Mode()&fs.ModeSymlink != 0:
		fmt.Fprintf(h, "L %s\n", readlink(path))
	case !info.IsDir():
		data, err := os.ReadFile(path)
		must(err)
		h.Write(data)
	default:
		must(filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(path, p)
			switch {
			case d.Type()&fs.ModeSymlink != 0:
				fmt.Fprintf(h, "L %s %s\n", rel, readlink(p))
			case d.IsDir():
				fmt.Fprintf(h, "D %s\n", rel)
			default:
				data, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				fmt.Fprintf(h, "F %s %d\n", rel, len(data))
				h.Write(data)
			}
			return nil
		}))
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))
}

func copyManaged(source, dest string) {
	must(os.MkdirAll(filepath.Dir(dest), 0o755))
	next := dest + ".harness-next"
	must(os.RemoveAll(next))
	info, err := os.Stat(source)
	must(err)
	if info.IsDir() {
		must(os.CopyFS(next, os.DirFS(source)))
	} else {
		data, err := os.ReadFile(source)
		must(err)
		must(os.WriteFile(next, data, info.Mode().Perm()))
	}
	must(os.RemoveAll(dest))
	must(os.Rename(next, dest))
}

func (in *installer) removeManaged(e entry) {
	current := digest(e.Path)
	if current == "" {
		return
	}
	if current != e.Digest {
		in.warnFor(e.Component, "%s changed since the harness wrote it, so it stays.", e.Path)
		in.file(e.Component, "kept", e.Path)
		return
	}
	must(os.RemoveAll(e.Path))
	in.file(e.Component, "removed", e.Path)
}

func (in *installer) desired() []entry {
	var out []entry
	add := func(source, dest, component string, clients ...string) {
		out = append(out, entry{Path: dest, Component: component, Clients: clients, source: source})
	}
	for _, skill := range in.skills() {
		add(skill.Dir, filepath.Join(in.home, ".agents", "skills", skill.Name), "skills", "claude", "codex", "opencode")
		add(skill.Dir, filepath.Join(in.home, ".claude", "skills", skill.Name), "skills", "claude")
		add(skill.Dir, filepath.Join(in.antigravityConfig(), "skills", skill.Name), "skills", "antigravity")
	}
	add(in.dir.Floor(), filepath.Join(in.home, ".claude", "CLAUDE.md"), "floor", "claude")
	add(in.dir.Floor(), filepath.Join(in.codexHome(), "AGENTS.md"), "floor", "codex")
	add(in.dir.Floor(), filepath.Join(in.config, "opencode", "AGENTS.md"), "floor", "opencode")
	add(in.dir.Floor(), filepath.Join(in.antigravityConfig(), "GEMINI.md"), "floor", "antigravity")
	for _, pair := range in.agentRoots() {
		for _, definition := range entries(filepath.Join(in.agentOut(), pair[0])) {
			add(definition, filepath.Join(pair[1], filepath.Base(definition)), "agents", pair[0])
		}
	}
	add(in.dir.Aliases(), in.aliasesPath(), "aliases", allClients...)

	add(filepath.Join(in.dir.Clients(), "opencode", "plugins", "harness-resume.ts"), filepath.Join(in.config, "opencode", "plugins", "harness-resume.ts"), "settings", "opencode")

	add(filepath.Join(in.dir.Clients(), "codex", "rules", "harness.rules"), filepath.Join(in.codexHome(), "rules", "harness.rules"), "settings", "codex")
	return out
}

func (s state) needed(e entry) bool {
	return slices.ContainsFunc(e.Clients, func(client string) bool {
		return slices.Contains(s.Installed[client], e.Component)
	})
}
