package models

import (
	"cmp"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"
)

var defaultCascade = []string{"claude", "antigravity", "codex", "opencode"}

type routeOptions struct {
	client, effort, otherFamily string
	exclude                     []string
}

type tierRoute struct {
	Tier      string   `json:"tier"`
	Client    string   `json:"client"`
	Model     string   `json:"model"`
	Effort    string   `json:"effort"`
	Source    string   `json:"source"`
	Note      string   `json:"note"`
	Fallbacks []string `json:"fallbacks"`
}

func knownEffort(effort string) bool {
	return slices.Contains(codexEfforts, effort) || slices.Contains(openaiEfforts, effort)
}

func clientList(value string) []string {
	if value == "" {
		return nil
	}
	clients := strings.Split(value, ",")
	for i, client := range clients {
		clients[i] = strings.TrimSpace(client)
	}
	return clients
}

func checkClients(clients []string, flagName string) error {
	seen := map[string]bool{}
	for _, client := range clients {
		if !slices.Contains(Clients, client) {
			return fmt.Errorf("--%s: unknown client %q; choose %s", flagName, client, strings.Join(Clients, ", "))
		}
		if seen[client] {
			return fmt.Errorf("--%s: duplicate client %q", flagName, client)
		}
		seen[client] = true
	}
	return nil
}

func tierEffort(tier string, b Binding) string {
	if b.Effort != "" {
		return b.Effort
	}
	if tier == "fast" {
		return "low"
	}
	return "medium"
}

func (c Choice) cascade(tier string, b Binding, cat *Catalog) []string {
	if len(b.Fallbacks) > 0 {
		return b.Fallbacks
	}
	clients := []string{}
	for _, client := range defaultCascade {
		if client != b.Client {
			if _, err := c.Model(tier, client, cat); err == nil {
				clients = append(clients, client)
			}
		}
	}
	return clients
}

// modelFamily recognizes shared model families across clients that list models
// from more than one provider, such as OpenCode's openai/gpt-* entries.
func modelFamily(client, model string) string {
	if i := strings.LastIndex(model, "/"); i >= 0 {
		model = model[i+1:]
	}
	if _, after, ok := strings.Cut(model, "."); ok && (strings.HasPrefix(after, "claude-") || strings.HasPrefix(after, "gpt-") || strings.HasPrefix(after, "gemini-")) {
		model = after
	}
	switch {
	case strings.HasPrefix(model, "claude-"):
		return "claude"
	case strings.HasPrefix(model, "gpt-"):
		return "openai"
	case strings.HasPrefix(model, "gemini-"):
		return "gemini"
	}
	switch client {
	case "codex":
		return "openai"
	case "antigravity":
		return "gemini"
	}
	return client
}

func (c Choice) route(tier string, opts routeOptions, cat *Catalog) (tierRoute, error) {
	b, source := c.binding(tier)
	first := cmp.Or(opts.client, b.Client)
	if opts.client != "" || opts.effort != "" {
		source = "launch"
	}

	// Walk the full default order so errors can name unavailable clients.
	// OpenCode participates only when the tier has a model pin.
	fallbacks := b.Fallbacks
	if len(fallbacks) == 0 {
		fallbacks = defaultCascade
	}
	candidates := []string{first}
	for _, client := range slices.Concat([]string{b.Client}, fallbacks) {
		if client == "opencode" && b.Models[client] == "" {
			continue
		}
		if !slices.Contains(candidates, client) {
			candidates = append(candidates, client)
		}
	}
	reportFallbacks := []string{}
	for _, client := range candidates[1:] {
		if len(b.Fallbacks) == 0 {
			if slices.Contains(opts.exclude, client) {
				continue
			}
			if _, err := c.Model(tier, client, cat); err != nil {
				continue
			}
		}
		reportFallbacks = append(reportFallbacks, client)
	}
	currentFamily := ""
	if opts.otherFamily != "" {
		currentModel, _ := c.Model(tier, opts.otherFamily, cat)
		currentFamily = modelFamily(opts.otherFamily, currentModel)
	}

	var skipped []string
	var sameClient, sameModel, selected, model string
	for _, client := range candidates {
		if slices.Contains(opts.exclude, client) {
			skipped = append(skipped, client+" excluded")
			continue
		}
		candidate, err := c.Model(tier, client, cat)
		if err != nil {
			skipped = append(skipped, fmt.Sprintf("%s unavailable (%v)", client, err))
			continue
		}
		if modelFamily(client, candidate) == currentFamily {
			if sameClient == "" {
				sameClient, sameModel = client, candidate
			}
			skipped = append(skipped, client+" skipped for same model family")
			continue
		}
		selected, model = client, candidate
		break
	}
	if selected == "" {
		if sameClient == "" {
			return tierRoute{}, fmt.Errorf("no runnable client for tier %s: %s", tier, strings.Join(skipped, "; "))
		}
		selected, model = sameClient, sameModel
		skipped = append(skipped, "no other model family is runnable; using "+selected)
	}
	effort := cmp.Or(opts.effort, tierEffort(tier, b))
	if err := Runnable(selected, model, effort, cat); err != nil {
		effort = cat.defaultEffort(selected, model)
		skipped = append(skipped, err.Error()+", using "+cmp.Or(effort, "the client default")+" effort")
	}
	return tierRoute{Tier: tier, Client: selected, Model: model, Effort: effort,
		Source: source, Note: strings.Join(skipped, "; "), Fallbacks: reportFallbacks}, nil
}

func routeCommand(path string, args []string, stdout io.Writer) error {
	const want = "route takes <tier> [--client <c>] [--effort <e>] [--other-family <current-client>] [--exclude <c1,c2>] [--json]"
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return fmt.Errorf("%s", want)
	}
	tier := args[0]
	if err := knownTier(tier); err != nil {
		return err
	}
	fs := flag.NewFlagSet("route", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var opts routeOptions
	fs.StringVar(&opts.client, "client", "", "")
	fs.StringVar(&opts.effort, "effort", "", "")
	fs.StringVar(&opts.otherFamily, "other-family", "", "")
	exclude := fs.String("exclude", "", "")
	asJSON := fs.Bool("json", false, "")
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
		return fmt.Errorf("%s", want)
	}
	opts.exclude = clientList(*exclude)
	for _, name := range []string{"client", "other-family"} {
		if value := fs.Lookup(name).Value.String(); value != "" {
			if err := checkClients([]string{value}, name); err != nil {
				return err
			}
		}
	}
	if err := checkClients(opts.exclude, "exclude"); err != nil {
		return err
	}
	if !knownEffort(opts.effort) {
		return fmt.Errorf("unknown effort %q", opts.effort)
	}

	choice, err := Load(path)
	if err != nil {
		return err
	}
	r, err := choice.route(tier, opts, new(Catalog))
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(stdout, r)
	}
	_, err = fmt.Fprintf(stdout, "%s: %s › %s (effort %s, %s)\n", r.Tier, r.Client, r.Model, cmp.Or(r.Effort, "client default"), r.Source)
	if err == nil && len(r.Fallbacks) > 0 {
		_, err = fmt.Fprintln(stdout, "fallbacks:", strings.Join(r.Fallbacks, " > "))
	}
	if err == nil && r.Note != "" {
		_, err = fmt.Fprintln(stdout, r.Note)
	}
	return err
}
