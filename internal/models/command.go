package models

import (
	"fmt"
	"io"
	"maps"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"

	"github.com/jvillegasd/harness/internal/ui"
)

const usage = `usage: harness models [show|reset|route <tier>|tier <command>|role <command>]

A tier is a kind of work with a primary client, model, effort, and client fallbacks. A role runs at a tier,
and may run on another client or at another effort.

  (no arguments, in a terminal)                 Pick a preset, or set tiers and roles one by one
  show [--json]                                 Print every tier with the roles that run at it
  reset                                         Drop every tier and role setting

Tiers: which client and model serve each kind of work
  tier show [--json]                            Print each tier's client, model, effort, and fallbacks
  tier preset <name>                            Choose which client serves each tier: balanced (default), claude, codex, antigravity
  tier set <tier> [--client <c>] [--model <m>] [--effort <e>] [--fallback <c1,c2,...>]
                                                Set tier routing defaults; --effort= and --fallback= restore defaults
  tier reset [<tier>]                           Drop one tier's setting, or every tier setting and the preset

  route <tier> [--client <c>] [--effort <e>] [--other-family <current-client>] [--exclude <c1,c2>] [--json]
                                                Resolve a runnable model in cascade order

Roles: which tier, client, and effort each role runs at
  role show [--json]                            Print each role's tier, client, model, effort, and source
  role set <role> [--tier <t>] [--client <c>] [--effort <e>]
                                                Override a role; what it leaves out stays as it was
  role reset [<role>]                           Drop one role's override, or every override
  role resolve <role> [--tier <t>] [--client <c>] [--effort <e>] [--json]
                                                Print the model the role launches on; --tier, --client,
                                                and --effort are launch choices for reader and worker

Tiers, strongest first: heavy (system design, architecture), high (defects, engineering, analysis),
standard (scoped work with tests), fast (classification, gathering data in volume, boilerplate).
Claude runs opus for heavy and high (fable also fits heavy), sonnet, haiku.
Codex runs its newest listed -astra, -sol, -terra, -luna model.
Antigravity runs its newest listed -neon (heavy and high), -carbon, -hydrogen model (effort defaults to medium).
OpenCode runs only a model named with tier set <tier>.
heavy falls back to high when no heavy model is listed.
A review lens (review-bugs, review-spec, review-risk) follows the reviewer until it is set on its own.

The choice is stored in ~/.harness/state.json. Saving it with set, preset, reset, or the picker renders
the role agents again for each client that already has them; ` + "`harness install agents`" + ` renders them for the rest.
`

// Apply renders the role agents again from the saved choice and returns an
// exit status. The installer provides it, so this package writes no client file.
type Apply func(stdout, stderr io.Writer) int

func Command(args []string, stdout, stderr io.Writer, apply Apply) int {
	if len(args) == 1 && args[0] == "read-guard" {
		return ReadGuard(os.Stdin, stdout)
	}
	if len(args) == 1 && args[0] == "secret-guard" {
		return SecretGuard(os.Stdin, stdout)
	}
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprint(stdout, usage)
		return 0
	}

	if len(args) == 0 && (!term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd())) {
		fmt.Fprint(stderr, usage)
		return 2
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(stderr, "harness models: %v\n", err)
		return 1
	}
	path := StatePath(home)
	var saved bool
	if len(args) == 0 {
		saved, err = pickAndSave(path, stdout)
	} else {
		saved, err = run(path, args, stdout)
	}
	if err != nil {
		fmt.Fprintf(stderr, "harness models: %v\n", err)
		return 1
	}
	if saved && apply != nil {
		if code := apply(stdout, stderr); code != 0 {
			fmt.Fprintln(stderr, "harness models: the choice is saved, but the role agents were not rendered; run `harness install agents`")
			return code
		}
	}
	return 0
}

func pickAndSave(path string, stdout io.Writer) (bool, error) {
	choice, err := Load(path)
	if err != nil {
		return false, err
	}
	p := newPicker(new(Catalog), choice)
	p.style = ui.For(stdout)
	final, err := tea.NewProgram(p, tea.WithOutput(stdout), tea.WithInput(os.Stdin)).Run()
	if err != nil {
		return false, err
	}
	wrote, err := final.(picker).save(path)
	if err != nil || !wrote {
		if err == nil {
			_, err = fmt.Fprintln(stdout, "nothing written")
		}
		return false, err
	}
	_, err = run(path, []string{"show"}, stdout)
	return true, err
}

// run runs one subcommand and reports whether it saved the choice.
func run(path string, args []string, stdout io.Writer) (bool, error) {
	switch args[0] {
	case "tier":
		return tierCommand(path, args[1:], stdout)
	case "route":
		return false, routeCommand(path, args[1:], stdout)
	case "role":
		return roleCommand(path, args[1:], stdout)
	case "show":
		asJSON, err := jsonFlag("show", args[1:])
		if err != nil {
			return false, err
		}
		choice, err := Load(path)
		if err != nil {
			return false, err
		}
		rep := choice.report(new(Catalog))
		if asJSON {
			return false, writeJSON(stdout, rep)
		}
		drawTree(ui.For(stdout), rep, stdout)
		return false, nil
	case "reset":
		if len(args) > 1 {
			return false, fmt.Errorf("reset takes no name; drop one setting with `harness models tier reset %s` or `role reset %s`", args[1], args[1])
		}
		return true, Save(path, Choice{})
	}
	return false, fmt.Errorf("unknown subcommand %q\n%s", args[0], usage)
}

// jsonFlag reads a show command's only flag, --json.
func jsonFlag(command string, args []string) (bool, error) {
	switch {
	case len(args) == 0:
		return false, nil
	case len(args) == 1 && args[0] == "--json":
		return true, nil
	}
	return false, fmt.Errorf("%s takes only --json", command)
}

// change applies one of the picker's queued edits, each spelled as the
// command that makes it: tier preset, tier set, or role set.
func change(choice Choice, args []string, cat *Catalog) (Choice, error) {
	switch strings.Join(args[:min(2, len(args))], " ") {
	case "tier preset":
		return setPreset(choice, args[2:])
	case "tier set":
		return setTier(choice, args[2:], cat)
	case "role set":
		return setRole(choice, args[2:], cat)
	case "tier reset":
		if len(args) != 3 || knownTier(args[2]) != nil {
			return choice, fmt.Errorf("tier reset takes one tier")
		}
		choice.Tiers = maps.Clone(choice.Tiers)
		delete(choice.Tiers, args[2])
		return choice, nil
	case "role reset":
		if len(args) != 3 || knownRole(args[2]) != nil {
			return choice, fmt.Errorf("role reset takes one role")
		}
		choice.Roles = maps.Clone(choice.Roles)
		delete(choice.Roles, args[2])
		return choice, nil
	}
	return choice, fmt.Errorf("unknown change %q", strings.Join(args, " "))
}
