package models

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jvillegasd/harness/internal/ui"
)

var presetNotes = map[string]string{
	"antigravity": "Antigravity for every tier",
	"balanced":    "Claude for heavy, high, fast; Codex for standard",
	"claude":      "Claude for every tier",
	"codex":       "Codex for every tier",
}

const (
	visibleRows    = 15
	newest         = "newest"
	reset          = "reset"
	tierDefault    = "tier default"
	automatic      = "automatic"
	applyFallbacks = "apply"
)

const (
	stepMenu = iota
	stepName
	stepTierClient
	stepTierModel
	stepTierEffort
	stepTierFallback
)

type picker struct {
	step         int
	cursor       int
	catalog      *Catalog
	choice       Choice
	name, client string
	sets         [][]string
	fallbacks    []string
	done         bool
	style        ui.Style
	// refused is why the last pick could not be applied; the picker stays on its step.
	refused string
	// width is the terminal's, from its size message; 0 until one arrives.
	width int
}

func newPicker(catalog *Catalog, choice Choice) picker {
	return picker{catalog: catalog, choice: choice}
}

func (p picker) clients() []string {
	clients := []string{"claude"}
	if listed, _ := p.catalog.Codex(); len(listed) > 0 {
		clients = append(clients, "codex")
	}
	if listed, _ := p.catalog.OpenCode(); len(listed) > 0 {
		clients = append(clients, "opencode")
	}
	if listed, _ := p.catalog.Antigravity(); len(listed) > 0 {
		clients = append(clients, "antigravity")
	}
	return clients
}

func (p picker) options() []string {
	switch p.step {
	case stepName:
		return slices.Concat(Tiers, []string{"save"})
	case stepTierClient:
		if _, set := p.applied().Tiers[p.name]; set {
			return slices.Concat([]string{reset}, p.clients())
		}
		return p.clients()
	case stepTierModel:
		switch p.client {
		case "claude":
			return []string{newest, "fable", "opus", "sonnet", "haiku"}
		case "codex":
			listed, _ := p.catalog.Codex()
			return slices.Concat([]string{newest}, listed)
		case "antigravity":
			listed, _ := p.catalog.Antigravity()
			return slices.Concat([]string{newest}, listed)
		}
		listed, _ := p.catalog.OpenCode()
		return listed
	case stepTierEffort:
		c := p.applied()
		b, _ := c.binding(p.name)
		model, err := c.Model(p.name, b.Client, p.catalog)
		if err != nil {
			return []string{tierDefault}
		}
		efforts := p.efforts(b.Client, model)
		return append([]string{tierDefault}, slices.DeleteFunc(slices.Clone(efforts), func(e string) bool { return e == "" })...)
	case stepTierFallback:
		b, _ := p.applied().binding(p.name)
		out := []string{automatic}
		if len(p.fallbacks) > 0 {
			out = append(out, applyFallbacks)
		}
		for _, client := range defaultCascade {
			if client != b.Client && !slices.Contains(p.fallbacks, client) && (client != "opencode" || b.Models[client] != "") {
				out = append(out, client)
			}
		}
		return out
	}
	return append(presetNames(), "custom")
}

func (p picker) efforts(client, model string) []string {
	switch client {
	case "claude":
		if efforts, ok := claudeEfforts[model]; ok {
			return efforts
		}
	case "codex":
		return p.catalog.CodexEfforts(model)
	case "antigravity":
		return p.catalog.AntigravityEfforts(model)
	case "opencode":
		if strings.HasPrefix(model, "openai/") {
			return openaiEfforts
		}
	}
	return []string{""}
}

// applied is the choice with every pending set applied.
func (p picker) applied() Choice {
	c := p.choice
	c.Tiers = maps.Clone(p.choice.Tiers)
	for _, set := range p.sets {
		if next, err := change(c, set, p.catalog); err == nil {
			c = next
		}
	}
	return c
}

func (p picker) Init() tea.Cmd { return nil }

func (p picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		p.width = size.Width
		return p, nil
	}
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return p, nil
	}
	p.refused = ""
	switch key.String() {
	case "q", "ctrl+c":
		return p, tea.Quit
	case "esc":
		// Back one step; on the first step there is nowhere back to, so quit.
		back, ok := backSteps[p.step]
		if !ok {
			return p, tea.Quit
		}
		p.step, p.cursor = back, 0
	case "e", "f":
		if p.step == stepTierClient {
			p.cursor = 0
			p.step = stepTierEffort
			if key.String() == "f" {
				p.step, p.fallbacks = stepTierFallback, nil
			}
		}
	case "up", "k":
		p.cursor = max(p.cursor-1, 0)
	case "down", "j":
		p.cursor = min(p.cursor+1, len(p.options())-1)
	case "enter":
		if options := p.options(); len(options) > 0 {
			return p.pick(options[p.cursor])
		}
	}
	return p, nil
}

