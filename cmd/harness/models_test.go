package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func modelsBase(t *testing.T) string {
	t.Helper()
	base := sandbox(t)
	writeShim(t, base, "opencode", `case "$1" in models) printf 'opencode-go/glm-5.3\nopencode-go/deepseek-v4-flash\nopenai/gpt-5.6-sol\n' ;; esac`)
	writeShim(t, base, "agy", `case "$1" in models) printf 'gemini-4-neon-low\tGemini 4 Neon (Low)\ngemini-4-neon-medium\tGemini 4 Neon (Medium)\ngemini-4-neon-high\tGemini 4 Neon (High)\ngemini-4-neon-xhigh\tGemini 4 Neon (XHigh)\ngemini-4-carbon-low\tGemini 4 Carbon (Low)\ngemini-4-carbon-medium\tGemini 4 Carbon (Medium)\ngemini-4-carbon-high\tGemini 4 Carbon (High)\ngemini-4-hydrogen-low\tGemini 4 Hydrogen (Low)\ngemini-4-hydrogen-medium\tGemini 4 Hydrogen (Medium)\n' ;; esac`)
	return base
}

func runModels(t *testing.T, base string, args ...string) result {
	t.Helper()
	return runHarness(t, base, nil, append([]string{"models"}, args...)...)
}

func stateFile(base string) string { return filepath.Join(base, "home", ".harness", "state.json") }

func agentFile(t *testing.T, base, client, role string) string {
	t.Helper()
	switch client {
	case "codex":
		return readFile(t, filepath.Join(base, "home", ".codex", "agents", role+".toml"))
	case "opencode":
		return readFile(t, filepath.Join(base, "home", ".config", "opencode", "agents", role+".md"))
	}
	return readFile(t, filepath.Join(base, "home", ".claude", "agents", role+".md"))
}

func TestModelsShowDefaultsToBalanced(t *testing.T) {
	t.Parallel()
	base := modelsBase(t)
	got := shown(t, base)
	for _, want := range []string{
		"standard client=codex model=gpt-6.1-terra (preset:balanced)",
		"reader tier=fast client=claude model=haiku effort=inherit (preset:balanced)",
		"worker tier=standard client=codex model=gpt-6.1-terra effort=inherit (preset:balanced)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("show --json lacks %q:\n%s", want, got)
		}
	}
	if r := ok(t, runModels(t, base, "show"), "models show"); !strings.Contains(r.stdout, " STANDARD   scoped work with tests\n  runs on           codex  › gpt-6.1-terra\n") {
		t.Errorf("show does not draw the standard tier's card:\n%s", r.stdout)
	}
}

func TestModelsWithoutTTYPrintsUsage(t *testing.T) {
	t.Parallel()
	r := runModels(t, modelsBase(t))
	if r.code == 0 {
		t.Fatalf("bare models without a TTY exited 0")
	}
	for _, want := range []string{"show ", "tier preset <name>", "tier set <tier>", "tier reset", "route <tier>"} {
		if !strings.Contains(r.stderr, want) {
			t.Errorf("usage lacks %q:\n%s", want, r.stderr)
		}
	}
	if strings.Contains(r.stderr, "role ") {
		t.Errorf("usage still lists a role command:\n%s", r.stderr)
	}
}

