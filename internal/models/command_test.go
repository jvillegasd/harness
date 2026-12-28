package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const codexListing = `{"models":[` +
	`{"slug":"gpt-6-luna","visibility":"list","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"}]},` +
	`{"slug":"gpt-6.1-terra","visibility":"list","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"}]},` +
	`{"slug":"gpt-6-sol","visibility":"list","supported_reasoning_levels":[{"effort":"low"}]},` +
	`{"slug":"gpt-6.1-sol","visibility":"list","supported_reasoning_levels":[{"effort":"low"},{"effort":"high"},{"effort":"ultra"}]},` +
	`{"slug":"gpt-5.6-sol","visibility":"list","supported_reasoning_levels":[{"effort":"low"}]},` +
	`{"slug":"gpt-9-sol","visibility":"hide","supported_reasoning_levels":[{"effort":"low"}]}]}`

const agyListing = "gemini-3-neon-high\tGemini 3 Neon (High)\n" +
	"gemini-4-neon-high\tGemini 4 Neon (High)\n" +
	"gemini-4-neon-xhigh\tGemini 4 Neon (XHigh)\n" +
	"gemini-4-neon-medium\tGemini 4 Neon (Medium)\n" +
	"gemini-4-neon-low\tGemini 4 Neon (Low)\n" +
	"gemini-4-carbon-medium\tGemini 4 Carbon (Medium)\n" +
	"gemini-4-carbon-high\tGemini 4 Carbon (High)\n" +
	"gemini-4-carbon-low\tGemini 4 Carbon (Low)\n" +
	"gemini-4-hydrogen-low\tGemini 4 Hydrogen (Low)\n" +
	"gemini-4-hydrogen-medium\tGemini 4 Hydrogen (Medium)\n" +
	"gemini-4-hydrogen-high\tGemini 4 Hydrogen (High)\n" +
	"gemini-pro-orchestrator-neon\tOrchestrator (Neon)\n"

