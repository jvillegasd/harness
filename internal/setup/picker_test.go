package setup

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

var (
	keyUp        = tea.KeyPressMsg{Code: tea.KeyUp}
	keyDown      = tea.KeyPressMsg{Code: tea.KeyDown}
	keyEnter     = tea.KeyPressMsg{Code: tea.KeyEnter}
	keyEsc       = tea.KeyPressMsg{Code: tea.KeyEscape}
	keyBackspace = tea.KeyPressMsg{Code: tea.KeyBackspace}
	keyCtrlC     = tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	keyCtrlU     = tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl}
	keyQ         = tea.KeyPressMsg{Code: 'q', Text: "q"}
)

func typeText(text string) []tea.KeyPressMsg {
	keys := make([]tea.KeyPressMsg, 0, len(text))
	for _, r := range text {
		keys = append(keys, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return keys
}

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
	opts := p.options()
	i := slices.Index(opts, opt)
	if i < 0 {
		t.Fatalf("step %d does not offer %q: %v", p.step, opt, opts)
	}
	for p.cursor < i {
		p = drive(t, p, keyDown)
	}
	for p.cursor > i {
		p = drive(t, p, keyUp)
	}
	return drive(t, p, keyEnter)
}

func initGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	return dir
}

func TestPickerDefaultsToRecommendedModeAndAppliesLocal(t *testing.T) {
	root := initGitRepo(t)
	mkdir(t, root, "internal", "auth")

	ctx := probeRepo(root)
	p := newPicker(ctx, "")
	if got := p.options()[p.cursor]; got != "local" {
		t.Fatalf("default cursor = %q, want local when no GitHub remote exists", got)
	}

	p = drive(t, p, keyEnter)
	if p.step != stepConfirm {
		t.Fatalf("after selecting local, step = %d, want stepConfirm (%d)", p.step, stepConfirm)
	}
	view := p.View().Content
	for _, want := range []string{"local", "internal/auth/**", "docs/agents/harness.json"} {
		if !strings.Contains(view, want) {
			t.Errorf("confirm view missing %q:\n%s", want, view)
		}
	}

	p = choose(t, p, "apply")
	if !p.done {
		t.Fatal("apply did not mark picker done")
	}
	if p.plan.mode != "local" || p.plan.tracker != "" {
		t.Errorf("plan = %+v, want local with empty tracker", p.plan)
	}
	if !slices.Equal(p.plan.paths, []string{"internal/auth/**"}) {
		t.Errorf("plan.paths = %v, want [internal/auth/**]", p.plan.paths)
	}
}

func TestPickerTrackerStepAcceptsCustomNameIncludingQAndAllowsBack(t *testing.T) {
	root := initGitRepo(t)
	ctx := probeRepo(root)
	p := newPicker(ctx, "")

	p = choose(t, p, "tracker")
	if p.step != stepTracker {
		t.Fatalf("after selecting tracker, step = %d, want stepTracker (%d)", p.step, stepTracker)
	}
	// Empty tracker is refused.
	p = drive(t, p, keyEnter)
	if p.step != stepTracker || p.refused == "" {
		t.Fatalf("empty tracker should stay on stepTracker with refused reason, got step=%d refused=%q", p.step, p.refused)
	}

	// Typing 'q' inside tracker name must type 'q', not quit.
	p = drive(t, p, typeText("quick")...)
	if p.tracker != "quick" {
		t.Fatalf("tracker input = %q, want quick", p.tracker)
	}
	p = drive(t, p, keyEnter)
	if p.step != stepConfirm {
		t.Fatalf("after entering tracker, step = %d, want stepConfirm (%d)", p.step, stepConfirm)
	}

	// Esc from confirm returns to tracker step, then esc returns to mode step.
	p = drive(t, p, keyEsc)
	if p.step != stepTracker {
		t.Fatalf("esc from confirm = step %d, want stepTracker", p.step)
	}
	p = drive(t, p, keyCtrlU)
	p = drive(t, p, typeText("linear")...)
	p = drive(t, p, keyEnter)
	p = choose(t, p, "apply")
	if !p.done || p.plan.mode != "tracker" || p.plan.tracker != "linear" {
		t.Fatalf("final plan = %+v (done=%v), want tracker=linear", p.plan, p.done)
	}
}

func TestPickerStealthModeAndCancelWriteNothing(t *testing.T) {
	root := initGitRepo(t)
	ctx := probeRepo(root)
	p := newPicker(ctx, "")

	p = choose(t, p, "stealth")
	if p.step != stepConfirm {
		t.Fatalf("after selecting stealth, step = %d, want stepConfirm", p.step)
	}
	if !strings.Contains(p.plan.target, filepath.Join("harness", "harness.json")) {
		t.Errorf("stealth target = %q, want .../harness/harness.json", p.plan.target)
	}
	p = choose(t, p, "cancel")
	if p.done {
		t.Fatal("cancel marked picker done")
	}

	// Esc on stepMode or q quits without writing.
	p2 := drive(t, newPicker(ctx, ""), keyQ)
	if p2.done {
		t.Fatal("q on stepMode marked picker done")
	}
	p3 := drive(t, newPicker(ctx, ""), keyEsc)
	if p3.done {
		t.Fatal("esc on stepMode marked picker done")
	}
	p4 := drive(t, newPicker(ctx, ""), keyCtrlC)
	if p4.done {
		t.Fatal("ctrl+c marked picker done")
	}
}