func TestModelsSetKeepsOtherStateKeysAndRejectsWithoutWriting(t *testing.T) {
	t.Parallel()
	base := modelsBase(t)
	seed := `{"version": 1, "installed": {"claude": ["policy"]}, "files": []}` + "\n"
	writeMode(t, stateFile(base), seed, 0o644)
	if r := runModels(t, base, "tier", "set", "ultra", "--client", "claude"); r.code == 0 {
		t.Error("set accepted an unknown tier")
	}
	if readFile(t, stateFile(base)) != seed {
		t.Error("a rejected set rewrote state.json")
	}
	ok(t, runModels(t, base, "tier", "preset", "codex"), "set preset")
	ok(t, runModels(t, base, "tier", "set", "fast", "--client", "claude"), "set a tier")
	got := shown(t, base)
	for _, want := range []string{"worker tier=standard client=codex model=gpt-6.1-terra effort=inherit (preset:codex)", "heavy client=codex model=unavailable (preset:codex) [codex lists no heavy (astra) model; run `codex debug models`: not listed; launches at heavy fall back to high]", "reader tier=fast client=claude model=haiku effort=inherit (set)"} {
		if !strings.Contains(got, want) {
			t.Errorf("show lacks %q:\n%s", want, got)
		}
	}
	var s map[string]any
	if err := json.Unmarshal([]byte(readFile(t, stateFile(base))), &s); err != nil {
		t.Fatal(err)
	}
	if _, ok := s["installed"]; !ok {
		t.Error("set dropped the installer's keys from state.json")
	}
	ok(t, runModels(t, base, "reset"), "reset all")
	if strings.Contains(readFile(t, stateFile(base)), `"models"`) {
		t.Error("reset left a models block")
	}
}

func TestModelsRoleIsAnUnknownSubcommand(t *testing.T) {
	t.Parallel()
	base := modelsBase(t)
	for _, args := range [][]string{{"role", "show"}, {"role", "resolve", "worker", "--tier", "heavy", "--json"}, {"role", "set", "worker", "--tier", "fast"}} {
		r := runModels(t, base, args...)
		if r.code == 0 || !strings.Contains(r.stderr, `unknown subcommand "role"`) || !strings.Contains(r.stderr, "harness models tier") || !strings.Contains(r.stderr, "harness models route") {
			t.Errorf("%v: exit %d, stderr %q; want an unknown-subcommand error naming tier and route", args, r.code, r.stderr)
		}
	}
	if r := ok(t, runModels(t, base, "--help"), "models --help"); strings.Contains(r.stdout, "role ") || !strings.Contains(r.stdout, "tier set <tier>") || !strings.Contains(r.stdout, "route <tier>") {
		t.Errorf("help lists a role command or lacks tier and route:\n%s", r.stdout)
	}
}

func TestModelsDropsALegacyRolesBlock(t *testing.T) {
	t.Parallel()
	base := modelsBase(t)
	writeMode(t, stateFile(base), `{"version": 1, "installed": {}, "files": [], "models": {"preset": "claude", "roles": {"reviewer": {"tier": "fast"}, "executor": {"client": "codex", "model": "gpt-5.6-luna"}, "review-bugs": {"tier": "ultra"}}}}`+"\n", 0o644)
	if got := shown(t, base); !strings.Contains(got, "worker tier=standard client=claude model=sonnet effort=inherit (preset:claude)") {
		t.Errorf("show over a legacy roles block:\n%s", got)
	}
	ok(t, runModels(t, base, "tier", "set", "high", "--client", "codex"), "save over a legacy roles block")
	if state := readFile(t, stateFile(base)); strings.Contains(state, `"roles"`) || strings.Contains(state, "executor") || !strings.Contains(state, `"preset":"claude"`) && !strings.Contains(state, `"preset": "claude"`) {
		t.Errorf("save kept the legacy roles block or dropped the preset:\n%s", state)
	}
}

