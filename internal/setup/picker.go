package setup

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jvillegasd/harness/internal/changemap"
	"github.com/jvillegasd/harness/internal/ui"
)

const (
	stepMode = iota
	stepTracker
	stepConfirm
)

const (
	optApply  = "apply"
	optCancel = "cancel"
)

type picker struct {
	step        int
	cursor      int
	ctx         repoContext
	trackerFlag string
	mode        string
	tracker     string
	plan        plan
	done        bool
	refused     string
	style       ui.Style
	width       int
}

func newPicker(ctx repoContext, trackerFlag string) picker {
	def := ctx.defaultMode()
	if trackerFlag != "" {
		def = "tracker"
	}
	cursor := max(slices.Index(modes, def), 0)
	return picker{
		step:        stepMode,
		cursor:      cursor,
		ctx:         ctx,
		trackerFlag: trackerFlag,
		style:       ui.Plain,
	}
}

func (p picker) options() []string {
	switch p.step {
	case stepMode:
		return modes
	case stepConfirm:
		return []string{optApply, optCancel}
	}
	return nil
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
	if p.step == stepTracker {
		return p.updateTracker(key)
	}
	switch key.String() {
	case "q", "ctrl+c":
		return p, tea.Quit
	case "esc":
		if p.step == stepMode {
			return p, tea.Quit
		}
		if p.mode == "tracker" {
			p.step = stepTracker
			return p, nil
		}
		p.step = stepMode
		p.cursor = max(slices.Index(modes, p.mode), 0)
	case "up", "k":
		p.cursor = max(p.cursor-1, 0)
	case "down", "j":
		p.cursor = min(p.cursor+1, len(p.options())-1)
	case "enter":
		if opts := p.options(); len(opts) > 0 && p.cursor < len(opts) {
			return p.pick(opts[p.cursor])
		}
	}
	return p, nil
}

func (p picker) updateTracker(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "ctrl+c":
		return p, tea.Quit
	case "esc":
		p.step = stepMode
		p.cursor = max(slices.Index(modes, "tracker"), 0)
		return p, nil
	case "backspace":
		if r := []rune(p.tracker); len(r) > 0 {
			p.tracker = string(r[:len(r)-1])
		}
		return p, nil
	case "ctrl+u":
		p.tracker = ""
		return p, nil
	case "enter":
		name := strings.TrimSpace(p.tracker)
		if name == "" {
			p.refused = "enter a tracker name"
			return p, nil
		}
		p.tracker = name
		pl, err := preparePlan(p.ctx, "tracker", p.tracker)
		if err != nil {
			p.refused = err.Error()
			return p, nil
		}
		p.plan = pl
		p.step = stepConfirm
		p.cursor = 0
		return p, nil
	}
	if key.Text != "" {
		p.tracker += key.Text
	}
	return p, nil
}

func (p picker) pick(opt string) (tea.Model, tea.Cmd) {
	switch p.step {
	case stepMode:
		p.mode = opt
		if opt == "tracker" {
			if p.trackerFlag != "" {
				p.tracker = p.trackerFlag
			} else {
				p.tracker = p.ctx.defaultTracker()
			}
			p.step = stepTracker
			return p, nil
		}
		p.tracker = ""
		pl, err := preparePlan(p.ctx, p.mode, "")
		if err != nil {
			p.refused = err.Error()
			return p, nil
		}
		p.plan = pl
		p.step = stepConfirm
		p.cursor = 0
	case stepConfirm:
		if opt == optApply {
			changed, err := planChanged(p.plan)
			if err != nil {
				p.refused = err.Error()
				return p, nil
			}
			if changed {
				pl, err := preparePlan(p.ctx, p.mode, p.tracker)
				if err != nil {
					p.refused = err.Error()
					return p, nil
				}
				p.plan = pl
				p.refused = "config changed on disk; review the updated plan and apply again"
				return p, nil
			}
			p.done = true
			return p, tea.Quit
		}
		p.done = false
		return p, tea.Quit
	}
	return p, nil
}

