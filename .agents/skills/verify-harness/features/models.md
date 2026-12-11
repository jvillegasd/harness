# Route tier models

`harness models` assigns each tier a client, model, default effort, and fallback cascade, and `harness models route` prints the client, model, effort, and fallbacks a delegated launch runs on.

## Sub-features

- `route` resolves a tier's runnable client, model, effort, and fallbacks as JSON, honoring `--effort`, `--other-family`, and `--exclude`.
- `tier-set` sets a tier's client, effort, or fallback cascade, and `tier-reset` drops the setting.
- `tier-preset` switches which client serves each tier.
- `role-retired` refuses `harness models role ...` and points callers to `tier` and `route`.

## How to get to it (user POV)

- Run `harness models route high --json`.
- Run `harness models tier set high --effort high`, then `harness models tier reset high`.
- Run `harness models tier preset claude`.
- Run `harness models role resolve executor --json` and observe the retirement error.

## Driving it with verify-harness

Preconditions:

- Fresh sandbox. The scratch `HOME` has no models file, so every answer starts from the defaults.

- **Default.** Run `H models route high --json`. Exit code `0`, and the JSON has `tier`, `client`, `model`, `effort`, `source`, `note`, and `fallbacks` fields with a non-empty `client` and `model`.
- **Override.** Run `H models tier set high --effort high`, then `H models route high --json`. `effort` is `high`.
- **Reset.** Run `H models tier reset high`, then `H models route high --json`. The JSON matches the default step.
- **Preset.** Run `H models tier preset claude`, then `H models route standard --json`. `client` is `claude`.
- **Cross-family.** Run `H models route high --other-family claude --json`. Exit code `0`; if another client is runnable, `client` is not `claude`, otherwise `note` explains the same-family fallback.
- **Retired role command.** Run `H models role resolve executor --json`. Exit code is non-zero and stderr names `tier` and `route`.
- **Isolation.** `ls "$SANDBOX/home/.harness"` shows the models file the commands wrote. Every command ran through `H`, whose `HOME` is the sandbox's, so nothing else needs checking; never read or list the real `~/.harness`.
- **Proof.** Save every route JSON and stderr check, in order, to `$EVIDENCE/models/`.

## Gotchas

- Which model a tier picks depends on the client CLIs on `PATH` (`codex debug models`, for example), so `model` may differ between machines. Assert on fields and on changes between steps, not on a fixed model name.
- A tier this machine cannot serve prints a warning and keeps the client default. That is a real result, not a failure of the recipe.