func TestInstallRendersTheResolvedTiers(t *testing.T) {
	t.Parallel()
	base := modelsBase(t)
	r := ok(t, runInstaller(t, base, "agents"), "install with the default preset")
	if !strings.Contains(r.stdout, "codex     worker on gpt-6.1-terra") || strings.Contains(r.stdout, "assignment:") {
		t.Errorf("install did not draw the codex agents' models, or kept the raw render report:\n%s", r.stdout)
	}
	if !strings.Contains(agentFile(t, base, "codex", "worker"), "\nmodel = \"gpt-6.1-terra\"\n") {
		t.Error("the Codex worker does not carry the standard tier's model")
	}
	if !strings.Contains(agentFile(t, base, "claude", "worker"), "model: inherit\n") {
		t.Error("the Claude worker, served by Codex, does not keep the client default")
	}
	if a := agentFile(t, base, "claude", "reader"); !strings.Contains(a, "model: haiku\n") {
		t.Errorf("claude reader lacks haiku:\n%s", a)
	}
	ok(t, runModels(t, base, "tier", "set", "fast", "--client", "opencode", "--model", "openai/gpt-5.6-sol"), "serve fast from OpenCode")
	ok(t, runInstaller(t, base, "agents"), "install with OpenCode serving fast")
	if a := agentFile(t, base, "opencode", "reader"); !strings.Contains(a, "model: openai/gpt-5.6-sol\n") {
		t.Errorf("the OpenCode reader does not follow its tier:\n%s", a)
	}
	if strings.Contains(agentFile(t, base, "claude", "reader"), "model: haiku") {
		t.Error("the Claude reader kept a model after its tier moved to OpenCode")
	}
}

func TestInstallFallsBackWhenATierCannotBeServed(t *testing.T) {
	t.Parallel()
	base := modelsBase(t)
	writeShim(t, base, "codex", `case "$*" in "debug models") echo '{"models":[{"slug":"gpt-6.1-sol","visibility":"list"}]}' ;; esac`)
	r := ok(t, runInstaller(t, base, "agents"), "install without a terra model")
	if !strings.Contains(r.stderr+r.stdout, "worker runs at the standard tier on codex, which this machine cannot serve") {
		t.Errorf("no fallback warning:\n%s%s", r.stdout, r.stderr)
	}
	if strings.Contains(agentFile(t, base, "codex", "worker"), "model = ") {
		t.Error("the Codex worker carries a model this machine cannot run")
	}
}

func TestModelsRejectsAStaleChoice(t *testing.T) {
	t.Parallel()
	base := modelsBase(t)
	writeMode(t, stateFile(base), `{"version": 1, "installed": {}, "files": [], "models": {"preset": "lavish"}}`+"\n", 0o644)
	if r := runInstaller(t, base, "agents"); r.code == 0 || !strings.Contains(r.stderr, "harness models tier reset") {
		t.Errorf("install over a stale choice: exit %d, stderr %q", r.code, r.stderr)
	}
	ok(t, runModels(t, base, "tier", "reset"), "the recommended reset")
	ok(t, runInstaller(t, base, "agents"), "install after reset")
}

func TestModelsSetAppliesToTheInstalledAgentsOnly(t *testing.T) {
	t.Parallel()
	base := modelsBase(t)
	ok(t, runInstaller(t, base, "agents", "--client", "claude"), "install Claude's agents alone")
	r := ok(t, runModels(t, base, "tier", "set", "fast", "--client", "claude", "--model", "sonnet"), "set without a reinstall")
	if !strings.Contains(r.stdout, "Applied to the role agents of claude.") || strings.Contains(r.stdout, "assignment:") {
		t.Errorf("set did not report a quiet apply:\n%s", r.stdout)
	}
	if a := agentFile(t, base, "claude", "reader"); !strings.Contains(a, "model: sonnet\n") {
		t.Errorf("the Claude reader does not carry the new tier model:\n%s", a)
	}
	if _, err := os.Stat(filepath.Join(base, "home", ".codex", "agents")); err == nil {
		t.Error("set rendered agents for a client whose agents were never installed")
	}
	ok(t, runModels(t, base, "reset"), "reset")
	if a := agentFile(t, base, "claude", "reader"); !strings.Contains(a, "model: haiku\n") {
		t.Errorf("reset did not reach the Claude reader:\n%s", a)
	}
	if r := ok(t, runModels(t, base, "show"), "show"); strings.Contains(r.stdout, "Applied") {
		t.Errorf("show applied the choice:\n%s", r.stdout)
	}
}

