//go:build live

// Live tests hit the real services: go test -tags live ./internal/provider/
// Addresses are public contacts chosen because each service has data for them;
// if one starts failing, check whether the upstream data changed before the code.
package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

func TestLive(t *testing.T) {
	for _, p := range append(Default(), Enumerate()...) {
		t.Run(p.Name(), func(t *testing.T) {
			h := Check(context.Background(), p)
			switch h.Status {
			case OK:
				if h.Detail != "" {
					t.Log(h.Detail)
				}
			case Off, Limited:
				t.Skip(h.Detail) // missing key or upstream quota, not a code failure
			default:
				t.Fatal(h.Detail)
			}
		})
	}
}

func TestLiveAccounts(t *testing.T) {
	for _, c := range accountChecks {
		t.Run(c.service, func(t *testing.T) {
			ctx := context.Background()
			for email, want := range map[string]bool{
				"test@gmail.com":               true, // registered nearly everywhere
				"mosint-nx-8f3k2q9z@gmail.com": false,
			} {
				got, err := c.check(ctx, c.url, email)
				if err != nil && strings.Contains(err.Error(), "http 429") {
					t.Skip(err) // upstream rate limit, not a code failure
				}
				if err != nil || got != want {
					t.Errorf("%s: got %v, %v; want %v", email, got, err, want)
				}
			}
		})
	}
}

func TestLiveProfiles(t *testing.T) {
	ctx := context.Background()
	for user, want := range map[string]int{"torvalds": 4, "mosintnx8f3k2q9z": 0} {
		facts, err := Profiles{}.Pivot(ctx, graph.NewEntity("username", user))
		if err != nil {
			t.Error(err)
		}
		var sites []string
		for _, f := range facts {
			sites = append(sites, f.To.Value)
		}
		if len(facts) != want {
			t.Errorf("%s: want %d profiles, got %v", user, want, sites)
		}
	}
}

func TestLiveVerifiedLinks(t *testing.T) {
	ctx := context.Background()
	for user, want := range map[string]string{
		"chris": "https://github.com/malgorithms", // Keybase co-founder; public cryptographic proofs
		"ben":   "https://github.com/benhalpern",  // dev.to founder; GitHub connected via sign-in
	} {
		facts, err := Profiles{}.Pivot(ctx, graph.NewEntity("username", user))
		if err != nil {
			t.Log(err) // other sites may be limited; only the link matters here
		}
		found := false
		for _, f := range facts {
			found = found || (f.Rel == "VERIFIED_LINK" && f.To.Value == want)
		}
		if !found {
			t.Errorf("%s: no VERIFIED_LINK to %s", user, want)
		}
	}
}
