package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// Breach checks whether an address appears in a public leaked-credential corpus.
// It reads the leaked passwords only to describe their shape (length, character
// classes) and never emits the value: a found address yields a count and a
// pattern, so the graph records the exposure without redistributing credentials.
type Breach struct{}

func (Breach) Name() string { return "breach" }

// corpus substring-matches, so it returns unrelated same-domain accounts too;
// we keep only lines for the exact address queried.
const breachSource = "https://api.proxynova.com/comb"

func (Breach) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	u := breachSource + "?" + url.Values{"query": {email}, "limit": {"100"}}.Encode()
	var body struct {
		Lines []string `json:"lines"`
	}
	if err := fetchJSON(ctx, http.MethodGet, u, nil, nil, &body); err != nil {
		return nil, err
	}

	patterns := map[string]bool{}
	hits := 0
	for _, line := range body.Lines {
		addr, pw, ok := strings.Cut(line, ":")
		if !ok || !strings.EqualFold(strings.TrimSpace(addr), email) {
			continue // substring noise from other accounts
		}
		hits++
		patterns[passwordPattern(pw)] = true // pw is read here and dropped; never stored
	}
	if hits == 0 {
		return nil, nil
	}

	pats := make([]string, 0, len(patterns))
	for p := range patterns {
		pats = append(pats, p)
	}
	slices.Sort(pats) // stable note: monitor compares exposure notes between scans
	note := fmt.Sprintf("appears %d time(s) in a public leaked-credential corpus; password shape: %s (values not stored)",
		hits, strings.Join(pats, ", "))
	seed := graph.NewEntity("email", email)
	return []graph.Fact{{From: seed, To: graph.NewEntity("exposure", "leaked-credentials"),
		Rel: "EXPOSED_IN", Source: "public leaked-credential corpus", Note: note}}, nil
}