// listingPath puts stand-in opencode, codex, and agy binaries on PATH.
func listingPath(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", "/elsewhere")
	scripts := map[string]string{
		"opencode": "#!/bin/sh\ncase \"$1\" in models) printf 'opencode-go/glm-5.3\\nopenai/gpt-5.6-sol\\n' ;; esac\n",
		"codex":    "#!/bin/sh\n[ \"$CODEX_HOME\" = \"" + home + "/.codex\" ] || exit 9\n[ \"$1 $2\" = \"debug models\" ] && printf '%s' '" + codexListing + "'\n",
		"agy":      "#!/bin/sh\ncase \"$1\" in models) printf '%s' '" + agyListing + "' ;; esac\n",
	}
	for name, script := range scripts {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
}

func seeded(t *testing.T, block string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "state.json")
	text := `{"version": 1, "installed": {}, "files": []}` + "\n"
	if block != "" {
		text = `{"version": 1, "installed": {}, "files": [], "models": ` + block + "}\n"
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func runOK(t *testing.T, path string, args ...string) string {
	t.Helper()
	var out strings.Builder
	if _, err := run(path, args, &out); err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return out.String()
}

// resolved loads the choice and resolves the worker at a tier, on a client
// and at an effort when given, as the report shows it.
func resolved(t *testing.T, path, tier, client, effort string) roleView {
	t.Helper()
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return view(c.resolveAt("worker", tier, client, effort, new(Catalog)))
}

func TestTiersResolveToEachClientsModel(t *testing.T) {
	listingPath(t)
	path := seeded(t, "")
	for tier, want := range map[string]string{"heavy": "opus", "high": "opus", "standard": "sonnet", "fast": "haiku"} {
		if got := resolved(t, path, tier, "claude", ""); got.Model != want {
			t.Errorf("claude %s = %s, want %s", tier, got.Model, want)
		}
	}
	if got := resolved(t, path, "high", "codex", ""); got.Model != "gpt-6.1-sol" {
		t.Errorf("codex high = %v, want the newest listed sol, not an older or hidden one", got)
	}
	if got := resolved(t, path, "standard", "codex", ""); got.Model != "gpt-6.1-terra" {
		t.Errorf("codex standard = %v", got)
	}
	for tier, want := range map[string]string{"heavy": "gemini-4-neon", "high": "gemini-4-neon", "standard": "gemini-4-carbon", "fast": "gemini-4-hydrogen"} {
		if got := resolved(t, path, tier, "antigravity", ""); got.Model != want || got.Effort != "medium" {
			t.Errorf("antigravity %s = %v, want model %s at medium effort", tier, got, want)
		}
	}
	if got := resolved(t, path, "standard", "opencode", ""); !strings.Contains(got.Problem, "--client opencode --model") {
		t.Errorf("an OpenCode tier with no named model resolved: %v", got)
	}
}

func TestHeavyFallsBackToHighWhenNoHeavyModelIsListed(t *testing.T) {
	listingPath(t)
	path := seeded(t, "")
	got := resolved(t, path, "heavy", "codex", "")
	if got.Tier != "high" || got.Model != "gpt-6.1-sol" || !strings.Contains(got.Note, "heavy unavailable on codex") {
		t.Errorf("heavy on codex without astra = %v, want high with a note", got)
	}
	if got := resolved(t, path, "fast", "codex", ""); got.Tier != "fast" || got.Model != "gpt-6-luna" {
		t.Errorf("fast does not fall back, so it resolves on its own: %v", got)
	}
}

func TestProfilesRunAtTheirTier(t *testing.T) {
	listingPath(t)
	path := seeded(t, "")
	out := flat(t, path)
	for _, want := range []string{
		"heavy client=claude model=opus (preset:balanced)",
		"standard client=codex model=gpt-6.1-terra (preset:balanced)",
		"reader tier=fast client=claude model=haiku effort=inherit (preset:balanced)",
		"worker tier=standard client=codex model=gpt-6.1-terra effort=inherit (preset:balanced)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("show lacks %q:\n%s", want, out)
		}
	}
	if strings.Count(out, " tier=") != 2 {
		t.Errorf("show lists profiles other than reader and worker:\n%s", out)
	}
	runOK(t, path, "tier", "set", "standard", "--client", "claude")
	if out := flat(t, path); !strings.Contains(out, "worker tier=standard client=claude model=sonnet effort=inherit (set)") {
		t.Errorf("the worker does not follow its tier:\n%s", out)
	}
}

func TestRoleCommandsAreRetired(t *testing.T) {
	path := seeded(t, "")
	for _, args := range [][]string{{"role"}, {"role", "show"}, {"role", "set", "worker", "--tier", "high"}, {"role", "resolve", "worker"}} {
		_, err := run(path, args, &strings.Builder{})
		if err == nil || !strings.Contains(err.Error(), `unknown subcommand "role"`) || !strings.Contains(err.Error(), "harness models tier") || !strings.Contains(err.Error(), "harness models route") {
			t.Errorf("%v: %v, want an unknown-subcommand error naming tier and route", args, err)
		}
	}
	if strings.Contains(usage, "role ") {
		t.Errorf("usage still lists a role command:\n%s", usage)
	}
}

func TestSetRejectsInvalidValuesWithoutWriting(t *testing.T) {
	listingPath(t)
	const block = `{"preset": "claude"}`
	for name, args := range map[string][]string{
		"unknown preset":              {"tier", "preset", "lavish"},
		"two presets":                 {"tier", "preset", "claude", "codex"},
		"unknown tier":                {"tier", "set", "ultra", "--client", "claude"},
		"unknown client":              {"tier", "set", "high", "--client", "cursor"},
		"a profile set as a tier":     {"tier", "set", "worker", "--client", "claude"},
		"a retired role command":      {"role", "set", "worker", "--tier", "high"},
		"effort the model lacks":      {"tier", "set", "fast", "--client", "claude", "--effort", "high"},
		"effort the codex model lack": {"tier", "set", "standard", "--client", "codex", "--effort", "ultra"},
		"tier without a client":       {"tier", "set", "high", "--model", "opus"},
		"unsupported tier effort":     {"tier", "set", "high", "--client", "claude", "--effort", "ultra"},
		"unlisted codex model":        {"tier", "set", "high", "--client", "codex", "--model", "gpt-nope"},
		"hidden codex model":          {"tier", "set", "high", "--client", "codex", "--model", "gpt-9-sol"},
		"unlisted antigravity model":  {"tier", "set", "high", "--client", "antigravity", "--model", "gemini-nope"},
		"effort neon never runs at":   {"tier", "set", "high", "--client", "antigravity", "--effort", "high"},
		"effort antigravity lacks":    {"tier", "set", "standard", "--client", "antigravity", "--effort", "xhigh"},
		"unlisted opencode model":     {"tier", "set", "high", "--client", "opencode", "--model", "openai/nope"},
		"opencode with no model":      {"tier", "set", "high", "--client", "opencode"},
		"unknown claude model":        {"tier", "set", "high", "--client", "claude", "--model", "claudius"},
		"a tier command without one":  {"tier"},
		"reset given a name":          {"reset", "high"},
	} {
		path := seeded(t, block)
		before, _ := os.ReadFile(path)
		if _, err := run(path, args, &strings.Builder{}); err == nil {
			t.Errorf("%s: %v was accepted", name, args)
		}
		if after, _ := os.ReadFile(path); string(after) != string(before) {
			t.Errorf("%s: a rejected set rewrote the state file:\n%s", name, after)
		}
	}
}

func TestSetTierNamesOrClearsAModel(t *testing.T) {
	listingPath(t)
	path := seeded(t, "")
	runOK(t, path, "tier", "set", "high", "--client", "codex", "--model", "gpt-6-sol")
	if got := resolved(t, path, "high", "", ""); got.Model != "gpt-6-sol" || got.Client != "codex" {
		t.Errorf("named model not used: %v", got)
	}
	if out := flat(t, path); !strings.Contains(out, "high client=codex model=gpt-6-sol (set)") {
		t.Errorf("show does not report the set tier:\n%s", out)
	}
	runOK(t, path, "tier", "set", "high", "--client", "codex")
	if got := resolved(t, path, "high", "", ""); got.Model != "gpt-6.1-sol" {
		t.Errorf("omitting --model does not return to the newest: %v", got)
	}
	runOK(t, path, "tier", "set", "high", "--client", "opencode", "--model", "openai/gpt-5.6-sol")
	if got := resolved(t, path, "high", "", ""); got.Client != "opencode" || got.Model != "openai/gpt-5.6-sol" || got.Effort != "inherit" {
		t.Errorf("opencode tier: %v", got)
	}
	runOK(t, path, "tier", "reset", "high")
	if got := resolved(t, path, "high", "", ""); got.Client != "claude" || got.Source != "preset:balanced" {
		t.Errorf("reset tier did not return to the preset: %v", got)
	}
}

func TestResolveFailsWhenTheTierCannotBeServed(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	path := seeded(t, "")
	if out := flat(t, path); !strings.Contains(out, "worker tier=standard client=codex model=unavailable effort=inherit (preset:balanced) [unverified: listing Codex models failed") {
		t.Errorf("show does not mark the unservable tier:\n%s", out)
	}
	if got := resolved(t, path, "fast", "", ""); got.Model != "haiku" {
		t.Errorf("a Claude tier needs no catalog: %v", got)
	}
}

func TestLoadDropsLegacyRolesAndRejects(t *testing.T) {
	listingPath(t)
	legacy := `{"preset": "economy", "tiers": {"high": {"client": "codex"}}, "roles": {"reviewer": {"client": "claude", "model": "opus", "effort": "high"}, "executor": {"tier": "ultra"}, "code-search": {"client": "opencode", "model": "opencode-go/glm-5.3"}, "review-bugs": {"tier": "fast"}, "planner": {"tier": "high"}}}`
	path := seeded(t, legacy)
	c, err := Load(path)
	if err != nil {
		t.Fatalf("a legacy roles block was refused: %v", err)
	}
	if c.Preset != "" {
		t.Errorf("a retired preset was kept: %q", c.Preset)
	}
	if c.Tiers["high"].Client != "codex" || len(c.Tiers) != 1 {
		t.Errorf("loading dropped or invented a tier setting: %+v", c.Tiers)
	}
	flat(t, path)
	runOK(t, path, "tier", "set", "fast", "--client", "claude")
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), `"roles"`) || strings.Contains(string(raw), "reviewer") || !strings.Contains(string(raw), `"installed"`) {
		t.Errorf("save kept the legacy roles block or dropped another key:\n%s", raw)
	}
	for name, c := range map[string]struct {
		block string
		reset []string
	}{
		"unknown preset":   {`{"preset": "lavish"}`, []string{"tier", "reset"}},
		"unknown tier key": {`{"tiers": {"ultra": {"client": "claude"}}}`, []string{"tier", "reset"}},
		"bad tier client":  {`{"tiers": {"high": {"client": "cursor"}}}`, []string{"tier", "reset", "high"}},
		"malformed block":  {`{"tiers": []}`, []string{"reset"}},
	} {
		path, reset := seeded(t, c.block), c.reset
		_, err := run(path, []string{"show"}, &strings.Builder{})
		if err == nil || !strings.Contains(err.Error(), "run `harness models "+reset[0]) {
			t.Errorf("%s: show returned %v, want harness models %s named", name, err, strings.Join(reset, " "))
		}
		runOK(t, path, reset...)
		flat(t, path)
	}
}

