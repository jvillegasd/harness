# Unhobble harness and replace fixed roles with model routing

## Problem

The harness currently assumes older model limitations and encodes work around seven fixed task roles (`executor`, `code-search`, `worker`, `reviewer`, `review-bugs`, `review-spec`, `review-risk`) rendered across three clients, plus mandatory delegation and prescriptive step-by-step playbooks.

On frontier models (such as Claude Opus 5.5, Claude Fable 5.2, Codex 6.2, and Gemini 4 Neon), this structure adds cost and latency without improving quality:

- Every single-slice code edit is forced out of the main frontier session into an `executor` role (currently routed to a weaker standard-tier model), losing full conversation context and creating a lossy handoff (finding F1, confirmed).
- Even small repository lookups are forced through a `code-search` subagent instead of direct reads (finding F3, confirmed).
- Six task-specific roles couple model selection, access control, and task procedure together across 21 generated client agent files, despite six documented cross-client enforcement gaps, including T3 Code ignoring installed agent files altogether (finding F2, confirmed).
- High-level reviews stack three specialist lens agents plus separate proof, fix, and recheck hops for one pull request, while pinning the reviewer to `low` effort without scaling effort by risk or review level (findings F4 and F6, confirmed).
- Playbooks in `jvillegasd-mode` prescribe rigid ceremonies (literal todo copying, three-agent design fan-out on any function boundary, mandatory change maps on trivial docs edits, and cross-family trail audits on every run) instead of stating goals, verification surfaces, and load-bearing invariants (finding F5, confirmed).
- Unattended runs lack elapsed-time signals and a lightweight friction-reporting path, and the repository lacks a small baseline eval set to verify that removing constraints reduces cost without hurting quality (finding F7, likely).
- Repository setup (`setup-harness`) relies on prose instead of a deterministic CLI, only supports committed repository config (leaving a footprint in third-party repositories), and `harness change-map` has gaps on polyglot or non-`main` repositories (missing `master` base fallback, narrow test/critical patterns, duplicate config reads, and no `maxTier` or line counts in JSON).

Keeping hard boundaries (authority, secrets, destructive command guards, deterministic Go commands, end-to-end verification, and blind final review) while removing obsolete scaffolding lets frontier models work in one continuous loop and lets model routing allocate compute by work profile instead of by role name.

## Behavior

The harness separates three independent concerns: **model routing** (which client, model, and effort serve a unit of work), **skills** (progressive task guidance loaded on demand), and **access profiles** (two generic execution boundaries: read-only `reader` and write-capable `worker`).

### Model routing

Users configure four capability tiers (`heavy`, `high`, `standard`, `fast`), each binding a primary client, an optional ordered fallback cascade of clients, optional per-client model pins, and an optional default effort level:

```sh
harness models tier set high --client claude --fallback antigravity,codex,opencode --effort medium
harness models tier set high --client opencode --model subq/subq-savant-latest
harness models tier set standard --client claude --model sonnet --fallback antigravity,codex --effort medium
harness models tier set fast --client opencode --model opencode/deepseek-v4.1-flash-free --fallback claude,antigravity --effort low
```

Each tier defines one ordered cascade (for example `claude > antigravity > codex > opencode`) that unifies normal resolution, out-of-quota failover, and cross-family selection. When no custom `--fallback` is saved, a deterministic default cascade covers the remaining runnable clients in the preset's order (including `opencode` whenever a model is pinned for that tier).

When a session needs to launch a subagent or pick compute for an isolated unit of work, it resolves a route by tier and options rather than by a task role name:

```sh
harness models route fast --json
harness models route high --other-family claude --json
harness models route high --effort high --other-family claude --exclude antigravity --json
harness models route standard --client claude --json
```

Each `harness models route` call walks the tier's cascade in order, skips any client named in `--exclude` (such as a client that returned a quota or rate-limit error earlier in the session), and prints `{tier, client, model, effort, source, note, fallbacks}`. When `--other-family <current-client>` is passed, resolution picks the first runnable client in the cascade from a different model family than the current session, and sets `note` when only one family remains available so the caller sees the fallback explicitly.

