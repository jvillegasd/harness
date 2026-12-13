package land

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"

	"github.com/jvillegasd/harness/internal/cli"
	"github.com/jvillegasd/harness/internal/ui"
)

const usage = `Usage: harness land <command> [arguments]

Commands:
  check   Report whether pull requests can land, and how
  merge   Squash-merge one open pull request at the head a check read
  sync    Fetch from origin and fast-forward the local default branch
  finish  Clean up after merged pull requests
  repair  Move a stacked dependent onto the default branch after a squash merge
`

const repairUsage = `Usage: harness land repair <dependent pr> --landed <pr>
       harness land repair <dependent pr> --push

After a squash merge, an open pull request based on the landed head still
carries the absorbed commits. Repair moves that one dependent onto the
default branch in two steps, and refuses whenever it cannot prove the
dependent's own change survives intact.

With --landed, it reads, decides, and rebases locally. It refuses, changing
nothing, when the dependent is not the forge user's, comes from a fork, or
holds a merge commit; when no commit it was built on can be found (the
landed head when that is an ancestor, else the last of its commits whose
patch the landed head holds); and when anything it holds up to that boundary
is not already on the default branch. Only then does it retarget the
dependent to the default branch and rebase its commits past the boundary, in
the worktree holding its branch or a temporary detached one with hooks
disabled. A conflict, or an own change that is empty or differs after the
rebase, puts the branch back and exits 1. It prints the boundary, the
recorded head, the rebased head, and the worktree where the branch's checks
can run.

With --push, it publishes the rebased head with a lease pinned to the
recorded head, so a push by anyone since fails instead of being overwritten,
and removes any temporary worktree.
`

const mergeUsage = `Usage: harness land merge <pr> --head <sha> --body-file <file> [--accepted]

Squash-merge one open pull request, only when the human asked for the merge.
It writes to the forge and grants no authority.

It runs harness land check --merge on the pull request again first, and
refuses, writing nothing, when it is not on the open lane, when its head is
not --head, when a forge gate holds it (a conflict, a failing or pending
required check, a missing approval, a requested change, an unresolved
thread, a base that is not the default branch), or when any other hold
stands and --accepted is absent.

The squash commit's subject is the pull request title and its body the
file's text, with the description's ## Tradeoffs section appended when the
text has none. It merges with --match-head-commit <sha>, so a push since the
check fails the merge, and never deletes the head branch. It then reads the
pull request back and exits 1 unless the forge reports it MERGED, whatever
the merge command returned. It prints the number, head, state, and merge
commit as JSON.

  --head       The head the check printed
  --body-file  The squash body: the resulting behavior and material
               assumptions
  --accepted   The human accepted, by name in this session, every hold that
               is not a forge gate
`

const syncUsage = `Usage: harness land sync

Fetch from origin with pruning and fast-forward the local default branch: in
the worktree that holds it, or by moving the branch when no worktree does.
A default branch with commits origin lacks is reported, left as it is, and
exits 1.
`

const finishUsage = `Usage: harness land finish <pr>... [--allow-ignored] [--keep-branch]

Clean up after merged pull requests, and print each action as done or kept,
with the reason for a kept one. A pull request that is not merged is refused
before anything is removed. It runs harness land sync first, then for each
pull request:

  - removes its review directory, keeping one that still records a review
    worktree;
  - deletes the remote head branch only when the pull request is the forge
    user's, is not from a fork, and no open pull request is based on it;
  - retires this checkout and its branch when this checkout holds the head
    branch, or the local branch by name when it does not, once proven landed
    on origin/<default>. A fork's pull request loses only its review
    directory.

Retiring this checkout comes once, after every other pull request. In the
main worktree, which is never removed, the checkout switches to the default
branch and the branch is retired by name. A refused retirement leaves the
checkout and exits 1 after printing every action taken. Running it again
changes nothing.

  --allow-ignored  Delete this checkout's ignored files with it; pass it only
                   once each is regenerable build output
  --keep-branch    Retire this checkout but keep its branch
`

