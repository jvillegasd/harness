# Command-line reference

This page covers `harness` command behavior that does not fit in `--help`. For the flags themselves, run `harness <command> --help`.

## Components

`harness install`, `harness update`, and `harness uninstall` accept the same component names. Name one or more to act on only those. Name none to act on the command's default.

| Component | What it covers | Kind |
| --- | --- | --- |
| `packages` | node, gh, and uv | Tool |
| `mcps` | Engram and agent-browser, and their registration in each client | Tool and managed config |
| `skills` | The skills, copied into each client | Managed config |
| `agents` | The `reader` and `worker` agents, rendered for each client | Managed config |
| `floor` | The floor, as each client's global instructions | Managed config |
| `settings` | Tracked client settings, compaction hooks, and command rules | Managed config |
| `aliases` | The yolo aliases and the line that loads them from your login shell's startup file | Managed config |

The two kinds:

- **A tool** is a program on your machine.
- **Managed config** is what the harness writes into a client. The harness records it in `~/.harness/state.json` so it can tell its own files from your edits.

To limit a run to some clients, add `--client claude`, `--client codex`, `--client opencode`, or `--client antigravity`. You can repeat the flag. Antigravity is detected via `agy` on `PATH` and receives `floor` (`~/.gemini/config/GEMINI.md`), `skills` (`~/.gemini/config/skills/`), and `mcps` (`~/.gemini/config/mcp_config.json`); `agents`, `settings`, and `aliases` target Claude Code, Codex, and OpenCode.

## Install and uninstall

```sh
harness install                          # every component, every client
harness install skills agents            # only these, in every installed client
harness install --client claude          # every component, Claude Code only
harness uninstall                        # all managed config; tools stay
harness uninstall mcps --client codex    # Codex's MCP registrations
harness uninstall --all                  # everything, then the harness binary
```

A choice of components or clients applies to that run only. A later `harness install` with no names installs everything again, including a client you removed with `harness uninstall --client`.

### How install treats tools

- **A tool on your `PATH` counts as installed**, however it got there. Install never reinstalls or upgrades it. Use `harness update` for upgrades.
- **A missing tool is installed** with Homebrew. Only then does install use the network. It records each tool it adds.
- **Without `--client`**, install configures every client that is installed.
- **Naming a client that is not installed** stops the run before it writes anything.
- **Installing `mcps` also reconciles `settings`**, because Engram's setup rewrites `settings.json` and `opencode.json`. The output says when this happens.

### How uninstall treats tools

- **With no names**, uninstall removes the managed config of every component and leaves every tool installed.
- **Naming `packages` or `mcps`, or passing `--all`**, also removes those components' tools. It removes only the tools the harness recorded installing, and uses the same method that installed them.
- **A tool you had before the harness stays**, and the summary names it.
- **A shared tool** (node, gh, uv, Engram, agent-browser) stays while any client still has harness config.
- **No uninstall deletes a tool's data** (`~/.engram`, `~/.agent-browser`, `~/.claude`, `~/.codex`, `~/.gemini`) or `~/.dotfiles-backups`.

### When the harness removes itself

`~/.harness`, which holds your `harness models` choices and your review level, is deleted only when nothing recorded remains: no client keeps a component, and no tool is recorded. With `--all`, uninstall then also deletes `~/.local/bin/harness`.

Two notes for older installs:

- Machines installed before tool records existed have none. Uninstall treats all their tools as present before the harness, so it keeps them.
- Records written under the old component names `policy` and `mcp` are read as `floor` and `mcps`.

### Delete backups

`harness uninstall --clear-backups` deletes the archives that installs left under `~/.dotfiles-backups/harness/`. It runs on its own, without other arguments, and the files cannot be recovered.

## Update installed tools

`harness update` upgrades tools in this order: packages, clients, MCPs, then locked skills. Name components to update only those. `clients` is a name only `harness update` takes, because the harness configures Claude Code, Codex, and OpenCode but does not install them.

