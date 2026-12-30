---
name: preserve-history
description: "Make every coding agent on your machines keep its session history for at least six months, so later audits have something to read."
argument-hint: "[machines or clients; none covers this machine]"
disable-model-invocation: true
metadata:
  source: "https://x.com/theo/status/2136193754206015597"
  opencode/autoinvoke: "false"
---

# Preserve history

Every coding agent on every machine keeps its session history for at least six months. History already deleted cannot be recovered, so run this before a skill that mines it, such as `/compute-wins` or `/tool-call-wins`.

Machines or clients: $ARGUMENTS. With none, this machine, plus the other machines the human names when you ask once.

## Steps

1. **Inventory.** On each machine, list the coding agents installed (Claude Code, Codex, OpenCode, Antigravity, and any other you find), where each stores sessions, and its oldest session. Done when every machine has a row per client, or is reported unreachable.
2. **Read the retention rule.** For each client at its installed version, find the retention setting and its default in the current documentation or source. An absent key means the default applies. Claude Code's `cleanupPeriodDays`, for one, defaults to 30 days. Look for size caps and for cleanup jobs outside the client too. Done when each row says how long history lives and cites where that rule is written.
3. **Set it.** Raise each retention shorter than 183 days to 365, and leave a longer one as it is. Read and change only the retention key, because these files can hold secrets. When a dotfiles repository or an installer owns the file, change it at that source, or the next install undoes the edit. Report a cleanup job outside the client with the change it needs, and change it only when the human agrees. A client with no retention limit needs no change. A client that deletes history and has no setting for it is reported, with a backup proposed.
4. **Verify.** Read the key back from the file the client loads, and check that the file still parses and that no higher-precedence settings file overrides it. A row is verified only when nothing found in step 2 still deletes history before 183 days. Done when every row is verified or reported open.

**Reply:** a table of machine, client, retention before, retention after, oldest session, and disk used, then what stayed open.
