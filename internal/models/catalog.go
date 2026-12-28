package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// This file is what each client can run on this machine: the models its
// catalog lists and the efforts each model takes.

var Clients = []string{"claude", "codex", "opencode", "antigravity"}

var claudeEfforts = map[string][]string{
	"fable":  {"", "low", "medium", "high", "xhigh", "max"},
	"opus":   {"", "low", "medium", "high", "xhigh", "max"},
	"sonnet": {"", "low", "medium", "high", "xhigh", "max"},
	"haiku":  {""},
}

var openaiEfforts = []string{"", "none", "minimal", "low", "medium", "high", "xhigh"}

var codexEfforts = []string{"", "low", "medium", "high", "xhigh", "max", "ultra"}

var antigravityEffortsOrder = []string{"none", "low", "medium", "high", "xhigh", "max"}

var (
	claudeModel = regexp.MustCompile(`^(fable|opus|sonnet|haiku|claude-[a-z0-9.-]+)$`)
	codexModel  = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`)
)

// Neon runs at one effort on every launch, whatever a tier or a launch asks for, when it lists that effort.
const neonEffort = "medium"

var neonModel = regexp.MustCompile(`^gemini-[0-9][a-z0-9.-]*-neon$`)

var ErrNotListed = errors.New("not listed")

type Catalog struct {
	opencode, codex, antigravity          []string
	codexEfforts, antigravityEfforts      map[string][]string
	opencodeErr, codexErr, antigravityErr error
	opencodeDone, codexDone, agyDone      bool
}

func (c *Catalog) OpenCode() ([]string, error) {
	if !c.opencodeDone {
		c.opencodeDone = true
		out, err := exec.Command("opencode", "models").Output()
		if err != nil {
			c.opencodeErr = fmt.Errorf("listing OpenCode models failed: %v", err)
		} else {
			c.opencode = strings.Fields(string(out))
		}
	}
	return c.opencode, c.opencodeErr
}

func (c *Catalog) Codex() ([]string, error) {
	if !c.codexDone {
		c.codexDone = true
		c.codex, c.codexEfforts, c.codexErr = codexCatalog()
	}
	return c.codex, c.codexErr
}

func (c *Catalog) CodexEfforts(model string) []string {
	if _, err := c.Codex(); err != nil {
		return []string{""}
	}
	return append([]string{""}, c.codexEfforts[model]...)
}

func (c *Catalog) Antigravity() ([]string, error) {
	if !c.agyDone {
		c.agyDone = true
		c.antigravity, c.antigravityEfforts, c.antigravityErr = antigravityCatalog()
	}
	return c.antigravity, c.antigravityErr
}

func (c *Catalog) AntigravityEfforts(model string) []string {
	if _, err := c.Antigravity(); err != nil {
		return []string{""}
	}
	return append([]string{""}, c.antigravityEfforts[model]...)
}

// defaultEffort is the effort a launch falls back to when the model does not take the one asked for: medium on
// Antigravity, whose own default is high, else empty, the client's default.
func (c *Catalog) defaultEffort(client, model string) string {
	if client == "antigravity" && slices.Contains(c.AntigravityEfforts(model), "medium") {
		return "medium"
	}
	return ""
}

func antigravityCatalog() ([]string, map[string][]string, error) {
	out, err := exec.Command("agy", "models").Output()
	if err != nil {
		return nil, nil, fmt.Errorf("listing Antigravity models failed: %v", err)
	}
	var slugs []string
	seen := map[string]bool{}
	efforts := map[string][]string{}
	// Check longer suffixes before shorter ones (xhigh before high).
	suffixes := []string{"xhigh", "medium", "high", "low", "max", "none"}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		raw := fields[0]
		base, effort := raw, ""
		for _, s := range suffixes {
			if b, ok := strings.CutSuffix(raw, "-"+s); ok && b != "" {
				base, effort = b, s
				break
			}
		}
		if !seen[base] {
			seen[base] = true
			slugs = append(slugs, base)
		}
		if effort != "" && !slices.Contains(efforts[base], effort) {
			efforts[base] = append(efforts[base], effort)
		}
	}
	for base, list := range efforts {
		slices.SortFunc(list, func(a, b string) int {
			return slices.Index(antigravityEffortsOrder, a) - slices.Index(antigravityEffortsOrder, b)
		})
		if neonModel.MatchString(base) && slices.Contains(list, neonEffort) {
			list = []string{neonEffort}
		}
		efforts[base] = list
	}
	return slugs, efforts, nil
}

func codexCatalog() ([]string, map[string][]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, nil, err
	}
	out, err := CodexCommand(home, "debug", "models").Output()
	if err != nil {
		return nil, nil, fmt.Errorf("listing Codex models failed: %v", err)
	}
	var catalog struct {
		Models []struct {
			Slug       string `json:"slug"`
			Visibility string `json:"visibility"`
			Levels     []struct {
				Effort string `json:"effort"`
			} `json:"supported_reasoning_levels"`
		} `json:"models"`
	}
	if err := json.Unmarshal(out, &catalog); err != nil {
		return nil, nil, fmt.Errorf("reading Codex's model catalog failed: %v", err)
	}
	var slugs []string
	efforts := map[string][]string{}
	for _, m := range catalog.Models {
		if m.Visibility != "list" {
			continue
		}
		slugs = append(slugs, m.Slug)
		for _, level := range m.Levels {
			efforts[m.Slug] = append(efforts[m.Slug], level.Effort)
		}
	}
	return slugs, efforts, nil
}

func CodexCommand(home string, args ...string) *exec.Cmd {
	cmd := exec.Command("codex", args...)
	cmd.Env = CodexEnv(home)
	return cmd
}

func CodexEnv(home string) []string {
	return append(os.Environ(), "CODEX_HOME="+filepath.Join(home, ".codex"))
}

// Runnable reports whether this machine lists the model, and the model the
// effort, when the client publishes a catalog.
func Runnable(client, model, effort string, cat *Catalog) error {
	switch client {
	case "claude":
		if efforts, ok := claudeEfforts[model]; ok && !slices.Contains(efforts, effort) {
			return fmt.Errorf("claude %s does not support effort %q", model, effort)
		}
	case "opencode":
		listed, err := cat.OpenCode()
		if err != nil {
			return err
		}
		if !slices.Contains(listed, model) {
			return fmt.Errorf("opencode has no model %q; run `opencode models`: %w", model, ErrNotListed)
		}
		if effort != "" && (!strings.HasPrefix(model, "openai/") || !slices.Contains(openaiEfforts, effort)) {
			return fmt.Errorf("opencode sends effort only as OpenAI's reasoningEffort, so %q is unsupported for %s", effort, model)
		}
	case "codex":
		listed, err := cat.Codex()
		if err != nil {
			return err
		}
		if !slices.Contains(listed, model) {
			return fmt.Errorf("codex has no model %q; run `codex debug models`: %w", model, ErrNotListed)
		}
		if effort != "" && !slices.Contains(cat.codexEfforts[model], effort) {
			return fmt.Errorf("codex %s does not support effort %q", model, effort)
		}
	case "antigravity":
		listed, err := cat.Antigravity()
		if err != nil {
			return err
		}
		if !slices.Contains(listed, model) {
			return fmt.Errorf("antigravity has no model %q; run `agy models`: %w", model, ErrNotListed)
		}
		if effort != "" && !slices.Contains(cat.antigravityEfforts[model], effort) {
			if neonModel.MatchString(model) && slices.Contains(cat.antigravityEfforts[model], neonEffort) {
				return fmt.Errorf("the harness runs %s at %s effort only, not %q", model, neonEffort, effort)
			}
			return fmt.Errorf("antigravity %s does not support effort %q", model, effort)
		}
	}
	return nil
}

func modelShape(client, model string) error {
	switch client {
	case "claude":
		if !claudeModel.MatchString(model) {
			return fmt.Errorf("unknown Claude model %q; choose fable, opus, sonnet, haiku, or a claude- model id", model)
		}
	case "codex":
		if !codexModel.MatchString(model) {
			return fmt.Errorf("codex model %q is not a model slug; run `codex debug models`", model)
		}
	case "antigravity":
		if !codexModel.MatchString(model) {
			return fmt.Errorf("antigravity model %q is not a model slug; run `agy models`", model)
		}
	case "opencode":
		if !strings.Contains(model, "/") {
			return fmt.Errorf("opencode model %q is not a provider/model id", model)
		}
	default:
		return fmt.Errorf("unknown client %q; choose %s", client, strings.Join(Clients, ", "))
	}
	return nil
}
