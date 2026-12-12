package review

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/jvillegasd/harness/internal/statefile"
	"github.com/jvillegasd/harness/internal/ui"
)

var Levels = []string{"off", "medium", "high"}

const DefaultLevel = "medium"

const levelUsage = `Usage: harness review level [--json]
       harness review level off|medium|high

Print the review level, or set it. The level caps the reviews an agent starts
on its own; an explicit request for a review always runs.

  off     Agents start no review.
  medium  Agents review every pull request above tests-docs, and local work
          only when critical or a named concrete risk, with one blind reader
          at the high tier's effort (raised to high when a file is critical
          or a foreign target's tier is unknown). The default.
  high    Agents review structural and riskier changes with a blind reader
          at high effort and one optional follow-up round after fixes.

At every level only findings a run proves are kept; the rest are counted
as dropped.

At medium and high, a pull request above tests-docs needs a review of its
current patch: /land merge refuses to merge without one, and /land after
your own merge reports when it was missing. At off the gap is reported.

The level is stored in ~/.harness/state.json. Only a human sets it.
`

type reviewBlock struct {
	Level string `json:"level"`
}

func LoadLevel(path string) (level, source string, err error) {
	doc, err := statefile.Read(path)
	if err != nil {
		return "", "", err
	}
	raw, ok := doc["review"]
	if !ok {
		return DefaultLevel, "default", nil
	}
	var b reviewBlock
	if err := json.Unmarshal(raw, &b); err != nil || !slices.Contains(Levels, b.Level) {
		return "", "", fmt.Errorf("%s: unreadable review level %s; run `harness review level %s`", path, raw, DefaultLevel)
	}
	return b.Level, "global", nil
}

func SaveLevel(path, level string) error {
	if !slices.Contains(Levels, level) {
		return fmt.Errorf("unknown level %q; choose %s", level, strings.Join(Levels, ", "))
	}
	doc, err := statefile.Read(path)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(reviewBlock{level})
	if err != nil {
		return err
	}
	doc["review"] = raw
	return statefile.Write(path, doc)
}

func level(args []string, stdout, stderr io.Writer) int {
	asJSON := false
	var value []string
	for _, a := range args {
		switch a {
		case "-h", "--help", "help":
			fmt.Fprint(stdout, levelUsage)
			return 0
		case "--json":
			asJSON = true
		default:
			value = append(value, a)
		}
	}

	if len(value) > 1 || (len(value) == 1 && (asJSON || !slices.Contains(Levels, value[0]))) {
		fmt.Fprintf(stderr, "harness review level: expected one of %s\n%s", strings.Join(Levels, ", "), levelUsage)
		return 2
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(stderr, "harness review level: %v\n", err)
		return 1
	}
	path := statefile.Path(home)
	if len(value) == 1 {
		if err := SaveLevel(path, value[0]); err != nil {
			fmt.Fprintf(stderr, "harness review level: %v\n", err)
			return 1
		}
	}
	lvl, source, err := LoadLevel(path)
	if err != nil {
		fmt.Fprintf(stderr, "harness review level: %v\n", err)
		return 1
	}
	if asJSON {
		out, _ := json.Marshal(map[string]string{"level": lvl, "source": source})
		fmt.Fprintln(stdout, string(out))
		return 0
	}
	s := ui.For(stdout)
	if len(value) == 1 {
		fmt.Fprintln(stdout, s.OK("review level set to "+lvl))
	} else {
		fmt.Fprintln(stdout, s.Title("harness review level"))
		for _, line := range s.Fields([2]string{"level", s.Accent(lvl)}, [2]string{"source", s.Dim(source)}) {
			fmt.Fprintln(stdout, line)
		}
	}
	return 0
}
