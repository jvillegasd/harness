package models

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/jvillegasd/harness/internal/ui"
)

// This file is tier handling: which client and model serve each kind of work,
// and the `harness models tier` commands that change it.

// Tiers name the kinds of work a model is meant for, strongest first.
var Tiers = []string{"heavy", "high", "standard", "fast"}

// fallback is the tier a tier falls back to when its model is unavailable.
var fallback = map[string]string{"heavy": "high"}

// tierModels is each client's default model family for a tier: Claude's
// alias, and the suffix of Codex's and Antigravity's model slugs. OpenCode
// has no tier names. Claude's heavy defaults to opus, since fable is not on
// every plan; a human who has fable names it with tier set heavy --client claude --model fable.
var tierModels = map[string]map[string]string{
	"claude":      {"heavy": "opus", "high": "opus", "standard": "sonnet", "fast": "haiku"},
	"codex":       {"heavy": "astra", "high": "sol", "standard": "terra", "fast": "luna"},
	"antigravity": {"heavy": "neon", "high": "neon", "standard": "carbon", "fast": "hydrogen"},
}

// claudeTiers is the tier each Claude alias was made for.
var claudeTiers = map[string]string{"fable": "heavy", "opus": "high", "sonnet": "standard", "haiku": "fast"}

const defaultPreset = "balanced"

// Presets choose the client that serves each tier.
var Presets = map[string]map[string]string{
	"balanced":    {"heavy": "claude", "high": "claude", "standard": "codex", "fast": "claude"},
	"claude":      {"heavy": "claude", "high": "claude", "standard": "claude", "fast": "claude"},
	"codex":       {"heavy": "codex", "high": "codex", "standard": "codex", "fast": "codex"},
	"antigravity": {"heavy": "antigravity", "high": "antigravity", "standard": "antigravity", "fast": "antigravity"},
}

var retiredPresets = map[string]bool{"performance": true, "economy": true, "diversity": true}

// Binding is the client that serves a tier, and any model named for a
// client instead of the tier's newest.
type Binding struct {
	Client    string            `json:"client,omitempty"`
	Models    map[string]string `json:"models,omitempty"`
	Effort    string            `json:"effort,omitempty"`
	Fallbacks []string          `json:"fallbacks,omitempty"`
}

// binding is the tier's binding with the preset's client filled in.
func (c Choice) binding(tier string) (Binding, string) {
	preset := c.preset()
	b, set := c.Tiers[tier]
	source := "preset:" + preset
	if set && b.Client != "" {
		source = "set"
	}
	if b.Client == "" {
		b.Client = Presets[preset][tier]
	}
	return b, source
}

func (c Choice) preset() string {
	return cmp.Or(c.Preset, defaultPreset)
}

// Model resolves the model a client runs for a tier: the one named for the
// tier, else the tier's alias on Claude or newest listed slug on Codex.
// OpenCode has no tier names, so it needs a named model.
func (c Choice) Model(tier, client string, cat *Catalog) (string, error) {
	b, _ := c.binding(tier)
	if model := b.Models[client]; model != "" {
		return model, Runnable(client, model, "", cat)
	}
	switch client {
	case "claude":
		return tierModels["claude"][tier], nil
	case "codex":
		listed, err := cat.Codex()
		if err != nil {
			return "", err
		}
		if model := newestCodex(listed, tierModels["codex"][tier]); model != "" {
			return model, nil
		}
		return "", fmt.Errorf("codex lists no %s (%s) model; run `codex debug models`: %w", tier, tierModels["codex"][tier], ErrNotListed)
	case "antigravity":
		listed, err := cat.Antigravity()
		if err != nil {
			return "", err
		}
		if model := newestAntigravity(listed, tierModels["antigravity"][tier]); model != "" {
			return model, nil
		}
		return "", fmt.Errorf("antigravity lists no %s (%s) model; run `agy models`: %w", tier, tierModels["antigravity"][tier], ErrNotListed)
	}
	return "", fmt.Errorf("opencode has no model for the %s tier; run `harness models tier set %s --client opencode --model <provider/model>`: %w", tier, tier, ErrNotListed)
}