func (p picker) modeDetail(m string) string {
	var base string
	switch m {
	case "tracker":
		base = "commit docs/agents/harness.json with a tracker"
	case "local":
		base = "commit docs/agents/harness.json without a tracker"
	case "stealth":
		base = "store outside the tree in <git-common-dir>/harness/harness.json and exclude /docs/agents/"
	}
	var notes []string
	if m == p.ctx.currentMode() {
		notes = append(notes, "current")
	} else if m == "tracker" && p.ctx.github {
		notes = append(notes, "GitHub remote detected")
	}
	if len(notes) > 0 {
		return p.style.Dim(base + " (" + strings.Join(notes, ", ") + ")")
	}
	return p.style.Dim(base)
}

func (p picker) View() tea.View {
	s := p.style
	var b strings.Builder
	switch p.step {
	case stepMode:
		b.WriteString(s.Title("harness setup", "choose how this repository stores harness config") + "\n\n")
		var rows [][]string
		for i, m := range modes {
			mark, label := "  ", m
			if i == p.cursor {
				mark, label = s.Accent("›")+" ", s.Bold(m)
			}
			rows = append(rows, []string{mark + label, p.modeDetail(m)})
		}
		for _, line := range s.Table(nil, rows) {
			b.WriteString(line + "\n")
		}
		if p.refused != "" {
			b.WriteString("\n" + s.Warn(p.refused) + "\n")
		}
		b.WriteString("\n" + s.Dim("↑/↓ move  enter select  esc/q quit without writing") + "\n")
	case stepTracker:
		b.WriteString(s.Title("harness setup", "tracker name for tracker mode") + "\n\n")
		value := p.tracker
		if value == "" {
			value = s.Dim("e.g. github, linear, jira")
		} else {
			value = s.Bold(value)
		}
		b.WriteString("  " + s.Accent("›") + " " + value + "\n")
		if p.refused != "" {
			b.WriteString("\n" + s.Warn(p.refused) + "\n")
		}
		b.WriteString("\n" + s.Dim("type name  backspace delete  ctrl+u clear  enter continue  esc back  ctrl+c quit") + "\n")
	case stepConfirm:
		b.WriteString(s.Title("harness setup", "review and apply") + "\n\n")
		summary := [][]string{
			{"  " + s.Dim("mode"), p.plan.mode},
			{"  " + s.Dim("config"), p.plan.target},
			{"  " + s.Dim("tracker"), orNone(p.plan.tracker)},
			{"  " + s.Dim("criticalPaths"), orNone(strings.Join(p.plan.paths, ", "))},
		}
		if p.plan.mode == "stealth" {
			summary = append(summary, []string{"  " + s.Dim("exclude"), docsAgents + " in <git-common-dir>/info/exclude"})
		}
		for _, line := range s.Table(nil, summary) {
			b.WriteString(line + "\n")
		}
		if p.plan.mode == "stealth" && p.ctx.hasCommitted {
			b.WriteString("\n" + s.Warn(fmt.Sprintf("%s still takes precedence over the stealth config; remove it to switch", changemap.ConfigPath)) + "\n")
		}
		if p.refused != "" {
			b.WriteString("\n" + s.Warn(p.refused) + "\n")
		}
		b.WriteString("\n")
		confirmDetails := map[string]string{
			optApply:  "write the configuration",
			optCancel: "quit without writing",
		}
		var rows [][]string
		for i, opt := range p.options() {
			mark, label := "  ", opt
			if i == p.cursor {
				mark, label = s.Accent("›")+" ", s.Bold(opt)
			}
			rows = append(rows, []string{mark + label, s.Dim(confirmDetails[opt])})
		}
		for _, line := range s.Table(nil, rows) {
			b.WriteString(line + "\n")
		}
		b.WriteString("\n" + s.Dim("↑/↓ move  enter select  esc back  q quit without writing") + "\n")
	}
	return tea.NewView(p.fit(b.String()))
}

func (p picker) fit(view string) string {
	if p.width <= 0 {
		return view
	}
	lines := strings.Split(view, "\n")
	for i, line := range lines {
		if ansi.StringWidth(line) > p.width {
			lines[i] = ansi.Truncate(line, p.width, "…")
		}
	}
	return strings.Join(lines, "\n")
}