Tier routing defaults to `medium` effort on `heavy`, `high`, and `standard` tiers (and `low` or client default on `fast`), never forcing `high` effort unconditionally. Users on tight budgets can map tiers and cascades to cheaper models (such as Sonnet-class or OpenCode models) and lower effort, while relying on deterministic checks first and escalating effort or tier only when a check fails or a change touches critical paths.

When an assigned client fails at runtime because it is out of quota or rate-limited, the agent does not mutate `~/.harness/state.json` and does not silently invent a substitute model. Instead, it remembers the exhausted client for the rest of the session, re-routes with `--exclude <exhausted-clients>`, and reports the skipped client in its output. If every client in the cascade is exhausted, work that does not require independence falls back inline to the main session; work that requires independence (such as blind review) stops and reports `unverified` in interactive sessions (or runs an explicitly labeled `single-family` blind check in `autopilot` when the session model still has quota).

Tier routing never switches models mid-conversation inside the main session loop, because changing models invalidates prompt caches and drops preserved thinking blocks on downgrade. Inside the main loop, users and skills adjust effort first; routing to another model happens at session start or when spawning a subagent with its own context window.

### Execution and delegation

- **Single-slice work stays inline with cost-aware escalation.** On a single-slice feature, bug fix, or refactor, the main session reads code, writes tests, edits implementation files, and runs real checks directly inside one context window. Work starts at the configured default effort (`medium`, or `low` for mechanical edits), relies on tests or real checks before raising effort, and escalates to `high` effort or a higher tier only when checks fail or the task stalls. Real execution checks stay mandatory even at `low` effort so cheaper runs do not skip verification.
- **Delegation is selective and context-driven.** A session spawns a generic `reader` or `worker` only when one of three benefits holds: bulk reads or logs would crowd the main context window, independent epic slices can run in parallel in isolated worktrees, or an independent blind check needs a fresh context without the author's reasoning.
- **Two generic client profiles replace seven fixed roles.** Installing agents renders only `reader` (read-search tools and read-guard hook) and `worker` (implementation access without nested delegation) for Claude Code, Codex, and OpenCode. Task procedures live in skills and briefs, not in installed agent definitions.

### Unified blind review

