// Package scan is the single core entry point. CLI, REST and MCP all call Run.
package scan

import (
	"context"
	"errors"
	"net/mail"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alpkeskin/mosint/v4/internal/graph"
	"github.com/alpkeskin/mosint/v4/internal/provider"
)

const (
	providerTimeout = 10 * time.Second
	maxPivots       = 5 // bounds second-pass fan-out: each username costs one request per profile site
)

var ErrInvalidEmail = errors.New("invalid email address")

// Normalize validates input at the trust boundary. Lowercases only the domain:
// local parts can be case-sensitive, so merging them could join distinct identities.
func Normalize(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	a, err := mail.ParseAddress(raw)
	if err != nil || a.Address != raw || a.Name != "" {
		return "", ErrInvalidEmail
	}
	at := strings.LastIndex(raw, "@")
	return raw[:at] + "@" + strings.ToLower(raw[at+1:]), nil
}

// Run queries all providers in parallel. A failing provider is recorded, not fatal.
func Run(ctx context.Context, rawEmail string, providers []provider.Provider) (*graph.Graph, error) {
	email, err := Normalize(rawEmail)
	if err != nil {
		return nil, err
	}
	g := graph.New(graph.NewEntity("email", email))

	var mu sync.Mutex
	var wg sync.WaitGroup
	run := func(name string, f func(context.Context) ([]graph.Fact, error)) {
		wg.Go(func() {
			pctx, cancel := context.WithTimeout(ctx, providerTimeout)
			defer cancel()
			facts, err := f(pctx)
			mu.Lock()
			defer mu.Unlock()
			for _, f := range facts { // keep partial results even on error
				g.Add(name, f)
			}
			if err != nil {
				if g.Errors == nil {
					g.Errors = map[string]string{}
				}
				if prev := g.Errors[name]; prev != "" {
					err = errors.Join(errors.New(prev), err)
				}
				g.Errors[name] = err.Error()
			}
		})
	}
	for _, p := range providers {
		run(p.Name(), func(ctx context.Context) ([]graph.Fact, error) { return p.Investigate(ctx, email) })
	}
	wg.Wait()

	// Second pass: pivots run on usernames the first pass found.
	var usernames []graph.Entity
	for _, e := range g.Entities {
		if e.Type == "username" {
			usernames = append(usernames, e)
		}
	}
	// First-pass order depends on which provider answered first; sort so the cap is repeatable.
	slices.SortFunc(usernames, func(a, b graph.Entity) int { return strings.Compare(a.ID, b.ID) })
	usernames = usernames[:min(len(usernames), maxPivots)]
	for _, p := range providers {
		if pv, ok := p.(provider.Pivot); ok {
			for _, u := range usernames {
				run(p.Name(), func(ctx context.Context) ([]graph.Fact, error) { return pv.Pivot(ctx, u) })
			}
		}
	}
	wg.Wait()
	corroborate(g)
	return g, nil
}

// corroborate upgrades a username lead to observed when the profile it found
// carries a verified link (Keybase proof, OAuth-connected account) back to
// something the email is already tied to through observed edges.
func corroborate(g *graph.Graph) {
	ents := map[string]graph.Entity{}
	for _, e := range g.Entities {
		ents[e.ID] = e
	}
	// Profile URLs are compared case-insensitively: GitHub and Twitter handles are,
	// and a Keybase proof may spell the handle differently than the GitHub API does.
	norm := strings.ToLower
	reach := map[string]bool{norm(g.Seed): true}
	for changed := true; changed; {
		changed = false
		for _, e := range g.Edges {
			// LINKS_TO is the account owner's own claim, so it cannot vouch for anything.
			if e.Status == graph.Observed && e.Type != "LINKS_TO" && reach[norm(e.From)] && !reach[norm(e.To)] {
				reach[norm(e.To)], changed = true, true
			}
		}
	}
	for _, lead := range slices.Clone(g.Edges) { // Add below may append to g.Edges
		if lead.Type != "SAME_USERNAME_AT" || lead.Status == graph.Observed {
			continue
		}
		for _, l := range g.Edges {
			if l.From == lead.To && l.Type == "VERIFIED_LINK" && reach[norm(l.To)] {
				g.Add("corroborate", graph.Fact{From: ents[lead.From], To: ents[lead.To], Rel: lead.Type,
					Status: graph.Observed, Source: ents[l.To].Value,
					Note: ents[lead.To].Value + " has a verified link to " + ents[l.To].Value + ", which this email is tied to"})
				break
			}
		}
	}
}
