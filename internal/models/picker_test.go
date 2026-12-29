package models

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

var (
	keyUp    = tea.KeyPressMsg{Code: tea.KeyUp}
	keyDown  = tea.KeyPressMsg{Code: tea.KeyDown}
	keyEnter = tea.KeyPressMsg{Code: tea.KeyEnter}
	keyEsc   = tea.KeyPressMsg{Code: tea.KeyEscape}
	keyQ     = tea.KeyPressMsg{Code: 'q', Text: "q"}
)

func drive(t *testing.T, p picker, keys ...tea.KeyPressMsg) picker {
	t.Helper()
	for _, k := range keys {
		next, _ := p.Update(k)
		p = next.(picker)
	}
	return p
}

func choose(t *testing.T, p picker, opt string) picker {
	t.Helper()
	i := slices.Index(p.options(), opt)
	if i < 0 {
		t.Fatalf("step %d does not offer %q: %v", p.step, opt, p.options())
	}
	for p.cursor < i {
		p = drive(t, p, keyDown)
	}
	return drive(t, p, keyEnter)
}

func show(t *testing.T, path string) string {
	t.Helper()
	return flat(t, path)
}

func catalogOf(opencode []string, err error) *Catalog {
	return &Catalog{
		opencode: opencode, opencodeErr: err, opencodeDone: true,
		codexErr: errors.New("codex missing"), codexDone: true,
		antigravityErr: errors.New("agy missing"), agyDone: true,
	}
}

func codexCatalogOf() *Catalog {
	return &Catalog{
		codex:        []string{"gpt-6-luna", "gpt-6.1-sol"},
		codexEfforts: map[string][]string{"gpt-6-luna": {"low", "medium"}, "gpt-6.1-sol": {"low", "high", "ultra"}},
		codexDone:    true,
		opencodeErr:  errors.New("opencode missing"), opencodeDone: true,
		antigravityErr: errors.New("agy missing"), agyDone: true,
	}
}

func antigravityCatalogOf() *Catalog {
	return &Catalog{
		antigravity: []string{"gemini-4-neon", "gemini-4-carbon", "gemini-4-hydrogen"},
		antigravityEfforts: map[string][]string{
			"gemini-4-neon":     {"low", "medium", "high", "xhigh"},
			"gemini-4-carbon":   {"low", "medium", "high"},
			"gemini-4-hydrogen": {"low", "medium", "high"},
		},
		agyDone:  true,
		codexErr: errors.New("codex missing"), codexDone: true,
		opencodeErr: errors.New("opencode missing"), opencodeDone: true,
	}
}

func statePath(t *testing.T) string {
	t.Setenv("PATH", t.TempDir())
	return filepath.Join(t.TempDir(), "state.json")
}

func fresh(cat *Catalog) picker { return newPicker(cat, Choice{}) }

func TestPickerPresetStoresWhatSetStores(t *testing.T) {
	for name := range Presets {
		viaSet, viaPicker := statePath(t), statePath(t)
		if _, err := run(viaSet, []string{"tier", "preset", name}, &strings.Builder{}); err != nil {
			t.Fatal(err)
		}
		p := choose(t, fresh(catalogOf(nil, nil)), name)
		if !p.done {
			t.Fatalf("%s: choosing a preset did not finish the picker", name)
		}
		if _, err := p.save(viaPicker); err != nil {
			t.Fatal(err)
		}
		a, _ := os.ReadFile(viaSet)
		b, _ := os.ReadFile(viaPicker)
		if string(a) != string(b) {
			t.Errorf("%s: picker stored %s, set stored %s", name, b, a)
		}
		if show(t, viaSet) != show(t, viaPicker) {
			t.Errorf("%s: show differs between picker and set", name)
		}
	}
}

func TestPickerServesATierFromAClient(t *testing.T) {
	clients := choose(t, choose(t, fresh(codexCatalogOf()), "custom"), "high")
	if got := clients.options(); !slices.Equal(got, []string{"claude", "codex"}) {
		t.Errorf("clients offered %v", got)
	}
	models := choose(t, clients, "codex")
	if got := models.options(); !slices.Equal(got, []string{newest, "gpt-6-luna", "gpt-6.1-sol"}) {
		t.Errorf("codex models offered %v", got)
	}
	p := choose(t, choose(t, models, "gpt-6.1-sol"), "save")
	if !slices.Equal(p.sets[0], []string{"tier", "set", "high", "--client", "codex", "--model", "gpt-6.1-sol"}) {
		t.Errorf("tier set %v", p.sets)
	}
	opencode := choose(t, choose(t, choose(t, fresh(catalogOf([]string{"openai/gpt-5.6-sol"}, nil)), "custom"), "fast"), "opencode")
	if got := opencode.options(); !slices.Equal(got, []string{"openai/gpt-5.6-sol"}) {
		t.Errorf("opencode offers no newest, only listed models: %v", got)
	}
}

func TestPickerHidesOpenCodeWhenItListsNothing(t *testing.T) {
	p := choose(t, choose(t, fresh(catalogOf(nil, errors.New("opencode missing"))), "custom"), "high")
	if got := p.options(); !slices.Equal(got, []string{"claude"}) {
		t.Errorf("clients offered %v, want claude only", got)
	}
	if !strings.Contains(p.View().Content, "opencode missing") {
		t.Error("view does not say why opencode is unavailable")
	}
}

