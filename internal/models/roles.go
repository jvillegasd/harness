package models

import (
	"cmp"
	"errors"
	"fmt"
	"strings"

	"github.com/jvillegasd/harness/internal/agents"
)

// This file resolves the two generic profiles, reader and worker, to the
// model their installed agents run on: the model serving each one's tier.

// Roles are the generic profiles the installer renders.
var Roles = func() []string {
	var names []string
	for _, r := range agents.Roles {
		names = append(names, r.Name)
	}
	return names
}()

func role(name string) agents.Role {
	for _, r := range agents.Roles {
		if r.Name == name {
			return r
		}
	}
	return agents.Role{}
}

type Resolved struct {
	Role, Tier, Client, Model, Effort string
	Source                            string
	// Note says what resolution changed: a tier that fell back, or an
	// effort the model does not take. Err says why the role has no model.
	Note      string
	EffortErr error
	Err       error
}

// Resolve resolves a profile at its default tier, on the client serving it.
func (c Choice) Resolve(name string, cat *Catalog) Resolved {
	return c.resolveAt(name, role(name).Tier, "", "", cat)
}

// resolveAt resolves a profile at a tier, on a client and at an effort when
// given, falling back to the next tier when the client lists no model.
func (c Choice) resolveAt(name, tier, client, effort string, cat *Catalog) Resolved {
	out := Resolved{Role: name, Tier: tier, Effort: effort}
	for {
		b, source := c.binding(out.Tier)
		out.Client = cmp.Or(client, b.Client)
		out.Source = source
		out.Model, out.Err = c.Model(out.Tier, out.Client, cat)
		next, ok := fallback[out.Tier]
		if !errors.Is(out.Err, ErrNotListed) || !ok {
			break
		}
		out.Note = fmt.Sprintf("%s unavailable on %s, fell back to %s", out.Tier, out.Client, next)
		out.Tier = next
	}
	if out.Err == nil && out.Effort == "" {
		out.Effort = cat.defaultEffort(out.Client, out.Model)
	}
	if out.Err == nil && out.Effort != "" {
		if err := Runnable(out.Client, out.Model, out.Effort, cat); err != nil && Runnable(out.Client, out.Model, "", cat) == nil {
			out.EffortErr = err
			out.Note = strings.TrimPrefix(out.Note+"; ", "; ") + err.Error() + ", so it runs at " + cmp.Or(cat.defaultEffort(out.Client, out.Model), "the client default") + " effort"
			out.Effort = cat.defaultEffort(out.Client, out.Model)
		}
	}
	return out
}

// ResolveAll resolves every profile at its default tier.
func (c Choice) ResolveAll(cat *Catalog) map[string]Resolved {
	out := map[string]Resolved{}
	for _, name := range Roles {
		out[name] = c.Resolve(name, cat)
	}
	return out
}

// ForRender is every profile's resolution in the form the agent renderer
// takes, leaving out one with no runnable model so it keeps the client default.
func (c Choice) ForRender(cat *Catalog) (map[string]agents.Assigned, map[string]Resolved) {
	all := c.ResolveAll(cat)
	out := map[string]agents.Assigned{}
	for name, r := range all {
		if r.Err == nil {
			out[name] = agents.Assigned{Client: r.Client, Model: r.Model, Effort: r.Effort, Source: r.Tier + ", " + r.Source}
		}
	}
	return out, all
}