func TestResetDropsOneSettingThenTheBlock(t *testing.T) {
	listingPath(t)
	path := seeded(t, "")
	runOK(t, path, "tier", "preset", "claude")
	runOK(t, path, "tier", "set", "standard", "--client", "codex")
	runOK(t, path, "tier", "reset", "standard")
	if got := resolved(t, path, "standard", "", ""); got.Tier != "standard" || got.Model != "sonnet" || got.Source != "preset:claude" {
		t.Errorf("reset tier did not fall back: %v", got)
	}
	runOK(t, path, "reset")
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), `"models"`) || !strings.Contains(string(raw), `"installed"`) {
		t.Errorf("reset left the models block or dropped another key:\n%s", raw)
	}
	if _, err := run(path, []string{"tier", "reset", "planner"}, &strings.Builder{}); err == nil {
		t.Error("reset accepted an unknown name")
	}
}

func TestEveryProfileHasATierAndEveryPresetServesEveryTier(t *testing.T) {
	for _, name := range Roles {
		if role(name).Tier == "" {
			t.Errorf("profile %s has no default tier", name)
		}
	}
	for preset, table := range Presets {
		for _, tier := range Tiers {
			if table[tier] == "" {
				t.Errorf("preset %s serves no client for %s", preset, tier)
			}
		}
	}
	if !errors.Is(new(Choice).resolveAt("worker", "standard", "opencode", "", &Catalog{opencodeDone: true}).Err, ErrNotListed) {
		t.Error("an OpenCode tier with no named model is not reported as not listed")
	}
}