func TestPickerPreFillsGitHubTrackerWhenGitHubRemoteExists(t *testing.T) {
	root := initGitRepo(t)
	cmd := exec.Command("git", "-C", root, "remote", "add", "origin", "https://github.com/o/r.git")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git remote add: %v\n%s", err, out)
	}
	p := newPicker(probeRepo(root), "")
	if got := p.options()[p.cursor]; got != "tracker" {
		t.Fatalf("default cursor = %q, want tracker when GitHub remote exists", got)
	}
	p = drive(t, p, keyEnter)
	if p.step != stepTracker || p.tracker != "github" {
		t.Fatalf("step=%d tracker=%q, want stepTracker with prefilled github", p.step, p.tracker)
	}
	p = drive(t, p, keyEnter)
	p = choose(t, p, "apply")
	if !p.done || p.plan.tracker != "github" {
		t.Fatalf("plan = %+v (done=%v), want github", p.plan, p.done)
	}
}

func TestPickerRefusesInvalidExistingGlobAndWarnsStealthPrecedence(t *testing.T) {
	root := initGitRepo(t)
	cfgPath := filepath.Join(root, "docs", "agents", "harness.json")
	mkdir(t, root, "docs", "agents")
	if err := os.WriteFile(cfgPath, []byte(`{"criticalPaths": ["/absolute"]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	p := newPicker(probeRepo(root), "")
	p = choose(t, p, "local")
	if p.step != stepMode || !strings.Contains(p.refused, "/absolute") {
		t.Fatalf("invalid glob should stay on stepMode with refusal, got step=%d refused=%q", p.step, p.refused)
	}

	// Stealth reads its own target file, so it succeeds and warns about committed precedence.
	p = choose(t, p, "stealth")
	if p.step != stepConfirm {
		t.Fatalf("selecting stealth should reach stepConfirm, got step=%d refused=%q", p.step, p.refused)
	}
	if view := p.View().Content; !strings.Contains(view, "still takes precedence") {
		t.Errorf("stealth confirm view missing precedence warning:\n%s", view)
	}
}

func TestPickerReloadsPlanWhenTargetChangesBeforeApply(t *testing.T) {
	root := initGitRepo(t)
	cfgPath := filepath.Join(root, "docs", "agents", "harness.json")
	mkdir(t, root, "docs", "agents")
	if err := os.WriteFile(cfgPath, []byte(`{"version": 1}`), 0o644); err != nil {
		t.Fatal(err)
	}

	p := choose(t, newPicker(probeRepo(root), ""), "local")
	if p.step != stepConfirm {
		t.Fatalf("step = %d, want stepConfirm", p.step)
	}

	// Simulate a concurrent edit adding a new key while paused on confirm.
	if err := os.WriteFile(cfgPath, []byte(`{"version": 1, "labels": {"blocked": "blocked"}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	p = choose(t, p, optApply)
	if p.done || p.step != stepConfirm || !strings.Contains(p.refused, "changed on disk") {
		t.Fatalf("first apply after disk change should reload plan and stay on stepConfirm, got done=%v step=%d refused=%q", p.done, p.step, p.refused)
	}
	if !strings.Contains(string(p.plan.body), `"labels"`) {
		t.Fatalf("reloaded plan dropped concurrent key:\n%s", p.plan.body)
	}

	p = choose(t, p, optApply)
	if !p.done {
		t.Fatal("second apply after reload should finish")
	}
}

func TestRunCommandInteractiveDispatch(t *testing.T) {
	prevInteractive := isInteractive
	isInteractive = func(io.Reader, io.Writer) bool { return true }
	t.Cleanup(func() { isInteractive = prevInteractive })

	// Case 1: quit writes nothing.
	root1 := initGitRepo(t)
	t.Chdir(root1)
	var out1, err1 bytes.Buffer
	code := runCommand(nil, strings.NewReader("q"), &out1, &err1)
	if code != 0 || !strings.Contains(out1.String(), "nothing written") {
		t.Fatalf("interactive quit exited %d stdout=%q stderr=%q", code, out1.String(), err1.String())
	}
	if _, err := os.Stat(filepath.Join(root1, "docs", "agents", "harness.json")); err == nil {
		t.Fatal("interactive quit wrote config file")
	}

	// Case 2: --tracker linear without --mode still opens interactive picker and pre-fills linear.
	root2 := initGitRepo(t)
	t.Chdir(root2)
	var out2, err2 bytes.Buffer
	code = runCommand([]string{"--tracker", "linear"}, strings.NewReader("q"), &out2, &err2)
	if code != 0 || !strings.Contains(out2.String(), "nothing written") {
		t.Fatalf("interactive --tracker quit exited %d stdout=%q stderr=%q", code, out2.String(), err2.String())
	}
	if _, err := os.Stat(filepath.Join(root2, "docs", "agents", "harness.json")); err == nil {
		t.Fatal("--tracker without --mode bypassed interactive picker")
	}

	// Pressing enter (mode=tracker preselected), enter (tracker=linear prefilled), enter (apply).
	var out3, err3 bytes.Buffer
	code = runCommand([]string{"--tracker", "linear"}, strings.NewReader("\r\r\r"), &out3, &err3)
	if code != 0 || !strings.Contains(out3.String(), "mode tracker") || !strings.Contains(out3.String(), "tracker: linear") {
		t.Fatalf("interactive --tracker apply exited %d stdout=%q stderr=%q", code, out3.String(), err3.String())
	}
	raw, err := os.ReadFile(filepath.Join(root2, "docs", "agents", "harness.json"))
	if err != nil || !strings.Contains(string(raw), `"tracker": "linear"`) {
		t.Fatalf("config after interactive --tracker apply: err=%v body=%s", err, raw)
	}
}
