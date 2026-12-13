# How review works

Review gives a change a second pair of eyes before it reaches you. Other agents read the change without hearing why the author wrote it that way, so they judge the code and not the explanation. Tests show what the code does. Review looks for what the tests and the author missed.

The key rule: **only problems a run proves reach you.** Reviewers can raise anything they suspect, but the agent must reproduce each problem with a test or a script before it counts. A finding nobody could prove is dropped, and the report tells you how many were dropped. The author never gets to dismiss a finding by arguing with it.

## Pick how much review you want

Your review level decides when a review starts on its own and how hard the reviewer works. `medium` is the default. Only you can change it:

```sh
harness review level high    # off, medium, or high
```

| Level | Starts on its own for | Who reviews | After fixes |
| --- | --- | --- | --- |
| `off` | Nothing | Nobody, unless you ask, in which case it runs at `medium` | |
| `medium` | Every PR (or `build` pull-request branch) beyond docs or tests, and local work that is `critical` or names a security, data-loss, compatibility, or concurrency risk | One blind reviewer routed to the `high` model tier at that tier's configured effort (default `medium`), raised to `high` effort when a reviewed file is `critical` or when a foreign target has no `Tiers:` line and its tier is unknown | The fix's passing test is the proof |
| `high` | Every PR or local change beyond docs, tests, and mechanical edits (`structural` or above) | One blind reviewer routed to the `high` model tier at `high` effort | One optional recheck of the fixes |

Three settings share the words `medium` and `high`:

- **Review level** (`harness review level`) controls when a review starts on its own, whether effort is forced to `high`, and whether a recheck runs after fixes.
- **Model tier** (`harness models route high`) chooses which client and model serve the reviewer. Both `medium` and `high` reviews route to the `high` model tier.
- **Reasoning effort** (`--effort`) controls how hard the model works. The `high` model tier defaults to `medium` effort unless you set another effort on that tier.

The kinds of change (`mechanical`, `tests-docs`, `structural`, `behavioral`, `critical`) are the five review tiers that `change-map` assigns to each changed file, from lowest to highest.

Asking for a review always runs one at your configured review level, or at `medium` when the level is `off`. The review level never upgrades from `medium` to `high` on its own: the verdict still records `medium` and no recheck round runs. Only the reviewer's effort rises to `high` when a reviewed file is `critical`, or when a foreign target has no `Tiers:` line and its tier is unknown. Under `/jvillegasd-mode`, every playbook that changes code calls review before it hands off, so you do not need to ask. The table decides whether it runs and how deep it goes.

```mermaid
stateDiagram-v2
  state "No review" as Skipped
  state "Medium: high tier, default effort" as Medium
  state "Medium (critical or unknown tier): high tier, high effort" as MediumCritical
  state "High: high tier, high effort + optional recheck" as High

  [*] --> Skipped: Level off, or change too small
  [*] --> Medium: Level medium (or asked while off), non-critical
  [*] --> MediumCritical: Level medium (or asked while off), critical file or unknown foreign tier
  [*] --> High: Level high
  Medium --> Reviewed
  MediumCritical --> Reviewed
  High --> Reviewed
  Skipped --> [*]
  Reviewed --> [*]
```

## Review something other than your branch

Ask for a review of a PR number or URL, another branch, or a commit range such as `abc123..def456`, and you don't need it checked out. The agent fetches it, gives the reviewers a temporary copy of it, and deletes that copy when the review ends. Such a review fixes nothing and pushes nothing, and you send the findings to the PR's branch with `/address-review`. When the target has an open PR, the review posts its verdict there like any other, with the confirmed findings and how each was proven: asking for the review is asking for the verdict. It never approves the PR or requests changes on it; that stays with you. A PR from a fork is reviewed without running any of its code, so only findings that need no run can be proven.

## Who reviews

One **blind reviewer** reads the change: the generic read-only `reader` agent, given one brief that asks every question at every level. It checks correctness, requirements (does the change do exactly what the ticket or spec asked, no more and no less), error handling, compatibility, project conventions, missing tests, and the risks the change touches: trust boundaries, data loss, failing dependencies, or concurrency. A higher level buys more effort and a recheck, never fewer questions. A change too large for one reviewer is split into slices, each read by its own reviewer with the same brief.

The reviewer runs on a different model family from your session, so it does not share the author's blind spots. The agent picks it with `harness models route high --other-family <your client>`, which walks the `high` tier's fallback cascade and tries the next client in the cascade when one is out of quota. At review level `high`, or when a reviewed file is `critical` (or a foreign target has an unknown tier), the agent adds `--effort high`. Otherwise the route returns the `high` tier's configured effort, which defaults to `medium`. When no other family can run, an interactive review is reported unverified with a `FAIL` verdict, and an autopilot review runs on the same family and marks itself `single-family` in its verdict. To change which clients, model, and default effort serve the `high` tier, run:

```sh
harness models tier set high --client codex --effort medium --fallback claude,antigravity
```

Setting `--effort high` on the `high` tier makes every `medium` review run at `high` effort too.