- **One blind reviewer scaled to review level and risk.** Automatic and explicit reviews launch one fresh `reader` routed via `harness models route high --other-family <client> --json` (using the tier's configured effort, defaulting to `medium`), blind to author rationale and conversation history. Skills pass `--effort high` only when review level is `high` or the diff touches critical paths, so users who cannot afford `high` effort on every review keep `medium` by default.
- **Unified review criteria in one pass.** The `review` skill combines bug hunting, requirements tracing, and risk inspection in one concise brief template instead of spawning separate static specialist lens agents.
- **Direct reproduction and repair.** The main session reproduces findings on scratch or real checks and fixes confirmed issues directly on the branch instead of hopping through separate proof and fix executors. Final verdicts remain revision-bound comments posted through `harness review verdict` and gated by `/land`.

### Lightweight playbooks and unattended runs

- **`jvillegasd-mode` states goals, completion criteria, and load-bearing order.** Playbooks keep order only where order prevents real defects (reproduce before fixing, pin behavior before refactoring, verify on the real artifact before opening a PR). Three-agent parallel design runs only for one-way architectural or public-contract boundaries, `change-map` still runs deterministically so pull requests keep the `Tiers:` line enforced by `/land` while skipping verbose chat ceremony on `tests-docs`-only changes, and literal step copying is no longer mandatory for simple tasks.
- **Unattended runs report friction and see elapsed time.** In autopilot, when a skill, tool, or environment check is broken, the agent appends a structured friction entry (without secrets) and continues or parks the blocked unit instead of branching mid-task to open a side PR. Long unattended runs track elapsed time against any stated time budget.

### Repository setup modes and `change-map`

`harness setup [--mode tracker|local|stealth]` configures a repository deterministically in one of three modes:

- **`tracker`:** writes committed repository config with `"mode": "tracker"`, `"tracker": "github"` (or another detected/named tracker), and validated `criticalPaths`. `harness tickets publish` pushes drafts to GitHub issues.
- **`local`:** writes committed repository config with `"mode": "local"` (no tracker) and validated `criticalPaths`. Epics and slices stay local, and `harness tickets publish` refuses with a clear mode message.
- **`stealth`:** writes config with `"mode": "stealth"` and validated `criticalPaths` inside the clone's shared git common directory (`<git-common-dir>/harness/harness.json`) and excludes harness working documents (`/docs/agents/`) in `<git-common-dir>/info/exclude`. Nothing is written to or committed in the repository tree, every linked worktree inherits the stealth config automatically, `harness tickets publish` refuses cleanly, and `worktree retire` / `cleanup` recognize stealth exclusions without false holds.

`harness change-map` reads committed repository config first and falls back to stealth config when none is committed (never letting stealth config weaken committed base `criticalPaths`). It falls back across `origin/HEAD`, `main`, and `master` for default base detection, covers polyglot test files (Python, Ruby, Java/Kotlin, Swift alongside Go/JS/TS), expands built-in critical and agent-instruction rules, eliminates duplicate config loads, and includes `mode`, `maxTier`, and per-file `added`/`deleted` line counts in JSON output so `review`, `open-pr`, and `change-map` consume blast radius directly.

## Acceptance criteria

1. A baseline eval manifest of 10 to 15 representative harness tasks exists with pass/fail outcome checks and a repeatable script or protocol that records task pass rate, turns, subagent launches, and token/cost usage before and after harness changes (Slice 01).
2. Unattended autopilot instructions record environment or skill friction to a durable friction log without spawning a mid-task side PR and document elapsed-time pacing for long runs (Slice 01).
3. `harness models tier set` accepts and persists `--effort <e>` and an ordered `--fallback <c1,c2,...>` cascade per tier, validates effort and fallback clients against the client and model catalog, and displays tier effort and fallback order in `harness models show` and the interactive picker (Slice 02).
4. `harness models route <tier> [--client <c>] [--effort <e>] [--other-family <client>] [--exclude <c1,c2>] [--json]` walks the tier's cascade deterministically, returns `{tier, client, model, effort, source, note, fallbacks}`, honors `--exclude` and `--other-family` in cascade order, and reports an explicit fallback `note` when a client is skipped or no alternative family remains (Slice 02).
5. `harness install agents` and `harness agents check` render and verify generic `reader` and `worker` client profiles across Claude Code, Codex, and OpenCode, keeping read-guard and read-search restrictions enforced on `reader` (Slice 03).
6. Delegation, build, investigation, planning, and single-slice playbooks allow the frontier main session to perform single-slice code edits and small repository lookups inline, invoking `harness models route` with `reader` or `worker` only for context isolation, parallel worktrees, or independent checks (Slice 04).
7. The `review` skill runs a single blind `reader` routed via `harness models route high --other-family <client>` (adding `--effort high` only at review level `high` or on critical paths), combines bug, spec, and risk criteria in one brief, reproduces and fixes confirmed findings in the main session, and still produces revision-bound `PASS`, `PASS+NOTES`, or `FAIL` verdicts enforced by `harness land check` (Slice 05).
8. `jvillegasd-mode` playbooks drop mandatory verbatim todo copying, restrict parallel multi-agent design to one-way architectural or public-contract boundaries, drop verbose chat change-map ceremony on `tests-docs`-only changes while keeping the `Tiers:` line enforced by `harness land check`, and make cross-family trail audit opt-in rather than mandatory on every run (Slice 06).
9. Legacy fixed roles (`executor`, `code-search`, `reviewer`, `review-bugs`, `review-spec`, `review-risk`) and `harness models role` are removed from Go code, state loading drops retired role overrides safely without error, reinstall removes obsolete managed role agent files, and human docs and `GLOSSARY.md` match the new routing model with zero dangling role references (Slice 07).
10. `harness setup` and `setup-harness` support `tracker`, `local`, and `stealth` modes (storing stealth config in `<git-common-dir>/harness/harness.json` shared across worktrees and excluding `/docs/agents/` in `<git-common-dir>/info/exclude`), `harness tickets publish` reports mode-aware refusals in `local` and `stealth`, and `harness change-map` reads stealth config, resolves `origin/HEAD`/`main`/`master`, classifies polyglot tests and modern critical paths, removes duplicate config reads, and emits `mode`, `maxTier`, and per-file `added`/`deleted` counts in JSON (Slice 08).

## Test seams

1. **Model routing and state persistence seam (existing CLI and package test seam).**
   - Tests run `harness models` commands and state `Load`/`Save` against temporary state files and stubbed client catalogs.
   - **Proves:** tier effort and fallback-cascade persistence, effort validation, `harness models route` cascade walking with `--exclude` and `--other-family` fallback behavior, interactive picker state edits, and backward-compatible migration of legacy `roles` keys.
   - **Leaves unproven:** whether a live remote account has quota or access to a returned model slug.
   - **Seam it beat:** testing unexported helper functions (misses CLI flag parsing and JSON output shape) and calling live provider CLIs in unit tests (requires credentials and breaks determinism).
2. **Agent rendering, restriction verification, and install seam (existing package test seam).**
   - Tests run agent rendering, restriction matching, unmanaged-file detection, and installer component runs against a temporary home directory.
   - **Proves:** generated `reader` and `worker` definitions match every client's restriction contract, `read-guard` stays wired on `reader`, widened permissions fail `harness agents check`, and reinstall cleans up retired legacy role agent files.
   - **Leaves unproven:** whether live client binaries obey static permission rules when launched with bypass aliases (`ccyolo`, `cxyolo`, `ocyolo`).
   - **Seam it beat:** asserting raw template text without running `RestrictionsMatch` and installer state tracking.
3. **Review verdict and landing gate seam (existing Go command test seam).**
   - Tests run review target/verdict/patch-id and land-check commands against synthetic git repositories and PR verdict comments.
   - **Proves:** unifying review to one blind reviewer preserves verdict parsing, patch-id staleness checks, and `/land` merge holds.
   - **Leaves unproven:** defect recall of a live model under the unified review skill.
   - **Seam it beat:** mocking review comment parsers without end-to-end git diff and patch-id comparison.
4. **Behavioral eval and static contract seam (new seam introduced in Slice 01, paired with existing skill/repo checks).**
   - Static checks verify `go vet ./...`, `go test ./...`, `harness skills verify`, `harness tickets check`, and zero references to retired role names or `harness models role` across skills and docs.
   - Behavioral checks run the Slice 01 eval task set before and after each behavioral slice (Slices 04, 05, 06), comparing pass rate, turns, subagent count, and token/cost totals.
   - **Proves:** zero stale prompt references statically, and real directional impact on accuracy, latency, and cost on actual tasks.
   - **Leaves unproven:** failure modes outside the sampled 10 to 15 tasks until observed in real daily runs.
   - **Seam it beat:** reviewing prompt diffs by inspection alone, which cannot detect regressions in model adherence or cost.
5. **Repository setup, change-map, and worktree stealth seam (existing Go command and package test seam).**
   - Tests run `harness setup`, `harness change-map --json`, `harness tickets publish`, and `harness worktree retire` against synthetic git repositories with linked worktrees (both `main` and `master` default branches, with and without committed repository config).
   - **Proves:** zero tracked or untracked files leaked in `stealth` mode, shared visibility of `<git-common-dir>/harness/harness.json` across linked worktrees, non-weakening precedence when committed base config exists, polyglot test and critical-path classification, `maxTier` and line-count JSON output, and mode-aware `tickets publish` refusals.
   - **Leaves unproven:** subjective human agreement on auto-suggested `criticalPaths` in arbitrary external repositories.
   - **Seam it beat:** testing glob matching in isolation without linked git worktrees and real `.git/info/exclude` behavior.

## Scope and out of scope

### In scope

- Expanding `harness models` with per-tier `effort`, ordered fallback cascades (`--fallback`), and `harness models route` (including `--other-family` and `--exclude`).
- Replacing the seven fixed roles with two generic client profiles (`reader` and `worker`) and migrating `harness install` / `harness agents check` / `harness uninstall`.
- Removing mandatory implementation and small-search delegation from skills and playbooks.
- Consolidating `review` into one blind reviewer pass while preserving proof-by-run and verdict gating.
- Slimming `jvillegasd-mode` playbooks to goal, completion criteria, verification surface, and load-bearing order.
- Adding a baseline eval harness and unattended friction-log / elapsed-time guidance.
- Removing legacy role code, legacy role state keys, and obsolete role agent files, and updating `GLOSSARY.md` and human docs.
- Adding `tracker`, `local`, and `stealth` modes via `harness setup` and `setup-harness`, plus `harness change-map`, `harness tickets`, and `worktree retire` improvements for polyglot and third-party repositories.

### Out of scope

- Changing floor authority, preservation, secrets, or untrusted-text rules (all validated as load-bearing boundaries).
- Weakening or removing `secret-guard`, `read-guard`, client deny/ask permission rules, `harness resume`, or `/land` merge gates.
- Building an LLM-based intent classifier or dynamic mid-turn model switcher inside the main conversation loop.
- Rewriting locked third-party skills managed through the skills lockfile.
- Implementing a new T3 Code read-only `runtimeMode` (lives in T3 Code, outside this repository).

## Decisions

1. **Separate routing, procedure, and access instead of keeping task-named roles.**
   - *Alternative beaten:* keeping the seven roles (`executor`, `code-search`, `worker`, `reviewer`, `review-bugs`, `review-spec`, `review-risk`) and only tweaking their prompts or default tiers.
   - *Reason:* task-named roles multiply generated client files (21 files), fail to enforce uniformly across Codex, OpenCode, and T3 Code, and lock the harness into task-shaped handoffs that Anthropic's guidance explicitly flags as anti-patterns.
2. **Keep two generic profiles (`reader` and `worker`) rather than zero installed agents.**
   - *Alternative beaten:* deleting the `agents` install component completely and relying on prose instructions in every client.
   - *Reason:* Claude Code and OpenCode can structurally enforce read-only tools and `read-guard` on a native `reader` agent, which preserves structural safety boundaries where the client supports them while cutting generated files from 21 to 6.
3. **Keep single-slice code edits inline on the frontier session model rather than routing edits down to `standard`.**
   - *Alternative beaten:* `opusplan`-style routing where a frontier model plans and a cheaper `standard` model writes all code.
   - *Reason:* primary guidance in *Which Claude model should you build with?* and *Unhobbling agent harnesses* shows that keeping code edits on the main model avoids cold starts and lossy handoffs, while reserving cheaper tiers for bulk reads, logs, and parallel fan-out where errors are cheap to spot.
4. **Promote `effort` to a first-class tier and route parameter, defaulting to `medium` with escalation on failure rather than forcing `high` always.**
   - *Alternative beaten:* switching models mid-conversation for different phases of a single-slice task, or defaulting high-tier routes and every review to `high` effort unconditionally.
   - *Reason:* mid-session model switching invalidates the prompt cache and drops preserved thinking blocks on downgrade, while Anthropic's SWE-bench Pro and Opus 5.5 cost measurements show `medium` effort plus real checks handles routine work at roughly 70% of `high` cost, and escalating only failures beats running everything at `high` on both score and spend.
5. **Follow expand, migrate, contract across seven slices rather than one big-bang rewrite.**
   - *Alternative beaten:* deleting roles and rewriting all skills in a single pull request.
   - *Reason:* expand-migrate-contract keeps every pull request green, small enough for one fresh review context, and measurable one behavioral change at a time against the Slice 01 baseline (`principle-sequence-verifiable-units`, `principle-migrate-callers-then-delete-legacy-apis`).
6. **Model tier failover as an ordered per-tier client cascade (`claude > antigravity > codex > opencode`) with reactive `--exclude` rather than hidden quota polling or ad-hoc agent retries.**
   - *Alternative beaten:* single-client tiers that fail hard when out of quota, or letting agents rewrite `~/.harness/state.json` or pick arbitrary fallback models on their own.
   - *Reason:* one ordered cascade unifies normal routing, `--other-family` selection, and out-of-quota failover (`--exclude`) in deterministic Go code while keeping `~/.harness/state.json` strictly human-owned (`principle-model-the-domain`).
7. **Store `stealth` repository config in `<git-common-dir>/harness/harness.json` rather than an ignored working-tree file.**
   - *Alternative beaten:* writing repository config in the working tree and adding it to `.git/info/exclude`.
   - *Reason:* an untracked ignored file in one checkout does not exist inside linked worktrees (`build` or T3 Code worktrees) and can be wiped by `git clean` or flagged during worktree retirement, whereas `<git-common-dir>/harness/harness.json` is automatically shared across all worktrees of the clone and leaves zero footprint in the working tree.

## Rationale

### Caller's view

A human configures models once by capability tier and default effort:

```sh
harness models tier preset balanced
harness models tier set high --client claude --fallback antigravity,codex,opencode --effort medium
harness models tier set fast --client opencode --model opencode/deepseek-v4.1-flash-free --fallback claude,antigravity --effort low
harness models show
```

When an agent works on a feature or bug fix in a session, it edits code and runs tests directly in its own context without spawning an `executor` or `code-search`, escalating effort only if checks fail or the problem stalls. When it genuinely needs a side search over hundreds of files, parallel worktree slices for a multi-slice epic, or an independent blind review before opening a PR, it asks the CLI for a route (passing `--exclude` if a client already hit quota in this session):

```sh
harness models route fast --json
harness models route standard --json
harness models route high --other-family claude --json
harness models route high --effort high --other-family claude --exclude antigravity --json
```

It then launches `reader` (for read-only inspection or blind review) or `worker` (for isolated parallel slice edits) on the returned client, model, and effort.

### Shape that follows

Because the tier configuration already models the four tiers (`heavy`, `high`, `standard`, `fast`) and presets (`balanced`, `claude`, `codex`, `antigravity`), adding `Effort` to tier bindings and exposing `route` with `--other-family` lets the entire role-override layer and six fixed role definitions disappear cleanly once skills migrate.

### Alternative considered and why it lost

**Alternative: keep task roles in Go but make delegation optional in skills.**
This was rejected because leaving seven role definitions, per-role overrides, and lens inheritance in `harness models` and `harness install agents` preserves maintenance drag, invites future skills to couple back to task roles, and still leaves T3 Code delegates simulating installed roles via prose. Deleting the fixed-role layer removes the accidental complexity at the root (`principle-redesign-from-first-principles`).

### Tradeoffs accepted

- Removing `executor` on single-slice tasks trades away author/implementer separation during TDD in favor of full shared context and lower latency; independent blind review at the end of the slice preserves fresh-eyes defect detection before delivery.
- Collapsing three review lenses (`review-bugs`, `review-spec`, `review-risk`) into one blind reviewer trades parallel multi-perspective breadth on huge diffs for lower cost and fewer redundant findings; very large diffs still split by coherent module slices when needed.
- Removing `harness models role` is a breaking CLI change for users with custom role overrides in `~/.harness/state.json`, mitigated by silent cleanup of retired role keys during `Load` and clear migration messaging in CLI help and docs.

### Open questions

1. **Exact cost accounting across non-Claude providers (from F7, confidence: likely):** Claude Code reports token usage and cost directly, while Codex, OpenCode, and Antigravity expose usage differently. Slice 01 should settle the minimum portable metric schema (pass/fail, wall-clock seconds, turns, subagent count, plus token/cost where the client exposes it) before Slices 04 to 06 measure against it.
2. **Default `effort` mapping per tier across providers (from F6):** Antigravity defaults to `medium`, Codex supports `low` through `ultra`, and Claude Opus 5.5 defaults to `medium` while Fable 5.2 defaults to `high`. Slice 02 should verify clean fallback when a client or model rejects a requested effort level (keeping the existing note-and-client-default behavior).
3. **Whether `review` level `high` still warrants optional multi-round recheck vs single-round fix (from F4):** Slice 05 will measure single-pass blind review plus direct main-session fix against the baseline eval; if recall regresses on complex diffs, a second round with prior-round context (per Anthropic's verification guide) is preferred over re-introducing static lenses.

## Risks

- **Quality regression on weaker session models:** if a user runs the main session on a non-frontier model, looser playbooks and inline editing could produce more missed edge cases than strict scaffolding. Mitigation: document that the unhobbled defaults target frontier session models, and keep deterministic verification (`verify-<app>`, test suites, blind review) as the safety net.
- **Over-delegation or under-delegation without hard mandates:** frontier models like Opus 5 and Fable 5.2 can over-spawn subagents when delegation is invited casually. Mitigation: state clear delegation criteria and cost awareness in `delegation`, and track subagent spawn counts in the Slice 01 eval.
- **Stale references across 83 skills and client configs:** removing six roles touches orchestration, building, investigation, planning, delivery, and principle skills. Mitigation: add an automated static grep/contract test in Slice 07 confirming zero dangling references to retired role names or `harness models role`.
- **Silent drift in T3 Code read-only isolation:** T3 Code lacks a read-only `runtimeMode`, so a `reader` launched via `delegate_task` can still technically modify files if it ignores instructions. Mitigation: preserve post-run `git status` verification in `delegation` and `review` until T3 Code supports read-only mode.

## Slices

Ordered by dependency and risk, following expand, migrate, contract:

1. [01 Eval baseline and unattended signals](../tickets/unhobble-model-routing/01-eval-baseline-and-unattended-signals.md) (blocked by: none): delivers the 10 to 15 task eval baseline and unattended friction logging plus elapsed-time signals (F7).
2. [02 Tier effort and model routing CLI](../tickets/unhobble-model-routing/02-tier-effort-and-model-routing-cli.md) (blocked by: none): adds per-tier effort settings, ordered fallback cascades, and `harness models route` with `--other-family` and `--exclude` while keeping legacy role commands working (F2 expand, F6).
3. [03 Generic reader and worker profiles](../tickets/unhobble-model-routing/03-generic-reader-and-worker-profiles.md) (blocked by: 02): renders and verifies generic `reader` and `worker` client agents with structural read-only guards across Claude Code, Codex, and OpenCode (F2 expand).
4. [04 Inline frontier editing and selective delegation](../tickets/unhobble-model-routing/04-inline-frontier-editing-and-selective-delegation.md) (blocked by: 01, 02, 03): removes mandatory implementation and small-search delegation, switching skills to inline frontier execution and `harness models route` (F1, F3).
5. [05 Single blind reviewer](../tickets/unhobble-model-routing/05-single-blind-reviewer.md) (blocked by: 01, 02, 03): unifies review lenses and proof/fix hops into one blind `reader` whose effort scales with review level and critical paths (F4, F6).
6. [06 Lightweight goal-driven playbooks](../tickets/unhobble-model-routing/06-lightweight-goal-driven-playbooks.md) (blocked by: 01, 04, 05): slims `jvillegasd-mode` playbooks to goals, verification surfaces, and load-bearing order (F5).
7. [07 Retire fixed roles and sync docs](../tickets/unhobble-model-routing/07-retire-fixed-roles-and-sync-docs.md) (blocked by: 03, 04, 05, 06): deletes legacy fixed roles, `harness models role`, obsolete generated agents, and syncs the glossary and human docs (F2 contract).
8. [08 Stealth setup and change-map improvements](../tickets/unhobble-model-routing/08-stealth-setup-and-changemap-improvements.md) (blocked by: none): adds `tracker`, `local`, and `stealth` modes through `harness setup` and `setup-harness` (storing stealth config in `<git-common-dir>/harness/harness.json`) and upgrades `harness change-map`, `tickets`, and `worktree retire` for polyglot and third-party repos.