const checkUsage = `Usage: harness land check [--merge] [--stack] [<pr>...]

Print, as a JSON array in landing order, the verdict for each pull request:
the numbers given, or with none the pull request of the branch checked out
here. It reads the forge through gh, fetches each pull request's head and
base from origin, and changes nothing else.

  --merge  The human asked for the merge. Without it an open pull request
           stops, since only a merged one is cleaned up.
  --stack  The one number is a stack's tip: every open pull request under it
           joins the run. A base with no open pull request is an error.

Each verdict carries:

  lane        open (merge it), merged (clean up after it), or stop
  mode        local when this checkout is the pull request's head, fork when
              it comes from another repository, otherwise remote
  mine        whether the forge user authored it. A landing deletes the
              remote branch, and rebases a dependent, only when it is theirs
  head        the head commit every check read; merge with
              --match-head-commit <head>
  after       the earlier pull request in the run this one is based on. Check
              it again alone when its turn comes
  key         its review directory: the head branch, or pr-<n> for a fork
  worktrees   other checkouts holding the head branch, which stay
  dependents  open pull requests based on its head, each with its own mine
  holds       every reason not to merge, including a pull request you wrote
              whose description has no change map (no Tiers: line with all
              five counts). Empty means the gates passed. On the merged lane
              these are what the merge skipped
  notes       findings that hold nothing

The gates are the forge's: a mergeable, non-blocked state, every required
check passing, no missing approval or requested change, no unresolved review
thread, and a base that is the default branch.

review.required is true when the review level is not off and the change
reaches above the tests-docs tier, by the changed files or by the Tiers line
of the pull request body. review.source is verdict when the pull request
carries a verdict comment that harness review verdict posted, and none
otherwise. Only the newest verdict by someone with admin, maintain, or write
permission counts; review.ignored lists the others. review.result is its PASS,
PASS+NOTES, or FAIL, review.depth its level (reported, never compared), review.url its comment,
and review.base and review.sha the range it read. A verdict whose base is not
an ancestor of the pull request's merge base read only part of the change, so
it is stale. review.status compares that commit's patch with
the head's, file by file:

  current     the head carries the reviewed patch
  tests-docs  only the test or documentation files in review.changed differ
  stale       another file differs, or the reviewed commit is gone
  missing     no verdict exists

A required review that is not current is a hold. A FAIL verdict is a hold
whatever the level, until a newer verdict replaces it; a PASS+NOTES verdict
adds a note pointing at its comment.

run is the run-as-user verdict, which harness review verdict --run posts once
an agent that did not write the change has driven it. run.required is true
when the change reaches the behavioral tier, by the changed files or the
Tiers line, whatever the review level. run.source, run.result, run.url, and
run.sha read like the review's, from the newest run verdict by someone with
admin, maintain, or write permission; a review verdict never counts as one.
run.status compares the driven commit's patch with the head's the same way,
except that tests-docs keeps the verdict, since those files leave the driven
behavior as it was, and so does skills: only test, documentation, or project
skill files (under .claude/skills, .agents/skills, .cursor/skills, or
.pi/skills, such as a formal model) differ, none of them critical. A required run verdict that is
missing or stale is a hold, and so is a FAIL one until a newer run replaces
it.
`

func Command(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return 0
	case "check":
		return check(args[1:], stdout, stderr)
	case "merge":
		return merge(args[1:], stdout, stderr)
	case "sync":
		return syncCommand(args[1:], stdout, stderr)
	case "finish":
		return finish(args[1:], stdout, stderr)
	case "repair":
		return repair(args[1:], stdout, stderr)
	}
	fmt.Fprintf(stderr, "harness land: unknown command %q; run harness land --help\n", args[0])
	return 2
}

// parseNumbers parses a command whose positionals are all pull request numbers.
func parseNumbers(prefix string, flags *flag.FlagSet, args []string, usage string, stdout, stderr io.Writer) ([]int, int) {
	positional, code := cli.Parse(prefix, flags, args, usage, stdout, stderr)
	if code >= 0 {
		return nil, code
	}
	var numbers []int
	for _, a := range positional {
		n, err := strconv.Atoi(a)
		if err != nil || n <= 0 {
			fmt.Fprintf(stderr, "%s %s: %q is not a pull request number; run %s %s --help\n", prefix, flags.Name(), a, prefix, flags.Name())
			return nil, 2
		}
		numbers = append(numbers, n)
	}
	return numbers, -1
}

func check(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	merge := flags.Bool("merge", false, "")
	stack := flags.Bool("stack", false, "")
	numbers, code := parseNumbers("harness land", flags, args, checkUsage, stdout, stderr)
	if code >= 0 {
		return code
	}
	if *stack && len(numbers) != 1 {
		fmt.Fprintln(stderr, "harness land check: --stack takes exactly one pull request number, the stack's tip")
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintf(stderr, "harness land check: %v\n", err)
		return 1
	}
	e, err := cwdEnv()
	if err != nil {
		return fail(err)
	}
	checks, err := Run(e, numbers, *stack, *merge)
	if err != nil {
		return fail(err)
	}
	out, _ := json.MarshalIndent(checks, "", "  ")
	fmt.Fprintln(stdout, string(out))
	return 0
}

