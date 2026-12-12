package graph

import (
	"maps"
	"slices"
	"strings"
)

// Diff is what changed between two scans of the same seed.
// An edge missing from the newer scan is "not seen", never "gone": the
// provider may have failed or changed its coverage (see NewErrors).
type Diff struct {
	Added         []Edge            `json:"added,omitempty"`
	NotSeen       []Edge            `json:"not_seen,omitempty"`
	StatusChanged []StatusChange    `json:"status_changed,omitempty"`
	Exposure      []NoteChange      `json:"exposure_changed,omitempty"`
	NewErrors     map[string]string `json:"new_errors,omitempty"`
}

// NoteChange is an exposure whose details moved, e.g. a new infostealer log on an already exposed address.
type NoteChange struct {
	Edge Edge   `json:"edge"`
	Was  string `json:"was"`
	Now  string `json:"now"`
}

type StatusChange struct {
	Edge Edge   `json:"edge"`
	Was  string `json:"was"`
}

func (d Diff) Empty() bool {
	return len(d.Added) == 0 && len(d.NotSeen) == 0 && len(d.StatusChanged) == 0 && len(d.Exposure) == 0 &&
		len(d.NewErrors) == 0 // a provider that starts failing means the address is no longer fully checked
}

// Answered reports whether provider p contributed any evidence to g.
func (g *Graph) Answered(p string) bool {
	return slices.ContainsFunc(g.Evidence, func(ev Evidence) bool { return ev.Provider == p })
}

// failedOnly reports whether every provider behind old's edge e failed in cur: then
// its absence from cur says nothing, and listing it as "not seen" is noise.
func failedOnly(cur, old *Graph, e Edge) bool {
	byID := map[string]string{}
	for _, ev := range old.Evidence {
		byID[ev.ID] = ev.Provider
	}
	for _, id := range e.Evidence {
		if _, failed := cur.Errors[byID[id]]; !failed {
			return false
		}
	}
	return len(e.Evidence) > 0
}

// Backfill returns old with, for each provider that failed in it, the edges that
// provider found in the newest earlier scan where it worked (earlier is newest
// first). Without it, a provider that failed once makes its next good answer look
// new: an exposure known for months would alert as a fresh leak.
func Backfill(old *Graph, earlier []*Graph) *Graph {
	if len(old.Errors) == 0 {
		return old
	}
	out := &Graph{Seed: old.Seed, ScannedAt: old.ScannedAt, Errors: old.Errors,
		Entities: slices.Clone(old.Entities), Evidence: slices.Clone(old.Evidence)}
	for _, e := range old.Edges {
		e.Evidence = slices.Clone(e.Evidence) // Add appends to it; the old graph must not change
		out.Edges = append(out.Edges, e)
	}
	for _, p := range slices.Sorted(maps.Keys(old.Errors)) {
		for _, h := range earlier {
			if _, failed := h.Errors[p]; failed {
				continue
			}
			ents := map[string]Entity{}
			for _, x := range h.Entities {
				ents[x.ID] = x
			}
			ev := map[string]Evidence{}
			for _, x := range h.Evidence {
				ev[x.ID] = x
			}
			for _, e := range h.Edges {
				for _, id := range e.Evidence {
					if x := ev[id]; x.Provider == p {
						out.Add(p, Fact{From: ents[e.From], To: ents[e.To], Rel: e.Type, Status: e.Status,
							Source: x.Source, Note: x.Note, ObservedAt: x.ObservedAt})
					}
				}
			}
			break
		}
	}
	return out
}

// volatile edges touch an IP: CDN and round-robin DNS hand out different
// addresses on every lookup, so comparing them would report changes every scan.
func volatile(e Edge) bool {
	return strings.HasPrefix(e.From, "ip:") || strings.HasPrefix(e.To, "ip:")
}

// notes joins an edge's evidence notes in a stable order.
func notes(g *Graph, e Edge) string {
	byID := map[string]string{}
	for _, ev := range g.Evidence {
		byID[ev.ID] = ev.Note
	}
	var out []string
	for _, id := range e.Evidence {
		if n := byID[id]; n != "" && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return strings.Join(out, " | ")
}

// Compare lists edge changes from old to cur. Evidence IDs are ignored: they are per scan.
func Compare(old, cur *Graph) Diff {
	key := func(e Edge) string { return e.From + "\x00" + e.Type + "\x00" + e.To }
	before := map[string]Edge{}
	for _, e := range old.Edges {
		if !volatile(e) {
			before[key(e)] = e
		}
	}
	var d Diff
	seen := map[string]bool{}
	for _, e := range cur.Edges {
		if volatile(e) {
			continue
		}
		k := key(e)
		seen[k] = true
		was, ok := before[k]
		switch {
		case !ok:
			d.Added = append(d.Added, e)
		case was.Status != e.Status:
			d.StatusChanged = append(d.StatusChanged, StatusChange{e, was.Status})
		}
		// Exposure details (log counts, dates) are what monitoring exists for; other
		// notes carry incidental detail, so only these are compared.
		if ok && e.Type == "EXPOSED_IN" {
			if a, b := notes(old, was), notes(cur, e); a != b {
				d.Exposure = append(d.Exposure, NoteChange{e, a, b})
			}
		}
	}
	for _, e := range old.Edges {
		if !volatile(e) && !seen[key(e)] && !failedOnly(cur, old, e) {
			d.NotSeen = append(d.NotSeen, e)
		}
	}
	for p, msg := range cur.Errors {
		// A provider that still answered (one of its sites failed) is a partial
		// failure: shown on every run, but not an alert each time it flickers.
		if _, had := old.Errors[p]; !had && !cur.Answered(p) {
			if d.NewErrors == nil {
				d.NewErrors = map[string]string{}
			}
			d.NewErrors[p] = msg
		}
	}
	return d
}