// newestCodex returns the listed slug of the family with the highest version,
// such as gpt-6.2-sol over gpt-6.1-sol.
func newestCodex(listed []string, family string) string {
	best, bestVersion := "", []int(nil)
	for _, slug := range listed {
		rest, ok := strings.CutSuffix(slug, "-"+family)
		if !ok {
			continue
		}
		version := versionOf(rest)
		if best == "" || slices.Compare(version, bestVersion) > 0 {
			best, bestVersion = slug, version
		}
	}
	return best
}

// newestAntigravity returns the listed versioned slug of the family with the
// highest version, such as gemini-4-neon over gemini-3-neon, skipping
// unversioned variants such as gemini-pro-orchestrator-neon.
func newestAntigravity(listed []string, family string) string {
	best, bestVersion := "", []int(nil)
	for _, slug := range listed {
		rest, ok := strings.CutSuffix(slug, "-"+family)
		if !ok {
			continue
		}
		version := versionOf(rest)
		if len(version) == 0 {
			continue
		}
		if best == "" || slices.Compare(version, bestVersion) > 0 {
			best, bestVersion = slug, version
		}
	}
	return best
}

func versionOf(s string) []int {
	var out []int
	for _, part := range regexp.MustCompile(`[0-9]+`).FindAllString(s, -1) {
		n, _ := strconv.Atoi(part)
		out = append(out, n)
	}
	return out
}

// TierOf names the tier of a Claude alias or a Codex/Antigravity slug, or "".
func TierOf(client, model string) string {
	if client == "claude" {
		return claudeTiers[model]
	}
	if client == "antigravity" {
		for _, tier := range []string{"high", "standard", "fast"} {
			if rest, ok := strings.CutSuffix(model, "-"+tierModels[client][tier]); ok && len(versionOf(rest)) > 0 {
				return tier
			}
		}
		return ""
	}
	for tier, family := range tierModels[client] {
		if strings.HasSuffix(model, "-"+family) {
			return tier
		}
	}
	return ""
}

// pin names the model a client runs for a tier, unless one is named already.
func (c *Choice) pin(tier, client, model string) {
	b := c.Tiers[tier]
	if b.Models[client] != "" {
		return
	}
	b.Models = maps.Clone(b.Models)
	if b.Models == nil {
		b.Models = map[string]string{}
	}
	b.Models[client] = model
	if c.Tiers == nil {
		c.Tiers = map[string]Binding{}
	}
	c.Tiers[tier] = b
}

func knownTier(tier string) error {
	if !slices.Contains(Tiers, tier) {
		return fmt.Errorf("unknown tier %q; choose %s", tier, strings.Join(Tiers, ", "))
	}
	return nil
}

func checkBinding(tier string, b Binding) error {
	if err := knownTier(tier); err != nil {
		return err
	}
	if b.Client != "" && !slices.Contains(Clients, b.Client) {
		return fmt.Errorf("unknown client %q; choose %s", b.Client, strings.Join(Clients, ", "))
	}
	if !knownEffort(b.Effort) {
		return fmt.Errorf("unknown effort %q", b.Effort)
	}
	if err := checkClients(b.Fallbacks, "fallback"); err != nil {
		return err
	}
	if (b.Client == "opencode" || slices.Contains(b.Fallbacks, "opencode")) && b.Models["opencode"] == "" {
		return fmt.Errorf("opencode requires a pinned model for %s; use --client opencode --model <provider/model>", tier)
	}
	for client, model := range b.Models {
		if err := modelShape(client, model); err != nil {
			return fmt.Errorf("%s: %v", tier, err)
		}
	}
	return nil
}

func presetNames() []string {
	return slices.Sorted(maps.Keys(Presets))
}

// tierCommand runs `harness models tier <sub>` and reports whether it saved.
func tierCommand(path string, args []string, stdout io.Writer) (bool, error) {
	if len(args) == 0 {
		return false, errors.New("tier takes show, preset, set, or reset")
	}
	sub, rest := args[0], args[1:]
	if sub == "reset" {
		return resetTier(path, rest)
	}
	choice, err := Load(path)
	if err != nil {
		return false, err
	}
	switch sub {
	case "show":
		asJSON, err := jsonFlag("tier show", rest)
		if err != nil {
			return false, err
		}
		rep := choice.report(new(Catalog))
		if asJSON {
			return false, writeJSON(stdout, map[string]any{"preset": rep.Preset, "tiers": rep.Tiers})
		}
		drawTiers(ui.For(stdout), rep, stdout)
		return false, nil
	case "preset":
		choice, err = setPreset(choice, rest)
	case "set":
		choice, err = setTier(choice, rest, new(Catalog))
	default:
		return false, fmt.Errorf("unknown tier command %q; choose show, preset, set, or reset", sub)
	}
	if err != nil {
		return false, err
	}
	return true, Save(path, choice)
}