// backSteps is the step esc returns to from each step.
var backSteps = map[int]int{
	stepName:         stepMenu,
	stepTierClient:   stepName,
	stepTierModel:    stepTierClient,
	stepTierEffort:   stepTierClient,
	stepTierFallback: stepTierClient,
}

func (p picker) pick(opt string) (tea.Model, tea.Cmd) {
	at := p.cursor
	p.cursor = 0
	switch p.step {
	case stepMenu:
		if opt != "custom" {
			p.sets, p.done = append(p.sets, []string{"tier", "preset", opt}), true
			return p, tea.Quit
		}
		p.step = stepName
	case stepName:
		if opt == "save" {
			p.done = true
			return p, tea.Quit
		}
		p.name, p.client = opt, ""
		p.step = stepTierClient
	case stepTierClient:
		if opt == reset {
			return p.queue(stepTierClient, at, []string{"tier", "reset", p.name})
		}
		p.client, p.step = opt, stepTierModel
	case stepTierModel:
		set := []string{"tier", "set", p.name, "--client", p.client}
		if opt != newest {
			set = append(set, "--model", opt)
		}
		return p.queue(stepTierModel, at, set)
	case stepTierEffort:
		if opt == tierDefault {
			opt = ""
		}
		return p.queue(stepTierEffort, at, []string{"tier", "set", p.name, "--effort", opt})
	case stepTierFallback:
		switch opt {
		case automatic:
			return p.queue(stepTierFallback, at, []string{"tier", "set", p.name, "--fallback", ""})
		case applyFallbacks:
			return p.queue(stepTierFallback, at, []string{"tier", "set", p.name, "--fallback", strings.Join(p.fallbacks, ",")})
		default:
			p.fallbacks = slices.Concat(p.fallbacks, []string{opt})
		}
	}
	return p, nil
}

// queue applies sets to the pending choice as save will. When one is
// refused, it stays on step with the reason and queues nothing, so the
// pending list only holds changes that save writes.
func (p picker) queue(step, cursor int, sets ...[]string) (tea.Model, tea.Cmd) {
	c := p.applied()
	for _, set := range sets {
		next, err := change(c, set, p.catalog)
		if err != nil {
			p.step, p.cursor, p.refused = step, cursor, err.Error()
			return p, nil
		}
		c = next
	}
	p.sets, p.step = append(p.sets, sets...), stepName
	return p, nil
}

// stepTitles say what each step asks for, after the command's name.
var stepTitles = []string{
	"choose a preset, or custom to set tiers one by one",
	"choose a tier to set, or save",
	"client to serve %s",
	"model for %s on %s",
	"tier effort for %s",
	"select fallbacks for %s in order",
}

// View draws the step with the ui design system: a title, the options with
// the cursor's row accented and their details dim, then what the step needs
// beside them, and the keys.
func (p picker) View() tea.View {
	s := p.style
	var b strings.Builder
	title := stepTitles[p.step]
	switch strings.Count(title, "%s") {
	case 1:
		title = fmt.Sprintf(title, p.name)
	case 2:
		title = fmt.Sprintf(title, p.name, p.client)
	}
	b.WriteString(s.Title("harness models", title) + "\n\n")
	opts := p.options()
	first := min(max(p.cursor-visibleRows/2, 0), max(len(opts)-visibleRows, 0))
	var rows [][]string
	for i := first; i < min(first+visibleRows, len(opts)); i++ {
		mark, label := "  ", p.label(opts[i])
		if i == p.cursor {
			mark, label = s.Accent("›")+" ", s.Bold(label)
		}
		rows = append(rows, []string{mark + label, p.detail(opts[i])})
	}
	for _, line := range s.Table(nil, rows) {
		b.WriteString(line + "\n")
	}
	if len(opts) > visibleRows {
		b.WriteString("  " + s.Dim(fmt.Sprintf("%d of %d", p.cursor+1, len(opts))) + "\n")
	}
	if p.step == stepMenu && p.cursor < len(opts) && opts[p.cursor] != "custom" {
		b.WriteString("\n" + s.Title(opts[p.cursor], "runs each tier on") + "\n")
		for _, line := range p.presetPreview(opts[p.cursor]) {
			b.WriteString(line + "\n")
		}
	}
	if p.step == stepTierClient {
		b.WriteString("\n" + s.Dim("e edit effort  f edit fallback order") + "\n")
	}
	if p.step == stepTierFallback {
		b.WriteString("\n" + s.Dim("new order "+cmp.Or(strings.Join(p.fallbacks, " > "), "none selected")) + "\n")
	}
	if p.refused != "" {
		b.WriteString("\n" + s.Warn(p.refused) + "\n")
	}
	if p.step == stepTierClient {
		if _, err := p.catalog.Codex(); err != nil {
			b.WriteString("\n" + s.Warn("codex unavailable: "+err.Error()) + "\n")
		}
		if _, err := p.catalog.OpenCode(); err != nil {
			b.WriteString("\n" + s.Warn("opencode unavailable: "+err.Error()) + "\n")
		}
		if _, err := p.catalog.Antigravity(); err != nil {
			b.WriteString("\n" + s.Warn("antigravity unavailable: "+err.Error()) + "\n")
		}
	}
	if p.step == stepName && len(p.sets) > 0 {
		b.WriteString("\n" + s.Title("pending", "written on save") + "\n")
		for _, set := range p.sets {
			b.WriteString("  harness models " + strings.Join(set, " ") + "\n")
		}
	}
	back := "esc back"
	if p.step == stepMenu {
		back = "esc quit"
	}
	b.WriteString("\n" + s.Dim("↑/↓ move  enter select  "+back+"  q quit without writing") + "\n")
	return tea.NewView(p.fit(b.String()))
}