| Component | Updates |
| --- | --- |
| `packages` | Node, `gh`, and `uv` |
| `clients` | Claude Code, Codex, and OpenCode |
| `mcps` | Engram, agent-browser, its browser runtime, and existing client registrations |
| `skills` | Locked upstream skill bodies and `skills-lock.json` |

The other components carry no tool, so `harness update` refuses them and points you to `harness install`. `--client` accepts `claude`, `codex`, or `opencode` (not `antigravity`) and limits `clients` and the `mcps` registrations to the named clients. `packages` and `skills` serve every client, so `--client` does not affect them.

### How the updater upgrades a tool

The updater first finds out which tools are installed and how. Then:

- It updates each tool through the source it came from, such as its Homebrew formula or cask or its vendor updater. It keeps the release channel you are on.
- It skips tools that are not installed.
- If it cannot tell how a tool was installed, it asks you to update that tool by hand.
- Copies of a client managed by Orca stay under Orca's control.
- Cask updates need Homebrew's `--no-quit` support.
- Codex installed through npm updates through the npm prefix that owns it, but only on a stable release. A prerelease or an unclear install needs a manual update.

### When an update fails

The updater keeps going after a failure. It skips any step that depends on the failed one, and at the end it exits with status 1 if anything failed. Skipped tools and manual updates do not count as failures. Completed updates are not rolled back.

The summary lists version changes, unchanged versions, commands that succeeded without a visible version change, skips, manual updates, and failures.

### Where you can run it

- `clients`, `packages`, and `mcps` work from any directory.
- `skills` needs a Harness checkout. A bare `harness update` outside a checkout skips skills.

### Updating skills safely

`harness update skills` and `harness skills update` both refuse to run if a locked skill body or `skills-lock.json` has any local changes: staged, unstaged, untracked, or ignored. Your other work stays untouched.

After an update, read the changed skill bodies and the lockfile, then run `harness install` to deploy them. The updater does not commit or publish anything. It does not install missing tools or update the harness itself.

## Models

