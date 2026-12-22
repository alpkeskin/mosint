package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// LeakCheck lists the breaches an address appears in, with each breach's date
// and the kinds of data it exposed. Without a key it uses the free public API.
// With LEAKCHECK_API_KEY it uses the v2 API, which also covers infostealer logs.
// Only source names, dates and field names are decoded: leaked values are
// never read into memory, so they cannot reach the graph.
type LeakCheck struct {
	Key string
}

func (LeakCheck) Name() string { return "leakcheck" }

// leakcheckLink is the link LeakCheck asked mosint to cite, so they can see the traffic.
const leakcheckLink = "https://leakcheck.io/?from=gh_mosint"

var leakcheckBase = "https://leakcheck.io/api" // var so tests can point it at a fake server

func (l LeakCheck) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	if l.Key == "" {
		return leakcheckPublic(ctx, email)
	}
	facts, err := leakcheckPro(ctx, email, l.Key)
	var syntax *json.SyntaxError
	if errors.As(err, &syntax) {
		// shortcut: request caps bodies at 1 MiB, so the records of a very widely leaked
		// address arrive cut off; fall back to the public breach list. Page with limit/offset if this shows up often.
		return leakcheckPublic(ctx, email)
	}
	return facts, err
}

// leakcheckPublic: 200 with success=false means not found or a rejected query.
func leakcheckPublic(ctx context.Context, email string) ([]graph.Fact, error) {
	var body struct {
		Success bool     `json:"success"`
		Error   string   `json:"error"`
		Fields  []string `json:"fields"`
		Sources []struct {
			Name string `json:"name"`
			Date string `json:"date"`
		} `json:"sources"`
	}
	u := leakcheckBase + "/public?" + url.Values{"check": {email}}.Encode()
	if err := leakcheckCall(ctx, u, nil, &body); err != nil {
		return nil, err
	}
	if !body.Success {
		if body.Error == "Not found" {
			return nil, nil
		}
		return nil, fmt.Errorf("leakcheck: %s", body.Error)
	}
	exposed := ""
	if len(body.Fields) > 0 { // the public API lists field types for the address as a whole, not per breach
		exposed = "across all its breaches: " + strings.Join(body.Fields, ", ")
	}
	seed := graph.NewEntity("email", email)
	facts := make([]graph.Fact, 0, len(body.Sources))
	for _, s := range body.Sources {
		facts = append(facts, leakcheckFact(seed, s.Name, s.Date, "", exposed))
	}
	return facts, nil
}

// leakcheckPro reads one row per leaked record and merges rows by breach.
func leakcheckPro(ctx context.Context, email, key string) ([]graph.Fact, error) {
	var body struct {
		Result []struct {
			Fields    []string `json:"fields"`
			Collected string   `json:"collected"` // infostealer rows
			Source    struct {
				Name       string `json:"name"`
				BreachDate string `json:"breach_date"`
				Collected  string `json:"collected"`
			} `json:"source"`
		} `json:"result"`
	}
	u := leakcheckBase + "/v2/query/" + url.PathEscape(email) + "?type=email"
	if err := leakcheckCall(ctx, u, map[string]string{"X-API-Key": key}, &body); err != nil {
		return nil, err
	}

	type breach struct {
		date, collected string
		fields          []string
	}
	byName := map[string]*breach{}
	var order []string
	for _, r := range body.Result {
		name := r.Source.Name
		if name == "" {
			continue
		}
		b := byName[name]
		if b == nil {
			b = &breach{date: r.Source.BreachDate, collected: r.Source.Collected}
			if b.collected == "" {
				b.collected = r.Collected
			}
			byName[name] = b
			order = append(order, name)
		}
		for _, f := range r.Fields {
			if !slices.Contains(b.fields, f) {
				b.fields = append(b.fields, f)
			}
		}
	}

	seed := graph.NewEntity("email", email)
	facts := make([]graph.Fact, 0, len(order))
	for _, name := range order {
		b := byName[name]
		slices.Sort(b.fields) // stable note: monitor compares notes between scans
		facts = append(facts, leakcheckFact(seed, name, b.date, b.collected, strings.Join(b.fields, ", ")))
	}
	return facts, nil
}

func leakcheckFact(seed graph.Entity, name, date, collected, exposed string) graph.Fact {
	var parts []string
	if date != "" {
		parts = append(parts, date)
	}
	if collected != "" {
		parts = append(parts, "infostealer log collected "+collected)
	}
	if exposed != "" {
		parts = append(parts, "exposed "+exposed)
	}
	return graph.Fact{From: seed, To: graph.NewEntity("breach", name),
		Rel: "EXPOSED_IN", Source: leakcheckLink, Note: strings.Join(parts, "; ")}
}

// leakcheckCall returns LeakCheck's own error text (e.g. "Limit reached") with
// the status, so doctor can tell a quota or plan problem from a code failure.
// The key travels in a header and never appears in an error.
func leakcheckCall(ctx context.Context, u string, headers map[string]string, out any) error {
	code, body, err := request(ctx, http.MethodGet, u, nil, headers)
	if err != nil {
		return err
	}
	if code != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(body, &e) == nil && e.Error != "" {
			return fmt.Errorf("http %d: %s", code, e.Error)
		}
		return fmt.Errorf("http %d", code)
	}
	return json.Unmarshal(body, out)
}