// fit cuts each line to the terminal's width, so a long model id or command
// cannot wrap and break the layout.
func (p picker) fit(view string) string {
	if p.width <= 0 {
		return view
	}
	lines := strings.Split(view, "\n")
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, p.width, "…")
	}
	return strings.Join(lines, "\n")
}

// label is how an option reads: a tier in its hue, save accented, reset
// cautioned.
func (p picker) label(opt string) string {
	s := p.style
	switch {
	case p.step == stepName && opt == "save":
		return s.Accent(opt)
	case opt == reset:
		return s.Caution(opt)
	case p.step == stepName && slices.Contains(Tiers, opt):
		return s.Color(ui.Hue(slices.Index(Tiers, opt)), opt)
	}
	return opt
}

// detail is an option's dim note: what a preset does, or what a tier runs
// on now, pending sets included.
func (p picker) detail(opt string) string {
	s := p.style
	switch p.step {
	case stepMenu:
		note := presetNotes[opt]
		if opt == "custom" {
			note = "set tiers one by one"
		}
		if opt == p.choice.preset() {
			note += "  " + s.Accent("current")
		}
		return s.Dim(note)
	case stepTierClient:
		if opt == reset {
			c := p.applied()
			delete(c.Tiers, p.name)
			b, _ := c.binding(p.name)
			model, _ := c.Model(p.name, b.Client, p.catalog)
			return s.Dim("back to preset " + c.preset() + ": " + b.Client + " › " + cmp.Or(model, "unavailable"))
		}
	case stepName:
		c := p.applied()
		mark := ""
		if _, set := c.Tiers[opt]; set {
			mark = "  " + s.Accent("set")
		}
		switch {
		case slices.Contains(Tiers, opt):
			b, _ := c.binding(opt)
			model, _ := c.Model(opt, b.Client, p.catalog)
			return s.Dim(ui.Pad("", 10)+ui.Pad(b.Client, 6)+" › "+cmp.Or(model, "unavailable")+
				"  effort "+tierEffort(opt, b)+"  fallbacks "+cmp.Or(strings.Join(c.cascade(opt, b, p.catalog), " > "), "none")) + mark
		case opt == "save":
			if len(p.sets) == 1 {
				return s.Dim("write 1 pending change")
			}
			return s.Dim(fmt.Sprintf("write %d pending changes", len(p.sets)))
		}
	case stepTierModel:
		if opt == newest {
			return p.newestDetail()
		}
	}
	return ""
}

// newestDetail says what a launch at the tier runs on once it is served by the
// client's newest model: that model, the fallback when the client lists none
// for the tier, or that nothing can run.
func (p picker) newestDetail() string {
	s := p.style
	next, err := change(p.applied(), []string{"tier", "set", p.name, "--client", p.client}, p.catalog)
	if err != nil {
		return s.Caution(err.Error())
	}
	m, _ := next.underPreset(p.name, next.preset(), p.catalog)
	switch {
	case m.Problem != "":
		return s.Caution("none listed for " + p.name)
	case m.Tier != "":
		return s.Dim("falls back to " + m.Tier + ": " + m.Client + " › " + m.Model)
	}
	return s.Dim("now " + m.Model)
}

// presetPreview is what each tier would run on under a preset.
func (p picker) presetPreview(preset string) []string {
	s := p.style
	var pairs [][2]string
	for _, tier := range Tiers {
		m, alternatives := p.applied().underPreset(tier, preset, p.catalog)
		pairs = append(pairs, [2]string{tier, drawChoice(s, m, alternatives)})
	}
	return s.Fields(pairs...)
}

func (p picker) save(path string) (bool, error) {
	if !p.done || len(p.sets) == 0 {
		return false, nil
	}
	choice, err := Load(path)
	if err != nil {
		return false, err
	}
	for _, args := range p.sets {
		if choice, err = change(choice, args, p.catalog); err != nil {
			return false, err
		}
	}
	err = Save(path, choice)
	return err == nil, err
}