## What happens during a review

1. **Freeze the change.** The agent commits its work where the floor allows, and the reviewer reads that commit. When the work cannot be committed, `harness review snapshot` saves it as one binary patch with a sha256 digest, and the review stops after Verify without posting a verdict. Nothing is edited until the reviewer has reported.
2. **Hunt.** The reviewer gets the requirements, copied word for word, and the diff. They read the project's standards and principles themselves. They never see the conversation or the author's reasoning.
3. **Prove each finding.** The agent tries to reproduce every problem itself with a small test or script. Two instructions that contradict each other are proven by quoting both. Everything else is dropped and counted.
4. **Fix and check.** Each confirmed problem is fixed together with a test that failed before the fix and passes after it. For contradictory instructions, the fix rewords them so they agree. At `high`, a fresh reviewer may read the fixes to make sure they solve the root cause and break nothing else.

There is only ever one round of fixes. If a fix does not hold, the agent brings it to you instead of looping.

## What happens to a finding

```mermaid
stateDiagram-v2
  state "Reported" as Reported
  state "Confirmed" as Confirmed
  state "Dropped" as Dropped
  state "Fixed" as Fixed
  state "Fix rechecked" as Rechecked
  state "Needs your decision" as Decision
  state "Noted only" as Advisory

  [*] --> Reported
  Reported --> Advisory: Style nit, or an older problem
  Reported --> Confirmed: A test reproduces it, or two rules conflict
  Reported --> Dropped: Nothing proved it
  Confirmed --> Fixed: Local branch, fix passes its test
  Confirmed --> Decision: Foreign review, or fix outside scope
  Fixed --> [*]: Medium, the test is the proof
  Fixed --> Rechecked: High, a reviewer checks the fix
  Rechecked --> Decision: The recheck finds a real problem
  Rechecked --> [*]
  Dropped --> [*]
  Advisory --> [*]
  Decision --> [*]
```

### Why unproven findings are dropped

Dropping unproven findings means some real bugs slip through. In exchange, every finding you read has been run, so you can trust the report.

## What you get at the end

- The level used, and the client, model, and effort each reviewer ran on, including whether it had to run on your session's own model family.
- The exact commit that was reviewed, and which principles shaped review decisions, with the specific choice each changed.
- The proven findings, worst first, each marked confirmed or fixed.
- How many findings were dropped, and why.
- Anything the review could not cover, such as a reviewer that failed or a part of the change too large to fit.

## Where results live

The result is one verdict comment on the PR, posted with `harness review verdict`, and nothing is kept on your machine. Like a verifier's verdict, it reads `PASS`, `PASS+NOTES` (it may land, and the notes say what to read), or `FAIL` (a proven problem is unfixed, or part of the change went unreviewed). Below the verdict come the reviewed range, the level, the proven findings with how each was proven, and how many findings were dropped. A review of work that has no PR yet posts nothing; `open-pr` opens the PR first, then runs the review that posts it.

`/land` and the readiness report read the newest verdict from someone with write access to the repository, and ignore any other. They compare the commit it read with the PR's head file by file, so a rebase that changes no file's patch keeps it. When only test or documentation files changed after the verdict, a required review becomes a hold, unlike a run-as-user verdict, which those edits keep. A run-as-user verdict also survives edits limited to the project's skill directories (`.claude/skills/`, `.agents/skills/`, `.cursor/skills/`, `.pi/skills/`), such as a formal model or its mutations, when none of those files is critical, because they leave the driven app as it was; the review still goes stale on them. `/land` clears that hold once you read those hunks and they change no shipped behavior, with no new review. When a skill calls for a review and the PR already has a current `PASS` or `PASS+NOTES` verdict at that level or deeper, the agent reports it and does not run a second one. In an interactive session, the agent does not silently reuse a `single-family` autopilot verdict; it runs a cross-family review or reports the reuse as `single-family`. A review you ask for by name always runs.

At `medium` and `high`:

- The PR's readiness report says whether a verdict covers its latest commit.
- `/land merge` refuses to merge a PR beyond docs or tests until one does. A GitHub approval does not count as a review, for anyone's PR.
- A `FAIL` verdict holds `/land merge` at any level until a newer verdict replaces it, or until you accept it by name.
- `/land` after your own merge tells you when no verdict covered it.

A review reads the change. Running it as a user is a separate check with its own verdict comment, which `/land merge` also requires for a `critical` or `behavioral` change when the repository has a `verify-<app>` skill. Without a `verify-<app>` skill, `harness land check` reports a note instead of a hold. [The workflow guide](workflow.md) covers it.

Review pushes the reviewed head when delivery applies, but never merges.

## Limits

- **Coverage gaps are reported, not hidden.** Whatever a review could not cover is reported as unreviewed.
- **A verdict covers only the change it read.** New commits that change a file's patch need the affected parts rechecked.
- **This page explains, it does not prove.** The [review skill](../skills/delivery/review/SKILL.md) is the exact procedure agents follow. The diagrams here describe it, but they do not prove how agents behave in practice.