// setPreset applies `tier preset <name>`.
func setPreset(choice Choice, args []string) (Choice, error) {
	if len(args) != 1 {
		return choice, fmt.Errorf("tier preset takes one name: %s", strings.Join(presetNames(), ", "))
	}
	if _, ok := Presets[args[0]]; !ok {
		return choice, fmt.Errorf("unknown preset %q; choose %s", args[0], strings.Join(presetNames(), ", "))
	}
	choice.Preset = args[0]
	return choice, nil
}

// setTier applies a partial edit to the stored tier binding.
func setTier(choice Choice, args []string, cat *Catalog) (Choice, error) {
	const want = "tier set takes <tier> [--client <c>] [--model <m>] [--effort <e>] [--fallback <c1,c2,...>]"
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return choice, errors.New(want)
	}
	tier := args[0]
	fs := flag.NewFlagSet("tier set", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	client := fs.String("client", "", "")
	model := fs.String("model", "", "")
	effort := fs.String("effort", "", "")
	cascade := fs.String("fallback", "", "")
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
		return choice, errors.New(want)
	}
	if err := knownTier(tier); err != nil {
		if knownRole(tier) == nil {
			return choice, fmt.Errorf("%s is a role; set it with `harness models role set %s`", tier, tier)
		}
		return choice, err
	}
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if len(given) == 0 || (given["client"] && *client == "") || (given["model"] && *client == "") {
		return choice, errors.New(want)
	}
	b := choice.Tiers[tier]
	if *client != "" {
		b.Client = *client
	}
	primary := cmp.Or(b.Client, Presets[choice.preset()][tier])
	if given["effort"] {
		b.Effort = *effort
	}
	if given["fallback"] {
		b.Fallbacks = clientList(*cascade)
		if slices.Contains(b.Fallbacks, primary) {
			return choice, fmt.Errorf("duplicate client %q: already the primary client", primary)
		}
	} else if *client != "" && slices.Contains(b.Fallbacks, primary) {
		b.Fallbacks = slices.DeleteFunc(slices.Clone(b.Fallbacks), func(c string) bool { return c == primary })
	}
	if *model != "" {
		b.Models = maps.Clone(b.Models)
		if b.Models == nil {
			b.Models = map[string]string{}
		}
		b.Models[*client] = *model
	} else if *client != "" && *client != "opencode" && b.Models[*client] != "" {
		b.Models = maps.Clone(b.Models)
		delete(b.Models, *client)
	}
	if err := checkBinding(tier, b); err != nil {
		return choice, err
	}
	choice.Tiers = maps.Clone(choice.Tiers)
	if choice.Tiers == nil {
		choice.Tiers = map[string]Binding{}
	}
	choice.Tiers[tier] = b
	if *model != "" || (given["effort"] && b.Effort != "") {
		model, err := choice.Model(tier, primary, cat)
		if err != nil {
			return choice, err
		}
		if given["effort"] && b.Effort != "" {
			if err := Runnable(primary, model, b.Effort, cat); err != nil {
				return choice, err
			}
		}
	}
	return choice, nil
}

// resetTier drops one tier's setting, or every tier setting and the preset,
// starting from forReset so it clears a migrated pin and a bad one alike.
func resetTier(path string, args []string) (bool, error) {
	if len(args) > 1 {
		return false, errors.New("tier reset takes at most one tier")
	}
	choice, err := forReset(path)
	if err != nil {
		return false, err
	}
	if len(args) == 0 {
		if choice.Preset == "" && len(choice.Tiers) == 0 {
			return false, nil
		}
		choice.Preset, choice.Tiers = "", nil
		return true, Save(path, choice)
	}
	if err := knownTier(args[0]); err != nil {
		return false, err
	}
	if _, ok := choice.Tiers[args[0]]; !ok {
		return false, nil
	}
	delete(choice.Tiers, args[0])
	return true, Save(path, choice)
}