func syncCommand(args []string, stdout, stderr io.Writer) int {
	positional, code := cli.Parse("harness land", flag.NewFlagSet("sync", flag.ContinueOnError), args, syncUsage, stdout, stderr)
	if code >= 0 {
		return code
	}
	if len(positional) > 0 {
		fmt.Fprintf(stderr, "harness land sync: unexpected argument %q; run harness land sync --help\n", positional[0])
		return 2
	}
	e, err := cwdEnv()
	if err != nil {
		fmt.Fprintf(stderr, "harness land sync: %v\n", err)
		return 1
	}
	a, err := Sync(e)
	if a.Text != "" {
		printActions(stdout, "land sync", []Action{a})
	}
	if err != nil {
		fmt.Fprintf(stderr, "harness land sync: %v\n", err)
		return 1
	}
	return 0
}

func finish(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("finish", flag.ContinueOnError)
	var o FinishOptions
	flags.BoolVar(&o.AllowIgnored, "allow-ignored", false, "")
	flags.BoolVar(&o.KeepBranch, "keep-branch", false, "")
	numbers, code := parseNumbers("harness land", flags, args, finishUsage, stdout, stderr)
	if code >= 0 {
		return code
	}
	if len(numbers) == 0 {
		fmt.Fprintln(stderr, "harness land finish: name the merged pull requests; run harness land finish --help")
		return 2
	}
	e, err := cwdEnv()
	if err != nil {
		fmt.Fprintf(stderr, "harness land finish: %v\n", err)
		return 1
	}
	actions, err := Finish(e, numbers, o)
	printActions(stdout, "land finish", actions)
	if err != nil {
		fmt.Fprintf(stderr, "harness land finish: %v\n", err)
		return 1
	}
	return 0
}

func printActions(w io.Writer, title string, actions []Action) {
	if len(actions) == 0 {
		return
	}
	s := ui.For(w)
	if len(actions) > 1 {
		fmt.Fprintln(w, s.Title(title))
	}
	for _, a := range actions {
		if a.Done {
			fmt.Fprintln(w, s.OK(a.Text))
		} else {
			fmt.Fprintln(w, s.Warn("kept "+a.Text))
		}
	}
}

func repair(args []string, stdout, stderr io.Writer) int {
	usage := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "harness land repair: "+format+"; run harness land repair --help\n", a...)
		return 2
	}
	flags := flag.NewFlagSet("repair", flag.ContinueOnError)
	landed := 0
	push := flags.Bool("push", false, "")
	flags.Func("landed", "", func(v string) (err error) {
		if landed, err = strconv.Atoi(v); err != nil || landed <= 0 {
			return errors.New("takes a pull request number")
		}
		return nil
	})
	numbers, code := parseNumbers("harness land", flags, args, repairUsage, stdout, stderr)
	if code >= 0 {
		return code
	}
	if len(numbers) != 1 || *push == (landed != 0) {
		return usage("give the one dependent pull request and either --landed <pr> or --push")
	}
	dependent := numbers[0]
	e, err := cwdEnv()
	if err != nil {
		fmt.Fprintf(stderr, "harness land repair: %v\n", err)
		return 1
	}
	var r Repair
	if *push {
		r, err = PushRepair(e, dependent)
	} else {
		r, err = RepairDependent(e, dependent, landed)
	}
	if err != nil {
		fmt.Fprintf(stderr, "harness land repair: %v\n", err)
		return 1
	}
	out, _ := json.MarshalIndent(r, "", "  ")
	fmt.Fprintln(stdout, string(out))
	return 0
}

func merge(args []string, stdout, stderr io.Writer) int {
	usage := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "harness land merge: "+format+"; run harness land merge --help\n", a...)
		return 2
	}
	flags := flag.NewFlagSet("merge", flag.ContinueOnError)
	var head, body string
	accepted := flags.Bool("accepted", false, "")
	flags.StringVar(&head, "head", "", "")
	flags.StringVar(&body, "body-file", "", "")
	numbers, code := parseNumbers("harness land", flags, args, mergeUsage, stdout, stderr)
	if code >= 0 {
		return code
	}
	if len(numbers) != 1 || head == "" || body == "" {
		return usage("give the one pull request, --head, and --body-file")
	}
	number := numbers[0]
	e, err := cwdEnv()
	if err != nil {
		fmt.Fprintf(stderr, "harness land merge: %v\n", err)
		return 1
	}
	m, err := Merge(e, number, head, body, *accepted)
	if m.State != "" {
		out, _ := json.MarshalIndent(m, "", "  ")
		fmt.Fprintln(stdout, string(out))
	}
	if err != nil {
		fmt.Fprintf(stderr, "harness land merge: %v\n", err)
		return 1
	}
	return 0
}
