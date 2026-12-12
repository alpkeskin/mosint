package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// HIBP lists the named breaches an address appears in (Have I Been Pwned):
// breach name, date and the categories of data each exposed. It never returns a
// password. The endpoint is key-gated; without HIBP_API_KEY the provider is
// silent (returns nothing) rather than erroring on every scan.
type HIBP struct {
	Key string
}

func (HIBP) Name() string { return "hibp" }

var hibpBase = "https://haveibeenpwned.com/api/v3/breachedaccount/" // var so tests can point it at a fake server

func (h HIBP) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	if h.Key == "" {
		return nil, nil
	}
	u := hibpBase + url.PathEscape(email) + "?truncateResponse=false"
	code, body, err := request(ctx, http.MethodGet, u, nil, map[string]string{"hibp-api-key": h.Key})
	if err != nil {
		return nil, err
	}
	if code == http.StatusNotFound {
		return nil, nil // in no known breach
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("http %d", code)
	}
	var breaches []struct {
		Name        string   `json:"Name"`
		BreachDate  string   `json:"BreachDate"`
		DataClasses []string `json:"DataClasses"`
	}
	if err := json.Unmarshal(body, &breaches); err != nil {
		return nil, err
	}

	seed := graph.NewEntity("email", email)
	facts := make([]graph.Fact, 0, len(breaches))
	for _, b := range breaches {
		note := b.BreachDate
		if len(b.DataClasses) > 0 {
			note += "; exposed: " + strings.Join(b.DataClasses, ", ")
		}
		facts = append(facts, graph.Fact{From: seed, To: graph.NewEntity("breach", b.Name),
			Rel: "EXPOSED_IN", Source: "https://haveibeenpwned.com/", Note: note})
	}
	return facts, nil
}
