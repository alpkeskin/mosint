package provider

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// canary is public input a provider is known to have data for. Pivots get a
// username instead of an email. If one starts failing, check upstream data first.
type canary struct{ input, rel string }

var canaries = map[string]canary{
	"gravatar":    {"matt@mullenweg.com", "HAS_PROFILE"},
	"dns":         {"security@python.org", "HAS_MX"},
	"pgp":         {"security@python.org", "HAS_PGP_KEY"},
	"github":      {"torvalds@linux-foundation.org", "COMMITS_AS"},
	"breach":      {"test@gmail.com", "EXPOSED_IN"},
	"infostealer": {"test@gmail.com", "EXPOSED_IN"},
	"verify":      {"security@python.org", "HAS_TRAIT"},
	"ipapi":       {"security@python.org", "HOSTED_BY"},
	"rdap":        {"security@python.org", "REGISTERED_WITH"},
	"profiles":    {"torvalds", "SAME_USERNAME_AT"},
	"hibp":        {"account-exists@hibp-integration-tests.com", "EXPOSED_IN"}, // HIBP's official test account
	"hunter":      {"security@python.org", "BELONGS_TO"},
	"emailrep":    {"bill@microsoft.com", "HAS_REPUTATION"},        // the example in EmailRep's docs
	"leakcheck":   {"torvalds@linux-foundation.org", "EXPOSED_IN"}, // few records, so a keyed run stays under the 1 MiB body cap
	"netlas":      {"security@python.org", "HAS_OPEN_PORT"},
	"accounts":    {"test@gmail.com", "HAS_ACCOUNT_ON"},
}

// Health statuses.
const (
	OK      = "ok"
	Off     = "off"     // needs an API key that is not set
	Limited = "limited" // the service is rate limiting us; not a code failure
	Failed  = "FAIL"
)

type Health struct {
	Provider string
	Status   string
	Detail   string
	Took     time.Duration
}

// Check runs a provider against its canary and says whether it works right now.
func Check(ctx context.Context, p Provider) Health {
	h := Health{Provider: p.Name()}
	if k := Disclosures[p.Name()].Key; k != "" && !strings.Contains(k, "optional") && os.Getenv(k) == "" {
		h.Status, h.Detail = Off, "set "+k
		return h
	}
	c, ok := canaries[p.Name()]
	if !ok {
		h.Status, h.Detail = Failed, "no canary defined"
		return h
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	start := time.Now()
	var facts []graph.Fact
	var err error
	if pv, ok := p.(Pivot); ok {
		facts, err = pv.Pivot(ctx, graph.NewEntity("username", c.input))
	} else {
		facts, err = p.Investigate(ctx, c.input)
	}
	h.Took = time.Since(start)
	for _, f := range facts {
		if f.Rel == c.rel {
			h.Status = OK
			if err != nil { // partial: e.g. one profile site limited, others answered
				h.Detail = err.Error()
			}
			return h
		}
	}
	switch {
	case err != nil && (strings.Contains(err.Error(), "rate limited") || strings.Contains(err.Error(), "429")):
		h.Status, h.Detail = Limited, err.Error()
	case err != nil:
		h.Status, h.Detail = Failed, err.Error()
	default:
		h.Status, h.Detail = Failed, "no "+c.rel+" fact for "+c.input
	}
	return h
}