func TestPickerCancelWritesNothing(t *testing.T) {
	custom := choose(t, choose(t, choose(t, fresh(catalogOf(nil, nil)), "custom"), "high"), "claude")
	for name, p := range map[string]picker{
		"menu":          fresh(catalogOf(nil, nil)),
		"after an edit": choose(t, custom, "sonnet"),
	} {
		p = drive(t, p, keyDown, keyUp)
		next, cmd := p.Update(keyQ)
		if cmd == nil {
			t.Fatalf("%s: q did not quit", name)
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("%s: q did not quit", name)
		}
		p = next.(picker)
		path := statePath(t)
		if wrote, err := p.save(path); err != nil || wrote {
			t.Fatalf("%s: save wrote=%v err=%v", name, wrote, err)
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: cancelling wrote %s", name, path)
		}
	}
}

func TestPickerMapsAClaudeTierToAnAlias(t *testing.T) {
	p := choose(t, choose(t, choose(t, fresh(catalogOf(nil, nil)), "custom"), "heavy"), "claude")
	p = choose(t, choose(t, p, "fable"), "save")
	if !slices.Equal(p.sets[0], []string{"tier", "set", "heavy", "--client", "claude", "--model", "fable"}) {
		t.Errorf("tier set %v", p.sets)
	}
}

func TestPickerOffersAntigravityModelsAndEfforts(t *testing.T) {
	clients := choose(t, choose(t, fresh(antigravityCatalogOf()), "custom"), "high")
	if got := clients.options(); !slices.Equal(got, []string{"claude", "antigravity"}) {
		t.Errorf("clients offered %v", got)
	}
	models := choose(t, clients, "antigravity")
	if got := models.options(); !slices.Equal(got, []string{newest, "gemini-4-neon", "gemini-4-carbon", "gemini-4-hydrogen"}) {
		t.Errorf("antigravity models offered %v", got)
	}
	efforts := drive(t, choose(t, choose(t, models, newest), "high"), tea.KeyPressMsg{Code: 'e', Text: "e"})
	if got := efforts.options(); !slices.Equal(got, []string{tierDefault, "low", "medium", "high", "xhigh"}) {
		t.Errorf("antigravity efforts offered %v", got)
	}
}

func TestPickerEditsTierEffortAndOrderedFallbacks(t *testing.T) {
	path := statePath(t)
	cat := codexCatalogOf()
	cat.antigravity = []string{"gemini-4-neon"}
	cat.antigravityErr = nil
	p := choose(t, choose(t, fresh(cat), "custom"), "high")
	p = drive(t, p, tea.KeyPressMsg{Code: 'e', Text: "e"})
	p = choose(t, p, "high")
	p = choose(t, p, "high")
	p = drive(t, p, tea.KeyPressMsg{Code: 'f', Text: "f"})
	p = choose(t, choose(t, choose(t, p, "codex"), "antigravity"), "apply")
	if view := p.View().Content; !strings.Contains(view, "effort high") || !strings.Contains(view, "codex > antigravity") {
		t.Errorf("picker lacks updated routing settings:\n%s", view)
	}
	p = choose(t, p, "save")
	if wrote, err := p.save(path); err != nil || !wrote {
		t.Fatalf("save: wrote=%v, err=%v", wrote, err)
	}
	c, err := Load(path)
	if err != nil || c.Tiers["high"].Effort != "high" || !slices.Equal(c.Tiers["high"].Fallbacks, []string{"codex", "antigravity"}) {
		t.Errorf("loaded %+v, err=%v", c, err)
	}
}

func TestPickerOffersOnlyTiers(t *testing.T) {
	p := choose(t, fresh(catalogOf(nil, nil)), "custom")
	if got := p.options(); !slices.Equal(got, append(slices.Clone(Tiers), "save")) {
		t.Errorf("the picker offers %v, want only the tiers and save", got)
	}
}

func TestPickerRefusesAChangeSaveWouldRefuse(t *testing.T) {
	listingPath(t)
	p := choose(t, newPicker(new(Catalog), Choice{}), "custom")
	p = choose(t, choose(t, choose(t, p, "high"), "codex"), newest)
	p.name, p.client, p.step = "fast", "codex", stepTierModel
	next, _ := p.pick("gpt-nope")
	p = next.(picker)
	if p.step != stepTierModel || !strings.Contains(p.View().Content, `! codex has no model "gpt-nope"`) {
		t.Errorf("a refused pick left step %d:\n%s", p.step, p.View().Content)
	}
	if len(p.sets) != 1 {
		t.Fatalf("pending = %v, want only the tier change", p.sets)
	}
	p.step, p.cursor = stepName, 0
	p = choose(t, p, "save")
	path := statePath(t)
	if wrote, err := p.save(path); err != nil || !wrote {
		t.Fatalf("the valid change was not saved: wrote=%v err=%v", wrote, err)
	}
}

func TestPickerResetsATier(t *testing.T) {
	listingPath(t)
	choice := Choice{Tiers: map[string]Binding{"high": {Client: "codex"}}}
	p := choose(t, newPicker(new(Catalog), choice), "custom")
	p = choose(t, choose(t, p, "high"), reset)
	if got := fmt.Sprint(p.sets); got != "[[tier reset high]]" {
		t.Fatalf("pending = %s", got)
	}
	if opts := choose(t, p, "fast").options(); slices.Contains(opts, reset) {
		t.Errorf("reset offered for a tier with nothing set: %v", opts)
	}
}