// flat reads `show --json` and prints one line per tier and profile, so tests
// assert on the report rather than on how it is drawn.
func flat(t *testing.T, path string) string {
	t.Helper()
	var rep report
	if err := json.Unmarshal([]byte(runOK(t, path, "show", "--json")), &rep); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, v := range rep.Tiers {
		fmt.Fprintf(&b, "%s client=%s model=%s (%s)", v.Tier, v.Client, v.Model, v.Source)
		if v.Problem != "" {
			b.WriteString(" [" + tierProblem(v) + "]")
		}
		b.WriteString("\n")
	}
	for _, r := range rep.Roles {
		fmt.Fprintf(&b, "%s tier=%s client=%s model=%s effort=%s (%s)", r.Role, r.Tier, r.Client, r.Model, r.Effort, r.Source)
		for _, p := range []string{r.Note, r.Problem} {
			if p != "" {
				b.WriteString(" [" + p + "]")
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

func TestEachTierListsWhatOtherClientsAndPresetsRunItOn(t *testing.T) {
	listingPath(t)
	path := seeded(t, "")
	runOK(t, path, "tier", "set", "high", "--client", "claude", "--model", "fable")
	runOK(t, path, "tier", "set", "fast", "--client", "opencode", "--model", "opencode-go/glm-5.3")
	runOK(t, path, "tier", "set", "fast", "--client", "claude")
	var rep report
	if err := json.Unmarshal([]byte(runOK(t, path, "tier", "show", "--json")), &rep); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, v := range rep.Tiers {
		var parts []string
		for _, o := range v.Others {
			part := o.Client + "=" + o.Model
			if o.Tier != "" {
				part += "@" + o.Tier
			}
			parts = append(parts, part)
		}
		got[v.Tier] = strings.Join(parts, " ")
	}
	want := map[string]string{
		"heavy":    "claude=fable codex=gpt-6.1-sol@high antigravity=gemini-4-neon",
		"high":     "claude=opus codex=gpt-6.1-sol antigravity=gemini-4-neon",
		"standard": "claude=sonnet antigravity=gemini-4-carbon",
		"fast":     "codex=gpt-6-luna opencode=opencode-go/glm-5.3 antigravity=gemini-4-hydrogen",
	}
	for tier, w := range want {
		if got[tier] != w {
			t.Errorf("%s lists %q from other clients, want %q", tier, got[tier], w)
		}
	}
	if got := resolved(t, path, "heavy", "codex", ""); got.Model != "gpt-6.1-sol" || got.Tier != "high" {
		t.Errorf("the listing disagrees with what a launch on codex at heavy resolves to: %v", got)
	}
	presets := map[string]string{}
	for _, v := range rep.Tiers {
		for _, name := range presetNames() {
			m := v.Presets[name]
			presets[v.Tier+" "+name] = m.Client + "=" + m.Model + strings.TrimSuffix("@"+m.Tier, "@")
		}
	}
	for key, w := range map[string]string{
		"heavy balanced":    "claude=opus",
		"heavy codex":       "claude=fable@high",
		"high codex":        "claude=fable",
		"standard balanced": "codex=gpt-6.1-terra",
		"standard claude":   "claude=sonnet",
		"fast codex":        "claude=haiku",
	} {
		if presets[key] != w {
			t.Errorf("under preset %s serves %q, want %q (a tier set by hand keeps its client)", key, presets[key], w)
		}
	}
	if out := runOK(t, path, "tier", "show"); !strings.Contains(out, " HEAVY      system design, architecture\n  runs on           claude › opus or fable\n  with antigravity  antigravity › gemini-4-neon\n  with claude       claude › opus or fable\n  with codex        claude › fable at high\n") {
		t.Errorf("tier show does not draw heavy's card with its fallback:\n%s", out)
	}
	// The preview is what a launch at heavy runs on once the preset is chosen.
	runOK(t, path, "tier", "preset", "codex")
	if got := resolved(t, path, "heavy", "", ""); got.Client != "claude" || got.Model != "fable" || got.Tier != "high" {
		t.Errorf("under preset codex a launch at heavy resolves to %v, not what the card showed", got)
	}
}

func TestACardRunsOnTheFallbackAndMarksAModelThatCannotRun(t *testing.T) {
	listingPath(t)
	path := seeded(t, `{"preset": "codex", "tiers": {"fast": {"client": "codex", "models": {"codex": "gpt-6.0-luna"}}}}`)
	out := runOK(t, path, "tier", "show")
	if !strings.Contains(out, " HEAVY      system design, architecture\n  runs on           codex  › gpt-6.1-sol at high\n  ! codex lists no heavy (astra) model") {
		t.Errorf("heavy under codex without astra does not run on its fallback:\n%s", out)
	}
	if !strings.Contains(out, "  with claude       codex  › gpt-6.0-luna not runnable\n") {
		t.Errorf("an unlisted pinned model is not marked:\n%s", out)
	}
	var rep report
	if err := json.Unmarshal([]byte(runOK(t, path, "tier", "show", "--json")), &rep); err != nil {
		t.Fatal(err)
	}
	if p := rep.Tiers[3].Presets["claude"].Problem; !strings.Contains(p, `codex has no model "gpt-6.0-luna"`) {
		t.Errorf("the JSON preset entry carries no problem: %q", p)
	}
}

func TestAntigravityPresetAndEffortDefaults(t *testing.T) {
	listingPath(t)
	path := seeded(t, "")
	runOK(t, path, "tier", "preset", "antigravity")
	if got := resolved(t, path, "standard", "", ""); got.Client != "antigravity" || got.Model != "gemini-4-carbon" || got.Effort != "medium" || got.Source != "preset:antigravity" {
		t.Errorf("standard under antigravity preset = %v", got)
	}
	if got := resolved(t, path, "fast", "", ""); got.Client != "antigravity" || got.Model != "gemini-4-hydrogen" || got.Effort != "medium" {
		t.Errorf("fast under antigravity preset = %v", got)
	}
	for _, effort := range []string{"low", "high", "xhigh"} {
		if got := resolved(t, path, "heavy", "", effort); got.Model != "gemini-4-neon" || got.Effort != "medium" || !strings.Contains(got.Note, "at medium effort only") {
			t.Errorf("neon asked for %s = %v, want medium with a note", effort, got)
		}
	}
	// A Neon that lists no medium keeps the efforts it has, and the refusal says so.
	runOK(t, path, "tier", "set", "heavy", "--client", "antigravity", "--model", "gemini-3-neon")
	if got := resolved(t, path, "heavy", "", "medium"); !strings.Contains(got.Note, `antigravity gemini-3-neon does not support effort "medium"`) {
		t.Errorf("a neon without medium = %v", got)
	}
	// Pinning an orchestrator model with no effort levels leaves effort at inherit without a warning.
	runOK(t, path, "tier", "set", "heavy", "--client", "antigravity", "--model", "gemini-pro-orchestrator-neon")
	if got := resolved(t, path, "heavy", "", ""); got.Model != "gemini-pro-orchestrator-neon" || got.Effort != "inherit" || got.Note != "" {
		t.Errorf("orchestrator model on antigravity = %v", got)
	}
}

func TestTheCatalogOffersNeonOnlyAtMedium(t *testing.T) {
	listingPath(t)
	cat := new(Catalog)
	if got := cat.AntigravityEfforts("gemini-4-neon"); !slices.Equal(got, []string{"", "medium"}) {
		t.Errorf("neon efforts = %q", got)
	}
	if got := cat.AntigravityEfforts("gemini-4-carbon"); !slices.Contains(got, "high") {
		t.Errorf("carbon efforts = %q, want its own", got)
	}
}

func TestAnEffortTheModelLacksIsDroppedWithANote(t *testing.T) {
	listingPath(t)
	path := seeded(t, "")
	if got := resolved(t, path, "fast", "claude", "low"); got.Effort != "inherit" || !strings.Contains(got.Note, `claude haiku does not support effort "low", so it runs at the client default effort`) {
		t.Errorf("an effort haiku lacks was not dropped with a note: %+v", got)
	}
}

func TestShowPrintsCompactFooterWithoutRepeatingTiers(t *testing.T) {
	listingPath(t)
	path := seeded(t, "")
	out := runOK(t, path, "show")
	for _, forbidden := range []string{"profiles", "installed agents", "no profile installs here", "tier chosen at launch"} {
		if strings.Contains(out, forbidden) {
			t.Errorf("show still contains %q:\n%s", forbidden, out)
		}
	}
	for _, pill := range []string{" HEAVY ", " HIGH ", " STANDARD ", " FAST "} {
		if got := strings.Count(out, pill); got != 1 {
			t.Errorf("show printed %q %d times, want 1:\n%s", pill, got, out)
		}
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) < 3 || lines[len(lines)-3] != "" {
		t.Fatalf("expected blank separator before the two footer rows:\n%s", out)
	}
	readerRow, workerRow := lines[len(lines)-2], lines[len(lines)-1]
	for _, want := range []string{"reader", "fast", "claude › haiku", "effort default"} {
		if !strings.Contains(readerRow, want) {
			t.Errorf("reader footer row %q missing %q", readerRow, want)
		}
	}
	for _, want := range []string{"worker", "standard", "codex  › gpt-6.1-terra", "effort default"} {
		if !strings.Contains(workerRow, want) {
			t.Errorf("worker footer row %q missing %q", workerRow, want)
		}
	}
}