func TestModelsSetBeforeAnyInstallRendersNothing(t *testing.T) {
	t.Parallel()
	base := modelsBase(t)
	r := ok(t, runModels(t, base, "tier", "set", "fast", "--client", "claude", "--model", "sonnet"), "set before install")
	if !strings.Contains(r.stdout, "`harness install agents` renders them") {
		t.Errorf("set does not say the agents wait for an install:\n%s", r.stdout)
	}
	if _, err := os.Stat(filepath.Join(base, "home", ".claude", "agents")); err == nil {
		t.Error("set created the Claude agents before any install")
	}
}

func TestModelsSetKeepsAnAgentEditedByHand(t *testing.T) {
	t.Parallel()
	base := modelsBase(t)
	ok(t, runInstaller(t, base, "agents", "--client", "claude"), "install Claude's agents")
	path := filepath.Join(base, "home", ".claude", "agents", "reader.md")
	edited := readFile(t, path) + "\nMy own note.\n"
	writeMode(t, path, edited, 0o644)
	r := ok(t, runModels(t, base, "tier", "set", "standard", "--client", "claude", "--model", "opus"), "set with an edited agent")
	if readFile(t, path) != edited {
		t.Error("set replaced an agent edited by hand")
	}
	if !strings.Contains(r.stderr, path) || !strings.Contains(r.stderr, "changed since the harness wrote it") {
		t.Errorf("set did not name the kept agent:\n%s", r.stderr)
	}
	if !strings.Contains(agentFile(t, base, "claude", "worker"), "model: opus\n") {
		t.Error("an edited agent stopped the others from applying")
	}
	ok(t, runModels(t, base, "tier", "set", "standard", "--client", "claude", "--model", "sonnet"), "a second set over the same edit")
	if readFile(t, path) != edited {
		t.Error("a second set replaced the edited agent")
	}
}

// shown reads `models show --json` as one line per tier and profile.
func shown(t *testing.T, base string) string {
	t.Helper()
	r := ok(t, runModels(t, base, "show", "--json"), "models show --json")
	var rep struct {
		Tiers []struct{ Tier, Client, Model, Source, Problem, Fallback string }
		Roles []struct{ Role, Tier, Client, Model, Effort, Source, Note, Problem string }
	}
	if err := json.Unmarshal([]byte(r.stdout), &rep); err != nil {
		t.Fatalf("show --json: %v\n%s", err, r.stdout)
	}
	var b strings.Builder
	for _, v := range rep.Tiers {
		fmt.Fprintf(&b, "%s client=%s model=%s (%s)", v.Tier, v.Client, v.Model, v.Source)
		if v.Fallback != "" {
			fmt.Fprintf(&b, " [%s; launches at %s fall back to %s]", strings.TrimSuffix(v.Problem, "; install renders the client default"), v.Tier, v.Fallback)
		} else if v.Problem != "" {
			b.WriteString(" [" + v.Problem + "]")
		}
		b.WriteString("\n")
	}
	for _, v := range rep.Roles {
		fmt.Fprintf(&b, "%s tier=%s client=%s model=%s effort=%s (%s)\n", v.Role, v.Tier, v.Client, v.Model, v.Effort, v.Source)
	}
	return b.String()
}

