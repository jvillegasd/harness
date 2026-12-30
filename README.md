<div align="center">

# Harness AI

**One shared setup for four coding agents: Claude Code, Codex, OpenCode, and Antigravity.**

[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Go Reference](https://pkg.go.dev/badge/github.com/jvillegasd/harness.svg)](https://pkg.go.dev/github.com/jvillegasd/harness)
[![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux-lightgrey)](#quick-start)
[![Last commit](https://img.shields.io/github/last-commit/jvillegasd/harness)](https://github.com/jvillegasd/harness/commits/main)

[![Claude Code](https://img.shields.io/badge/Claude%20Code-supported-D97757)](https://www.anthropic.com/claude-code)
[![Codex](https://img.shields.io/badge/Codex-supported-412991)](https://github.com/openai/codex)
[![OpenCode](https://img.shields.io/badge/OpenCode-supported-1F2937)](https://opencode.ai)
[![Antigravity](https://img.shields.io/badge/Antigravity-supported-4285F4)](https://antigravity.google)

[Quick start](#quick-start) · [Workflow guide](docs/workflow.md) · [Review](docs/review.md) · [CLI reference](docs/cli.md) · [Contributing](#contribute-to-the-harness)

</div>

---

The harness installs the same rules, skills, and MCP servers into all four clients, and adds subagent profiles, tracked settings, and compaction hooks in Claude Code, Codex, and OpenCode, so every agent works the same way on your machine.

## Highlights

- **One install, four clients.** `harness install` provisions the floor rules, skills, and MCP servers for Claude Code, Codex, OpenCode, and Antigravity, plus subagent profiles, tracked settings, and compaction hooks for Claude Code, Codex, and OpenCode, and never overwrites a file you edited.
- **You stay in control.** Agents work on their own task branches. Finished work on an agent's own task branch is pushed and opened as a ready pull request unless you say to keep it local. Merges, discards, deploys, new tickets, and messages to people wait for you.
- **Proven review.** Independent reviewers hunt for defects without the author's reasoning, only problems a run proves are reported, and each review posts one `PASS`, `PASS+NOTES`, or `FAIL` verdict on its pull request.
- **Guarded landing.** `/land` merges only on your request and only when the checks, the review verdict, the run-as-user verdict, and the forge gates allow it, then cleans up branches and worktrees without losing work.
- **Deterministic steps.** Repeatable workflow steps are `harness` commands with tests, not prose an agent has to interpret.

## Contents

- [How it feels](#how-it-feels)
- [Quick start](#quick-start)
- [Ask for what you need](#ask-for-what-you-need)
- [What the agent does on its own, and what waits for you](#what-the-agent-does-on-its-own-and-what-waits-for-you)
- [Review](#review)
- [jvillegasd-mode](#jvillegasd-mode)
- [Models](#models)
- [Shell aliases](#shell-aliases)
- [Other things the installer sets up](#other-things-the-installer-sets-up)
- [Install only part of it](#install-only-part-of-it)
- [Keep tools up to date](#keep-tools-up-to-date)
- [Uninstall](#uninstall)
- [Manage skills](#manage-skills)
- [Commands the skills run](#commands-the-skills-run)
- [Contribute to the harness](#contribute-to-the-harness)
- [Guides](#guides)
- [Acknowledgments](#acknowledgments)

## How it feels

You keep working the way you already do. Ask the agent for something in plain words, and it reads the code, makes the change on a task branch, runs the checks, and tells you what it did. Skills help with specific jobs, but you never have to run them in any order. When you want a stricter, step-by-step run, start the task with `/jvillegasd-mode`.

## Quick start

You need macOS or Linux, zsh or bash, Homebrew, Go 1.26 or newer, and at least one of Claude Code, Codex, OpenCode, or Antigravity installed. The harness sets up whichever of them it finds.

1. From this checkout, run the installer:

   ```sh
   go run ./cmd/harness install
   ```

2. Sign in to each client (Claude Code, Codex, OpenCode, Antigravity) yourself. The installer does not log in for you.
3. Open a client in any repository and ask for what you need.

The installer adds any missing packages and MCP servers, copies the rules, skills, and subagent profiles into each client, sets up the Engram memory server and agent-browser, and adds a few shell aliases. A tool you already have on your `PATH` is left exactly as it is.

After the first install, the `harness` command lives at `~/.local/bin/harness`. The [installation guide](docs/installation.md) explains what happens to files that are already there.

## Ask for what you need

A plain request works the way it always does. For the harness's procedures (planning, building, review, delivery), start the mode; every skill also stays callable by name.

| You want to | Ask for |
| --- | --- |
| Run a task step by step, with every step visible | `/jvillegasd-mode <task>` |
| Leave a task running while you step away | `/jvillegasd-mode autopilot, I'm stepping away: <goal>` |
| Let the agent land its own verified PRs too | add `full`: `/jvillegasd-mode autopilot full: <goal>` |
| Think an unclear idea through, recording ADRs and glossary terms | `/grill-with-docs` |
| Turn a settled plan into an epic with sliced tickets | `/jvillegasd-mode plan <idea>` |
| Build one ticket, or an epic's slices | `/jvillegasd-mode build <ticket or epic>` |
| Build a whole app or several features toward one goal | `/jvillegasd-mode build an app that does X, Y, and Z` |
| Get a review of your changes | `/jvillegasd-mode review` |
| Publish the work as a pull request | `/jvillegasd-mode open a PR` |
| Clean up after you merge a PR | `/land`, or `/land merge` to have the agent merge for you; name PRs (`/land merge 19 20`, `/land merge stack 23`) to land ones not checked out here |
| Clear out old worktrees, branches, task documents, and session Docker leftovers | `/cleanup` |

The [workflow guide](docs/workflow.md) lists every skill and when to reach for it.

## What the agent does on its own, and what waits for you

- **Finished work becomes a pull request.** The agent edits and commits on its own task branch, then pushes it and opens a ready PR once its checks pass. Say "keep it local" to stop before the push. The agent also updates the task's own ticket; new tickets and messages to people still wait for you.
- **You merge.** Every pull request ends with a readiness report. You read it and merge. The agent merges only when you run `/land merge` or explicitly mark a `/jvillegasd-mode` run full, which lands only its own verified pull requests through `land`'s steps.
- **Nothing is thrown away without your say.** The agent discards work only when you name it. If the scope is unclear, it asks.
- **It stops and asks** when it needs a decision only you can make, or when a required check cannot run.

This diagram shows the full path from a request to a merged change:

```mermaid
stateDiagram-v2
    direction TB
    state "Local changes" as Local
    state "Ready locally" as LocalReady
    state "Preparing PR" as Preparing
    state "PR open" as PR
    state "Ready to merge" as MergeReady
    state "Needs your input" as Waiting

    [*] --> Local: You ask for work
    Local --> Local: A check fails, agent fixes it
    Local --> LocalReady: Work done, checks pass
    LocalReady --> Preparing: Agent opens a PR, unless you said keep it local
    Preparing --> PR: Checks pass, PR opens
    PR --> PR: Agent fixes checks or feedback
    PR --> MergeReady: Checks pass and the review posts its verdict
    MergeReady --> PR: New changes need checks
    MergeReady --> Merged: You merge, or run /land merge
    Merged --> [*]: You run /land to clean up

    Local --> Waiting: Agent is blocked
    Preparing --> Waiting: Agent is blocked
    PR --> Waiting: Agent is blocked
    Waiting --> Local: You unblock it
    Waiting --> Preparing: You unblock it
    Waiting --> PR: You unblock it
```

**"Ready locally" is a finished result only when you asked to keep the work local.** Otherwise the agent goes on to open the pull request. When work is waiting on you, it picks up again at the stage that was blocked. The [workflow guide](docs/workflow.md#local-work-and-delivery) describes each stage.

## Review

Before work reaches you, other agents can review it without hearing the author's reasoning, so they judge the code and not the explanation. Only problems that a test or script actually proved reach you. Everything else is dropped and counted.

You choose how much review happens on its own:

```sh
harness review level medium    # off, medium (the default), or high
```

- **`off`:** no automatic review. Asking for a review runs it at `medium`.
- **`medium`:** one blind reviewer on another model family, routed to the `high` model tier at its configured effort (default `medium`, raised to `high` effort when a file is `critical` or a foreign target's tier is unknown), for every PR beyond docs or tests and for local changes that are `critical` or carry a concrete risk.
- **`high`:** the same reviewer at `high` effort for every PR or local change at `structural` or above, with an optional recheck of the fixes.

Asking for a review always runs one at your level. [How review works](docs/review.md) walks through a review from start to finish, and each review posts its verdict as one comment on the pull request. The [`harness review` commands](docs/cli.md#review-commands) describe that comment.

## jvillegasd-mode

`/jvillegasd-mode <task>` makes the agent follow a fixed playbook instead of choosing skills on its own. The agent picks the playbook that fits (bug fix, feature, investigation, refactor, perf issue, hillclimb, eval, forensics, design, build something new, fix an existing app, build for mobile, you-got-this for large or unmatched work, or the steps of an existing skill such as `epic`, `build`, or `writing-for-agents`). For multi-step or multi-slice work it tracks every step in its todo list, leaving any omitted step as `skip: <reason>` so you can see what was left out and why; a single-slice task tracks only the steps it takes.

Every UI playbook and UI trigger reads `DESIGN.md` when the repository has one and applies `emil-design-eng` as the craft baseline. All but `fix an existing app`, which covers only motion and layout shift, also apply `deslop-ui` against AI slop, and on web targets check `modern-web-guidance` for standard web primitives before adding libraries. In `build something new`, new views cover loading, empty, and error states alongside `break-ui`, and on web targets layout-shift work uses `fix-layout-shift`.

Every change jvillegasd-mode makes ends with a change summary (`change-map`), which is never skipped, and a review at your level. In chat, when the highest tier in the change map is `tests-docs` or `mechanical`, the agent prints the `Tiers:` line and merge danger instead of a full walkthrough. A plan request writes an epic with sliced tickets and builds it, unless you asked only for the plan. Where a skill would ask you something, the agent picks the simplest safe option and lists it first in its reply. Merging still goes through you or `/land`.

jvillegasd-mode lasts for the whole conversation. Say "new task" to start another playbook, or "stop jvillegasd-mode" to end it. Only you can start it.

### Autopilot

Add "autopilot" or "I'm stepping away", plus a goal:

```text
/jvillegasd-mode autopilot: make the export job finish under a minute
```

The agent writes down a pass or fail definition of done (or proposes one), then works without checking in until the goal is met, the goal is ruled out, or every approach has hit a dead end. There is no time limit beyond any budget you state; when given a time budget or spanning long phases, the agent tracks elapsed time and paces parallel fan-out against the budget without loosening the definition of done. Say stop to end it.

On autopilot the agent **may** commit, push, and open pull requests, including separate PRs for product problems it finds along the way. Broken skills, missing tools, and environment defects are logged as friction in `<git-common-dir>/harness/friction.jsonl` and reported in the reply rather than turned into mid-task side PRs. It leaves the PRs stacked for you to land, and merges them itself only when you say **full** (`/jvillegasd-mode autopilot full: <goal>`). It **never** writes to the issue tracker or messages anyone. When it hits a decision only you could make, it takes the simplest safe option and lists it at the top of its report, with what to tell it if you want something else. Without a goal, autopilot does not start.

## Models

Every subagent the agent launches runs at a tier, the kind of work its model is meant for. You choose which client and model serve each tier, its default effort, and the fallback cascade of clients it moves to when one cannot serve it. Before each launch the agent asks `harness models route <tier>` for the client, model, and effort to use.

| Tier | Work | Claude | Codex | Antigravity |
| --- | --- | --- | --- | --- |
| `heavy` | System design, architecture | Opus (default) | newest `-astra` | newest `-neon` |
| `high` | Defects, engineering, analysis (and design when no heavy model is listed) | Opus | newest `-sol` | newest `-neon` |
| `standard` | Scoped work with tests | Sonnet | newest `-terra` | newest `-carbon` |
| `fast` | Classification, gathering data in volume, boilerplate | Haiku | newest `-luna` | newest `-hydrogen` |

```sh
harness models                                        # pick interactively
harness models show                                   # see each tier and the profiles installed at it

# Tiers: which client and model serve each kind of work
harness models tier preset claude                     # balanced (default), claude, codex, or antigravity serves the tiers
harness models tier set high --client codex           # serve a tier from another client
harness models tier set heavy --client claude --model fable  # run a tier on another model
harness models tier set high --effort high --fallback codex,antigravity  # a tier's default effort and fallback order
harness models tier reset                             # back to the balanced preset

# Routing: what a launch at a tier runs on
harness models route high --json                      # the client, model, and effort for a high-tier launch
harness models route high --other-family claude       # the same, on another model family than Claude
harness models route high --exclude codex             # skip a client that is out of quota
```

On Claude, the recommended models for `heavy` are Fable and Opus. It defaults to Opus because Fable is not on every plan; when yours includes Fable, map heavy to it with the `tier set heavy` line above. OpenCode has no tier names, so it serves a tier only with a model you name: `harness models tier set fast --client opencode --model <provider/model>`. `harness models show` and `harness models tier show` draw a card per tier with the model that serves it now and the model each other preset would serve it with, so you can see what `tier preset` changes before you run it. The harness installs two generic agent profiles in Claude Code, Codex, and OpenCode: `reader`, which only reads and searches, and `worker`, which may run commands and edit files inside its brief. They carry the models of the `fast` and `standard` tiers. Each command that saves a choice, and the picker, applies it to the agents of every client that already has them, so the clients pick it up without a reinstall; `harness install agents` renders them for a client that has none yet. A launch routed to the client you are in runs as a normal subagent when its model matches the installed profile. A launch routed to another client, model, or effort runs through T3 Code. The [delegation guide](docs/subagents.md) explains the profiles and routing.

## Shell aliases

| Alias | Starts |
| --- | --- |
| `ccyolo` | Claude Code with permission checks turned off |
| `cxyolo` | Codex with approvals and the sandbox turned off |
| `ocyolo` | OpenCode v1 with edit, shell, and web access allowed. v2 ignores the override |

These aliases give the agent broad access to your machine. Use them with care.

The installer loads them from your login shell's startup file:

- **zsh:** `~/.zshrc`
- **bash on Linux:** `~/.bashrc`
- **bash on macOS:** the first of `~/.bash_profile`, `~/.bash_login`, or `~/.profile` that exists, or a new `~/.bash_profile`. A macOS bash login shell reads only the first one it finds.
- **Any other shell, such as fish:** no line is added, and the installer prints a warning that names `~/.harness/aliases.sh` so you can load it yourself.

Uninstall removes the line only from files that carry the harness marker.

## Other things the installer sets up

- **A status line for Claude Code.** Codex keeps its own footer.
- **A light skill listing.** Every local skill except `open-pr` and `address-review` is guarded: you still run it as `/name`, and a skill or playbook that names it reads its `SKILL.md`, but its description stays out of the model's prompt. In Claude Code, the installer also sets `skillOverrides` for the locked third-party skills: `caveman-commit`, `codebase-design`, `domain-modeling`, and `grilling` are listed by name only, because the floor or other skills call them, and the rest are `user-invocable-only`. A value you already set for a skill is kept, and uninstall removes only the entries that still hold the harness's value. Codex and OpenCode still list the locked third-party skills.
- **A compaction hook in Claude Code, Codex, and OpenCode.** When a long session is compacted, the hook runs `harness resume`, so the agent gets back the branch, its latest commit, and the next step from the task document. Codex runs the hook only after you trust it once in its `/hooks` screen.
- **Tracked client settings.** These are reapplied on every install, so some preferences you changed inside a client can be overwritten.

## Install only part of it

Name the components or clients you want:

```sh
harness install skills agents       # only these components
harness install --client claude     # only Claude Code
```

The components are `packages`, `mcps`, `skills`, `agents`, `floor`, `settings`, and `aliases`. `harness update` and `harness uninstall` accept the same names. The [command-line reference](docs/cli.md#components) explains each one.

Editing this repository does not change installed clients. Run an install to apply your edits.

## Keep tools up to date

`harness install` never upgrades a tool you already have. To upgrade, ask for it:

```sh
harness update                         # everything below, in this order
harness update packages                # Node, gh, uv
harness update clients                 # Claude Code, Codex, OpenCode
harness update mcps                    # Engram, agent-browser, and their registrations
harness update skills                  # locked upstream skills and the lockfile
harness update clients --client codex  # Codex only
```

The updater uses each tool's own release channel. If it cannot tell how a tool was installed, it tells you to update that tool by hand. The [command-line reference](docs/cli.md#update-installed-tools) covers the details and what happens when an update fails.

## Uninstall

```sh
harness uninstall          # remove the managed config; your tools stay
harness uninstall --all    # also remove the tools the harness installed, then the harness itself
```

Uninstall asks before it removes anything. It keeps any copy you edited, removes only tools it recorded installing, and never deletes a tool's data.

Two options delete things for good:

- `harness install --no-backup` deletes files in the way instead of archiving them.
- `harness uninstall --clear-backups` deletes the archives.

## Manage skills

Skills live in `skills/<group>/<name>/`, grouped by purpose: `orchestration`, `investigation`, `planning`, `building`, `delivery`, `assurance`, `design`, `writing`, `principles`, and `theo` (word-for-word copies of [prompts Theo Browne published](https://x.com/theo/status/2136193752117252340)). The group only organizes this repository. Clients call a skill by its name alone.

Create or move a skill of your own with these commands, which also write the links each client reads:

```sh
harness skills new <name> <group>   # guarded: callable only by name
harness skills move <name> <group>
```

Skills taken from other projects are locked: `skills-lock.json` records a hash of each one, and you change them only through these commands, never by editing them.

```sh
harness skills add <owner/repo> <name> <group>
harness skills update
harness skills remove <name>
harness skills verify
```

Read the upstream changes before you commit them. An install does not update locked skills. The [command-line reference](docs/cli.md#skill-commands) covers each command.

The `modern-web-guidance` skill includes unmodified guides from GoogleChrome and the Modern Web Guidance contributors under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The upstream project lists its additional credits. [Modern Web Guidance](https://github.com/GoogleChrome/modern-web-guidance#license)

## Commands the skills run

Many skill steps are `harness` commands rather than written instructions, so they behave the same every time. You can run them yourself to see what an agent saw:

| Command | What it does | Run by |
| --- | --- | --- |
| `harness setup` | Configure a repository in `tracker`, `local`, or `stealth` mode and propose `criticalPaths` | `setup-harness` |
| `harness change-map` | Sort a branch's changed files into review tiers | `change-map`, `build` |
| `harness pr status`, `threads` | Whether a PR is ready to merge and its first blocker, then replies to and resolves its review threads | `open-pr`, `address-review` |
| `harness land check`, `merge`, `sync`, `finish`, `repair` | Whether a PR can land, the merge itself, then the cleanup after it | `/land` |
| `harness review target`, `verdict` | What a review reads, and the one verdict comment a review posts on its PR | `review`, `open-pr` |
| `harness worktree audit`, `retire` | List worktrees and remove one without losing work | `/land`, `/cleanup`, `build` |
| `harness tickets check`, `frontier`, `publish` | Validate slice drafts, pick the ready ones, and publish them to GitHub | `epic`, `build` |

The [command-line reference](docs/cli.md) explains each one. `harness <command> --help` lists the flags.

## Contribute to the harness

| Path | What it holds |
| --- | --- |
| `FLOOR.md` | The rules every client follows on every turn |
| `GLOSSARY.md` | The harness's terms |
| `cmd/harness/`, `internal/` | The `harness` command and its code |
| `skills/` | The skills, grouped by purpose |
| `clients/`, `roles/` | Client settings and the `reader` and `worker` profile definitions |
| `evals/` | Baseline eval manifest and comparator for measuring harness changes |
| `docs/agents/` | Tracker settings, epics (`epics/`), task documents (`tasks/`), and ticket drafts (`tickets/`) |

Run every check before you hand off a change:

```sh
go vet ./...
test -z "$(gofmt -l .)"
go test ./...
go build ./...
git diff --check
git diff --cached --check
```

The tests check the code's behavior, not whether an agent follows the written rules.

## Guides

These pages are written for people. Agents keep them accurate but never take instructions from them. What agents follow lives in `FLOOR.md`, the skills, and each repository's `AGENTS.md`.

| Guide | Read it to |
| --- | --- |
| [Working with the harness](docs/workflow.md) | Pick a skill, understand jvillegasd-mode, and follow work from request to merge |
| [How review works](docs/review.md) | See what reviewers do and which findings reach you |
| [Delegation](docs/subagents.md) | Learn the subagent profiles, model routing, and their limits |
| [Installation and your files](docs/installation.md) | See how install and uninstall treat files already on your machine |
| [Command-line reference](docs/cli.md) | Look up `harness` command behavior beyond `--help` |

## Acknowledgments

This harness takes inspiration from these projects:

- [Matt Pocock's skills](https://github.com/mattpocock/skills), the source of several locked skills, among them `tdd`, `diagnosing-bugs`, `grill-with-docs`, `domain-modeling`, and `wait-what`, and of the local `teach` (MIT, Copyright (c) 2026 Matt Pocock).
- [Emil Kowalski's skills](https://github.com/emilkowalski/skills), the source of the locked animation, UI craft, and `write-swift` skills and of the workflows behind the build something new, fix an existing app, and build for mobile playbooks (MIT, Copyright (c) 2026 Emil Kowalski).
- [gwevans's skills](https://github.com/gwevans/skills), the source of the locked `deslop-ui` (MIT, Copyright (c) 2026 Grant Evans).
- [Gentle AI](https://github.com/Gentleman-Programming/gentle-ai), which configures several coding agents from one setup, as this installer does.
- [pstack](https://github.com/backnotprop/pstack), the source of the principle skills, the verification skills, and the locked `why`, `correct`, `statechart`, `unslop`, and `technical-writing`, of the local `no-comments` and `no-prose` (MIT, Copyright (c) 2026 Lauren Tan), and the model for jvillegasd-mode's playbooks and autopilot.
