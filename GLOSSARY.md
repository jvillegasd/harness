# Harness

The shared installation of instructions, skills, MCP servers, and agent profiles that Claude Code, Codex, OpenCode, and Antigravity work under.

## Language

**jvillegasd-mode**:
The opt-in rigor a human turns on by invoking `/jvillegasd-mode`: the task is matched to a playbook and run to its steps. Only a human starts it.
_Avoid_: work mode, poteto mode, workflow

**Autopilot**:
jvillegasd-mode under the human's step-away grant and stated goal: the work runs without checkpoints or a time limit to verified, open pull requests, stacked for the human to land, and merges them itself only when the request says full. Without a goal from the human it does not start.
_Avoid_: yolo, unattended mode, full autonomy

**Playbook**:
An ordered list of steps for one kind of task. For multi-step or multi-slice work, jvillegasd-mode tracks every step in the session's todo list, where a step not taken stays visible with its reason; a single-slice task tracks only the steps it takes. Either jvillegasd-mode's own or an existing skill's steps, never a second copy of a skill's procedure.
_Avoid_: recipe, route, pipeline

**Entry point**:
A skill the human starts: `jvillegasd-mode` and the skills no other skill runs. Every other skill is a **helper** that a skill or playbook runs as a step; helpers stay callable by name too. Skill groups sort skills by purpose, not by who starts them.
_Avoid_: public skill, top-level skill

**Epic**:
One big ticket that records a change's settled behavior, acceptance criteria, test seams, decisions, and risks, cut into slices. It lives in `docs/agents/epics/` and outlives the build, whose task document points at it.
_Avoid_: spec, plan document

**Slice**:
One vertical ticket of an epic: a narrow path through every layer, finished as one pull request, with acceptance checks that are red on the base commit. Drafted under `docs/agents/tickets/<feature>/`.
_Avoid_: story, subtask, tracer-bullet ticket

**Human docs**:
The `README` files and the prose guides under `docs/`, written for people. The agent keeps them accurate when it changes what they describe, but never takes them as instructions. Decision records (`docs/adr/`), agent configuration (`docs/agents/`), and agent-read data such as a `verify-<app>/features/README.md` feature map are not human docs.
_Avoid_: documentation (unqualified), agent docs

**Floor**:
The short set of rules that hold on every turn in every repository, loaded into each client whether or not a skill runs: authority, preservation, secrets, untrusted text, working, and prose form.
_Avoid_: policy, global rules, conventions

**Component**:
A named part of the installation that install, update, and uninstall select by the same name: `packages`, `mcps`, `skills`, `agents`, `floor`, `settings`, or `aliases`.
_Avoid_: group, piece

**Tool**:
A program the installation puts on the machine: a client program, node, gh, uv, Engram, or agent-browser. A tool already on the machine before the harness installed it is never the harness's to remove.
_Avoid_: package (unqualified), binary, dependency

**Managed config**:
What the harness writes into a client and owns, as opposed to the user's own config: copied skill, agent, and floor files, merged settings and hooks, MCP registrations, and the alias block. A component is a tool, managed config, or both.
_Avoid_: managed copy, managed files, managed settings, harness config

**Tier**:
A kind of work a subagent's model is meant for: `heavy` (system design, architecture), `high` (defects, engineering, analysis, review), `standard` (scoped work with tests), or `fast` (classification, bulk reads, boilerplate). Each tier has a client and model, a default effort (`medium`, or `low` for `fast`), and a fallback cascade, set with `harness models tier`.
_Avoid_: model class, role tier, level

**Review level**:
How much independent review runs on its own and how deep it goes, set with `harness review level`: `off`, `medium` (default), or `high`. Both `medium` and `high` route their reviewer to the `high` model tier; the review level controls automatic triggers, whether effort is forced to `high`, and whether fixes get an optional recheck round.
_Avoid_: review tier, review mode

**Route**:
Resolving one launch at a tier to the client, model, and effort it runs on, with `harness models route <tier>`. An agent routes before every launch, and routes again with `--exclude` when a client is out of quota.
_Avoid_: resolve, role resolve, assignment

**Fallback cascade**:
A tier's ordered list of clients a route tries after the tier's own client: the order set with `tier set --fallback`, or by default every other client that lists a model for the tier.
_Avoid_: failover list, backup clients

**Profile**:
One of the two generic subagent definitions the harness installs in each client: `reader`, which only reads and searches, and `worker`, which runs commands and edits files inside its brief. A profile carries access limits, never task procedure; the brief or a skill carries the task.
_Avoid_: role, persona, specialist, review lens

**Repository mode**:
How a repository stores its harness configuration, set with `harness setup`: `tracker` (committed `docs/agents/harness.json` with an issue tracker), `local` (committed `docs/agents/harness.json` with no tracker), or `stealth` (config stored outside the working tree in `<git-common-dir>/harness/harness.json` and `/docs/agents/` excluded in `<git-common-dir>/info/exclude`).
_Avoid_: setup profile, tracker mode (when referring to all three)