func TestModelsTierRouting(t *testing.T) {
	t.Parallel()
	base := modelsBase(t)
	run := func(args ...string) result {
		t.Helper()
		return runModels(t, base, args...)
	}
	checkRoute := func(tier, client, model, effort string, notes []string, flags ...string) {
		t.Helper()
		r := ok(t, run(append([]string{"route", tier, "--json"}, flags...)...), "route")
		var got map[string]any
		if err := json.Unmarshal([]byte(r.stdout), &got); err != nil {
			t.Fatal(err)
		}
		for key, want := range map[string]string{"tier": tier, "client": client, "model": model, "effort": effort} {
			if got[key] != want {
				t.Errorf("route %v: %s = %v, want %s", flags, key, got[key], want)
			}
		}
		if len(got) != 7 || got["source"] == nil || got["fallbacks"] == nil {
			t.Errorf("route has wrong fields: %v", got)
		}
		for _, want := range notes {
			if !strings.Contains(fmt.Sprint(got["note"]), want) {
				t.Errorf("route %v: note %q lacks %q", flags, got["note"], want)
			}
		}
	}
	checkRoute("high", "claude", "opus", "medium", nil)
	checkRoute("fast", "claude", "haiku", "", []string{"client default"})
	checkRoute("heavy", "claude", "opus", "medium", []string{"codex unavailable"}, "--client", "codex")
	ok(t, run("tier", "set", "high", "--client", "claude", "--fallback", "antigravity,codex", "--effort", "medium"), "set high")
	ok(t, run("tier", "set", "high", "--effort", "high"), "update effort")
	ok(t, run("tier", "set", "high", "--fallback", "antigravity,codex"), "update fallbacks")
	var show struct {
		Tiers []struct {
			Tier, Client, Effort string
			Fallbacks            []string
		}
	}
	r := ok(t, run("tier", "show", "--json"), "tier show")
	if err := json.Unmarshal([]byte(r.stdout), &show); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, tier := range show.Tiers {
		if tier.Tier == "high" {
			found = true
			if tier.Client != "claude" || tier.Effort != "high" || strings.Join(tier.Fallbacks, ",") != "antigravity,codex" {
				t.Errorf("high tier = %+v", tier)
			}
		}
	}
	if !found {
		t.Error("tier show lacks the high tier")
	}
	for _, want := range []string{"effort", "antigravity > codex"} {
		if r := ok(t, run("show"), "show"); !strings.Contains(r.stdout, want) {
			t.Errorf("show lacks %q", want)
		}
	}
	checkRoute("high", "antigravity", "gemini-4-neon", "medium", []string{"claude", "at medium effort only"}, "--other-family", "claude")
	checkRoute("high", "antigravity", "gemini-4-neon", "medium", []string{"at medium effort only"}, "--client", "antigravity", "--effort", "xhigh")
	checkRoute("high", "codex", "gpt-6.1-sol", "low", []string{"claude", "antigravity"}, "--other-family", "claude", "--exclude", "antigravity", "--effort", "low")
	checkRoute("high", "claude", "opus", "high", []string{"no other", "antigravity", "codex"}, "--other-family", "claude", "--exclude", "antigravity,codex")
	checkRoute("high", "codex", "gpt-6.1-sol", "", []string{"client default"}, "--client", "codex", "--effort", "minimal")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"tier", "set", "high", "--effort", "ultra"}, "effort"},
		{[]string{"tier", "set", "high", "--fallback", "agy"}, "agy"},
		{[]string{"tier", "set", "high", "--fallback", "codex,codex"}, "duplicate"},
		{[]string{"tier", "set", "high", "--fallback", "opencode"}, "model"},
		{[]string{"route", "high", "--exclude", "claude,codex,antigravity"}, "claude"},
		{[]string{"route", "heavy", "--client", "codex", "--exclude", "claude,antigravity"}, "codex unavailable"},
	} {
		if r := run(tc.args...); r.code == 0 || !strings.Contains(r.stderr, tc.want) {
			t.Errorf("%v = %+v, want failure mentioning %q", tc.args, r, tc.want)
		}
	}
	ok(t, run("tier", "set", "high", "--client", "opencode", "--model", "openai/gpt-5.6-sol"), "pin OpenCode model")
	ok(t, run("tier", "set", "high", "--client", "codex", "--fallback", "opencode,claude"), "set pinned OpenCode fallback")
	checkRoute("high", "opencode", "openai/gpt-5.6-sol", "high", []string{"codex excluded"}, "--exclude", "codex")
	checkRoute("high", "claude", "opus", "high", []string{"codex", "opencode", "same model family"}, "--other-family", "codex")
}