`harness models` chooses which client, model, effort, and fallback clients serve each tier, and `harness models route` resolves what one launch at a tier runs on. The [README](../README.md#models) lists the tiers and the common commands.

```sh
harness models show                                    # every tier with the profiles installed at it
harness models tier preset codex                       # codex (or claude, antigravity, balanced) serves every tier you have not set
harness models tier set high --client codex            # one tier from another client
harness models tier set high --effort high             # the tier's default effort; --effort= restores it
harness models tier set high --fallback claude,antigravity  # the order of clients to fall back to; --fallback= restores it
harness models route high --json                       # the client, model, and effort a high-tier launch runs on
harness models route high --other-family claude --exclude codex  # another model family, skipping an exhausted client
harness models reset                                   # drop every tier setting
```

`route <tier>` starts at the tier's client, or the one `--client` names, and walks the tier's fallback cascade until a client can serve the tier. `--exclude` skips clients, such as one that is out of quota, and `--other-family <client>` skips clients whose model is in the same family as that client's, falling back to the same family with a note when no other one can run. `--effort` overrides the tier's effort for this launch; an effort the model does not take is dropped to the client default with a note. With no fallbacks set, the cascade is every other client that lists a model for the tier, in the order Claude, Antigravity, Codex, OpenCode, where OpenCode counts only when a model is named for the tier. The JSON carries `tier`, `client`, `model`, `effort`, `source`, `note`, and `fallbacks`. Agents route before every launch and never change your settings to get around a limit.

`harness models` stores a preset and tier bindings in `~/.harness/state.json` and resolves routes from them.

`show` prints `tier defaults` followed by a compact two-line footer for the installed `reader` and `worker` agents. `tier defaults` has one card per tier: what the tier is for, `runs on` with the model that serves it now, and one `with <preset>` line per other preset with the model that preset would serve it with. A Claude alias made for the tier follows its model as `or fable`, whether or not your plan includes it. When a client lists no model for the tier, the card shows what a launch falls back to: the next tier, served by that tier's own client, such as `codex › gpt-6.1-sol at high`. A model that cannot run, such as a pinned one the client no longer lists, is marked `not runnable`. A tier you set with `tier set` keeps its client under every preset. Each card also shows the tier's `effort` and its `fallbacks` in order. The two footer rows list `reader` and `worker` with their default tier, resolved `<client> › <model>`, and effort. `tier show` prints the cards alone.

`harness models` with no arguments, in a terminal, opens a picker. Its first screen offers each preset, with a preview of the models it runs each tier on, or `custom`. The custom screen lists every tier with what it runs on now, marks the ones you set with `set`, and queues each change as the `harness models` command it runs. A tier takes a client and then a model; on the client screen, `e` edits its effort and `f` its fallback order. A tier marked `set` also offers `reset`. Each change is checked when you pick it, so `save` writes everything queued. `esc` goes back one screen, and `q` quits without writing.

A tier you set with `tier set` is marked `set`; an unmarked tier comes from the preset. `--json` carries each tier's `effort`, `fallbacks`, `presets`, the model each preset serves it with and `tier` on a fallback, and `others`, the model a launch routed to each other client would get. The settings live on each machine, so two machines can show different results until you set them the same way on both.

## Setup

`harness setup` configures a repository's mode, tracker, and `criticalPaths`. The `setup-harness` skill runs it instead of hand-writing configuration.

```sh
harness setup                             # interactive in a terminal; non-interactively keeps current mode, or picks tracker on GitHub else local
harness setup --mode tracker              # commit docs/agents/harness.json with tracker "github"
harness setup --mode tracker --tracker linear  # commit docs/agents/harness.json with another tracker
harness setup --mode local                # commit docs/agents/harness.json with no tracker
harness setup --mode stealth              # store config in <git-common-dir>/harness/harness.json and exclude /docs/agents/
```

| Mode | Config path | Tracker publishing | Working-tree footprint |
| --- | --- | --- | --- |
| `tracker` | `docs/agents/harness.json` | Enabled for `github` (`harness tickets publish`) | Committed config file |
| `local` | `docs/agents/harness.json` | Refused; epics and slices stay local | Committed config file |
| `stealth` | `<git-common-dir>/harness/harness.json` | Refused; epics and slices stay local | None; `/docs/agents/` is added to `<git-common-dir>/info/exclude` and every linked worktree shares the config |

Existing JSON keys are preserved. `criticalPaths` keeps its entries and merges globs proposed from directories present in the repository (`auth`, `payments`, `migrations`, `infra`, `terraform`, `k8s`, `schemas`, `schema`, `security`, `secrets`). Every glob is validated before anything is written. When `docs/agents/harness.json` already exists on disk, it takes precedence over a stealth config and `harness setup --mode stealth` prints a note saying so.

## Change map

`harness change-map` sorts the files a branch changed into review tiers. The `change-map` skill and `build` run it, and the review level reads its tiers to decide whether a review starts.

```sh
harness change-map                  # changes since the merge base with origin/HEAD, or main
harness change-map --base HEAD~3    # changes since another ref
harness change-map --json           # one JSON object with mode, maxTier, per-file added/deleted line counts, and tier totals
```

It covers committed, staged, unstaged, deleted, and untracked files. It reads `criticalPaths` from `docs/agents/harness.json` when committed, otherwise from the stealth config in `<git-common-dir>/harness/harness.json`. Each line prints the tier, the path, and the reason. A file gets the tier of the first rule it matches, in this order:

| Rule | Tier |
| --- | --- |
| A glob in `criticalPaths` in the repository config | `critical` |
| A built-in critical path: `docs/agents/harness.json`, `skills-lock.json`, `.github/workflows/**`, `**/migrations/**`, `**/*.sql`, `**/Dockerfile`, `**/Dockerfile.*`, `**/docker-compose*.yml`, `**/*.prisma`, `**/.gitlab-ci.yml`, `**/helm/**`, `**/k8s/**`, `**/CODEOWNERS`, `**/auth/**`, `**/security/**`, or `**/*.tf` | `critical` |
| A file of a locked skill whose body does not match its lock hash | `structural` |
| A file of a locked skill whose body matches its lock hash | `mechanical` |
| A lockfile (`go.sum`, `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `Cargo.lock`, `poetry.lock`, `uv.lock`, `Gemfile.lock`, `composer.lock`) or a generated file (`*.pb.go`, `*_gen.go`, `*.gen.*`, `*_generated.*`) | `mechanical` |
| An agent instruction: `SKILL.md`, `AGENTS.md`, `CLAUDE.md`, or Markdown/text under `skills/`, `roles/`, `.claude/rules/`, or `.agents/` | `structural` |
| A file in a test directory (`test`, `tests`, `__tests__`, `testdata`), a test file (`*_test.go`, `*.test.*`, `*.spec.*`, `test_*.py`, `*_test.py`, `*_spec.rb`, `*Test.java`, `*Test.kt`, `*Tests.swift`), anything under `docs/`, or another Markdown or text file | `tests-docs` |
| Any other file | `structural` |

The command never assigns `behavioral`. The agent that reads the map raises a file's tier where the code warrants it, such as a `structural` file that changes observable behavior to `behavioral`, and never lowers one.

## Review commands

`harness review` sets how much review happens on its own, and posts a review's verdict on its PR. [How review works](review.md) explains the review itself.

### Set the review level

```sh
harness review level            # print the current level
harness review level high       # set it: off, medium (default), or high
harness review level --json     # machine-readable, used by agents
```

The level is stored in `~/.harness/state.json` and applies to every repository on this machine. Only you set it. Agents read it but never change it. `/land` uses the level in force when it runs, not the one in force when the PR was opened.

### Where a review's result lives

A review's result is one verdict comment on the PR, never a file on your machine. It opens with a hidden marker that `harness land check` and `harness pr status` read, then shows the verdict, the reviewed range, the level, and the notes: each confirmed or fixed finding with the run that proved it, plus coverage and how many findings each reviewer had dropped.

| Verdict | Meaning | Holds `/land merge`? |
| --- | --- | --- |
| `PASS` | Nothing left to report | No |
| `PASS+NOTES` | It may land; the notes say what you should still read | No |
| `FAIL` | A confirmed finding is unfixed, or part of the change went unreviewed | Yes, until a newer verdict replaces it or you accept it by name |

Only the newest verdict from someone with write access to the repository counts. A verdict from anyone else is listed as ignored. A review of work with no PR yet posts nothing; `open-pr` opens the PR first and then runs the review that posts it.

A run-as-user verdict is a second kind of comment with its own marker, posted with `--run` once an agent that did not write the change has driven it as a user would. It names the one commit that was driven and reads `PASS`, `PASS+NOTES`, or `FAIL` the same way. Neither kind counts as the other. When the repository carries a `verify-<app>` skill, `/land merge` holds a `critical` or `behavioral` PR until a run verdict covers its code, or until you accept landing without one by name. Without a `verify-<app>` skill, `harness land check` reports a note instead of a hold. Later edits to tests, docs, or files under the project's skill directories (`.claude/skills/`, `.agents/skills/`, `.cursor/skills/`, `.pi/skills/`) that are not critical keep the verdict, and `run.status` reads `tests-docs` or `skills`; any other edit makes it stale.

### Commands the review skills run

The review, `open-pr`, and `/land` skills call these instead of working the answers out by hand. You can run them to see what an agent saw:

```sh
harness review target 42                 # what a review of PR 42 reads: its base, commit, and key
harness review verdict 42 --result PASS --base <base> --sha <head> --level medium --dry-run   # the comment a review would post
harness review verdict 42 --run --result PASS --sha <head> --dry-run   # the comment a run-as-user check would post
harness review prune --dry-run           # review scratch of branches that exist nowhere (run git fetch --prune first)
```

| Command | What it answers or does |
| --- | --- |
| `target` | Resolves the current branch, a PR number or URL, another branch, or a `<base>..<sha>` range to the base, commit, and key a review reads. It fetches what it needs and creates no branch or tag. A PR from a fork is keyed `pr-<n>` |
| `verdict` | Posts a review's verdict on an open PR as one comment and prints it, or with `--run` a run-as-user verdict, which takes no `--base` or `--level`. It refuses a commit that is not the PR's current head, and a `PASS+NOTES` or `FAIL` without `--notes`. `--dry-run` prints it without posting |
| `worktree add`, `worktree retire` | Creates the one temporary worktree a review may use, outside your checkout with Git hooks off, and removes it later. Anything it holds is saved as a patch in the review directory before removal |
| `snapshot` | Saves uncommitted work under the named paths as one patch and prints its digest, so a review of work not yet committed reads exactly that content. It leaves your index and working tree as they were |
| `remove`, `prune` | Delete a review directory, the scratch a review run leaves in the Git directory (saved patches and the worktree record). `/land` removes a merged branch's directory; `prune` removes those of branches that exist nowhere. Both leave a directory alone while the review worktree it records still exists |

## Worktree commands

`harness worktree` lists a repository's linked worktrees and removes one without losing work. `/land`, review, and `build` use it to retire the worktrees they create, and `/cleanup` uses it to sweep the rest.

```sh
harness worktree audit                             # every linked worktree and whether it is safe to retire
harness worktree audit --forge                     # also each branch's PR, and the head to retire a merged one into
harness worktree retire ../my-task                 # remove the worktree and its landed branch
harness worktree retire ../my-task --keep-branch   # remove only the worktree
harness worktree retire --branch feat/x            # delete a landed branch that no worktree holds
```

`audit` removes nothing. It prints one line per worktree with a state:

| State | Meaning |
| --- | --- |
| `safe` | Clean, and its branch has landed |
| `dirty` | It holds uncommitted changes |
| `unlanded` | Its branch is not proven to be on the default branch |
| `loose` | It is detached at a commit no branch holds |
| `ignored` | Only ignored files stand in the way, and removal would delete them |
| `locked` | You locked it with `git worktree lock` |
| `missing` | Its directory is gone. `git worktree prune` clears it |

`retire` refuses, and changes nothing, in every state but `safe`. Each refusal names the flag that answers it: `--allow-ignored` once you have checked the ignored files are build output, `--save-patch <file>` to keep uncommitted work as a patch, or `--keep-branch` to leave the branch. In `stealth` mode, ignored harness artifacts under `docs/agents/` do not block retirement and need no `--allow-ignored`; any ignored path outside `docs/agents/` still holds the worktree. It never removes the main worktree.

A branch has landed when it is an ancestor of the default branch, or when merging it would change nothing, which is how a squash merge reads. If the default branch later rewrote the same lines, the branch reads as `unlanded` even though its PR merged. Pass `--into <ref>` to compare against another ref. `audit --forge` reads each branch's PR through `gh`: an open PR marks its row held, and for an `unlanded` branch whose PR merged it fetches that PR's head and prints it under `INTO`, so `retire --into <that head>` can prove the branch holds nothing the merged PR lacked. Otherwise neither command fetches, so run `git fetch --prune` first.

Run `harness worktree audit --help` and `harness worktree retire --help` for every flag.

## Land commands

`harness land check` answers whether a PR can land, and how. `/land` runs it and acts on the answer, so the rules live in the command and you can read the same verdict yourself. It reads GitHub through `gh`, fetches the PR's head and base, and changes nothing else.

```sh
harness land check                 # the PR of the branch checked out here
harness land check --merge 19 20   # can these merge? Printed in the order they would land
harness land check --merge --stack 23   # PR 23 and every open PR under it
```

It prints one JSON verdict per PR. The fields you will read most:

| Field | Meaning |
| --- | --- |
| `lane` | `open` (it can be merged), `merged` (clean up after it), or `stop` |
| `holds` | Every reason not to merge, including a PR of yours whose description has no change map (no `Tiers:` line counting all five tiers). Empty means the gates passed. For a merged PR, what the merge skipped |
| `mode` | `local` when this checkout is the PR's head, `fork` for a PR from another repository, otherwise `remote` |
| `mine` | Whether you wrote the PR. `/land` deletes the remote branch, and rebases a PR stacked on it, only when it is yours |
| `review` | Whether a review is required, the PR's latest verdict (its result, link, and reviewed commit), and whether it still covers the head |
| `run` | The same for the run-as-user verdict: whether one is required (a `behavioral` or `critical` change in a repository whose head carries a `verify-<app>` skill), the latest one, and whether it still covers the head |

Without `--merge`, an open PR reads as `stop`. Run `harness land check --help` for every field.

### Merge

`/land merge` merges through `harness land merge`, which writes to GitHub, so run it only when you mean to merge:

```sh
harness land merge 19 --head <sha> --body-file body.md   # squash-merge PR 19 at the head check printed
```

It runs the check again and refuses, changing nothing, when the PR is not on the open lane, its head moved, or a GitHub gate holds it (a conflict, a red or pending required check, a missing approval, an unresolved thread). It also refuses any other hold, such as a `FAIL` review verdict or a stale review, unless you pass `--accepted`. The squash commit takes the PR title as its subject and the file as its body, plus the description's `## Tradeoffs` section when the file has none. It never deletes the branch, and it succeeds only once GitHub reports the PR merged.

### After the merge

`/land` runs these once a PR has merged. Each one is safe to run again.

```sh
harness land sync                     # fetch and fast-forward the local default branch
harness land finish 19 20             # clean up after merged PRs 19 and 20
harness land repair 24 --landed 23    # move PR 24 onto the default branch after PR 23 was squash-merged
harness land repair 24 --push         # publish that move
```

- **`sync`** fast-forwards the default branch in the worktree that holds it, or moves the branch when none does. A default branch with commits `origin` lacks is reported and left alone.
- **`finish`** refuses an unmerged PR before it removes anything. For each merged PR it removes the review directory, deletes the remote branch only when the PR is yours, not from a fork, and not the base of another open PR, and retires the local branch and worktree once they are proven landed. This checkout goes last. It prints each action as done or kept, with the reason.
- **`repair`** fixes a PR that was stacked on one you squash-merged. With `--landed`, it rebases the dependent's own commits onto the default branch locally and refuses, changing nothing, when the PR is not yours, comes from a fork, holds a merge commit, or its own change would not survive intact. With `--push`, it publishes the result with a lease, so a push someone made in the meantime fails instead of being overwritten.

## PR commands

`harness pr` reports whether a PR is ready to merge and lets agents answer review threads. `open-pr` builds its readiness report from `pr status`, and `address-review` works through what it lists.

```sh
harness pr status                 # the PR of the branch checked out here
harness pr status 19 20           # these PRs, in landing order
harness pr status --stack 23      # PR 23 and every open PR under it
harness pr status --watch 19      # wait while required checks are pending
```

It prints a JSON verdict per PR with the same holds, review coverage, and run-as-user coverage as `harness land check --merge`, plus every unresolved review thread and its author's permission. It writes nothing to GitHub. The exit code names the first PR's first blocker, in the order to work on them:

| Exit code | First blocker |
| --- | --- |
| 0 | None, ready to merge |
| 3 | A merge conflict |
| 4 | An unresolved review thread |
| 5 | A failing required check |
| 6 | A pending required check, or mergeability GitHub is still computing |
| 7 | Any other hold, such as a draft, a missing change map, a missing approval, a review or run-as-user verdict that is not current, or a `FAIL` verdict |
| 8 | `--watch` timed out (default 30 minutes) |

`harness pr threads reply <pr> <thread id> --body-file <file>` posts a file's exact text as a reply, and `harness pr threads resolve <pr> <thread id>...` resolves threads. Both write to GitHub, so agents run them only under the authority they already have for that PR.

## Skill commands

Skills live in `skills/<group>/<name>/`, and clients call each one by its bare name. Every skill also has two links, `.agents/skills/<name>` and `.claude/skills/<name>`, which these commands keep correct.

```sh
harness skills new my-skill writing  # a guarded local skill with a starting body and both links
harness skills move my-skill design  # move a skill to another group, keeping its history
harness skills add <owner/repo> <name> <group>  # lock a third-party skill
harness skills update                           # update every locked skill from upstream
harness skills remove <name>                    # remove a locked skill and its lock entry
harness skills verify                           # recheck every locked body's hash, offline
```

`new` adds the invocation guard for each client, so no agent starts the skill on its own and its description stays out of every session's prompt. `skills verify` and `install` fail on a local skill without all three guards, except `open-pr` and `address-review`, which the model may start because the floor's delivery duties land on them. OpenCode honors the guard only from v2, where it hides the skill from the model but still loads it when the model names it. `move` uses `git mv` and keeps a locked skill's hash. Both `new` and `move` refuse a name that exists, an unknown group, or the group a skill is already in, and write nothing. A group is a directory under `skills/`, so to add a group, create its directory before you move a skill into it.

Locked skills come from other projects and change only through `add`, `update`, and `remove`. [Updating skills safely](#updating-skills-safely) covers what `update` refuses.

## Ticket commands

`epic` writes slice drafts to `docs/agents/tickets/<feature-slug>/`, one `<NN>-<slug>.md` file per ticket. These commands read them:

```sh
harness tickets check                      # validate every feature's drafts
harness tickets check my-feature           # one feature
harness tickets frontier my-feature        # which tickets are ready, done, and blocked
harness tickets frontier my-feature --done 1,2
harness tickets publish my-feature --dry-run
harness tickets publish my-feature
```

- **`check`** prints each problem as `path:line: message`: a missing or empty section, a reused number, a blocker that is not in the feature, or a cycle. A draft needs a title and five sections: What to build, Acceptance criteria, Seam, Blocked by, and Out of scope.
- **`frontier`** is how `build` picks the next tickets. A ticket is done when `--done` names it or its draft says `Status: done`, and ready once every ticket blocking it is done.
- **`publish`** creates GitHub issues, blockers first, with native dependency links. It records each issue in its draft as it goes, so a rerun after a failure creates no duplicates, and removes a draft once its issue reads back correctly. It reads the effective repository config (committed first, then stealth) and refuses, before any write, a repository in `local` or `stealth` mode or one whose tracker is not `github`. It writes to GitHub, so agents run it only when you ask to publish. `--dry-run` shows every issue and link and writes nothing.

## Hook commands

The client settings the harness installs call two commands that you rarely run yourself:

- **`harness statusline`** reads Claude Code's status payload as JSON on stdin and prints the status line. An empty payload prints `Claude` alone.
- **`harness resume`** prints what a client restores after it compacts a session: the branch, its head commit, and, for each task document under `docs/agents/tasks/` (every local one, and each committed one the branch changed), its path and its next-action section when present. `harness resume init` adds `docs/agents/tasks/` to the clone's `.git/info/exclude`, so task documents stay local. The compaction hooks in Claude Code, Codex, and OpenCode run it from the session's working directory. It prints nothing outside a Git checkout and without arguments, as the hooks call it, always exits 0, so it never blocks compaction.
