package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// EmailRep reads emailrep.io's reputation for the address and the services it
// has seen profiles on. We never probe those services ourselves (no signup-form
// enumeration); the profile list is EmailRep's claim, so it is recorded as a lead.
// Key-gated: without EMAILREP_API_KEY it stays silent.
type EmailRep struct {
	Key string
}

func (EmailRep) Name() string { return "emailrep" }

var emailrepBase = "https://emailrep.io/" // var so tests can point it at a fake server

func (e EmailRep) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	if e.Key == "" {
		return nil, nil
	}
	code, body, err := request(ctx, http.MethodGet, emailrepBase+url.PathEscape(email), nil, map[string]string{"Key": e.Key})
	if err != nil {
		return nil, err
	}
	switch code {
	case http.StatusOK:
	case http.StatusTooManyRequests:
		return nil, errors.New("rate limited or daily quota used")
	default:
		return nil, fmt.Errorf("http %d", code)
	}
	var b struct {
		Reputation string `json:"reputation"`
		Suspicious bool   `json:"suspicious"`
		References int    `json:"references"`
		Details    struct {
			FirstSeen string   `json:"first_seen"`
			LastSeen  string   `json:"last_seen"`
			Spoofable bool     `json:"spoofable"`
			Profiles  []string `json:"profiles"`
		} `json:"details"`
	}
	if err := json.Unmarshal(body, &b); err != nil {
		return nil, err
	}

	const src = "https://emailrep.io/"
	seed := graph.NewEntity("email", email)
	var facts []graph.Fact
	if b.Reputation != "" && b.Reputation != "none" {
		note := fmt.Sprintf("suspicious: %t; %d reference(s) on the web", b.Suspicious, b.References)
		if b.Details.FirstSeen != "" && b.Details.FirstSeen != "never" {
			note += "; first seen " + b.Details.FirstSeen + ", last seen " + b.Details.LastSeen
		}
		facts = append(facts, graph.Fact{From: seed, To: graph.NewEntity("reputation", b.Reputation),
			Rel: "HAS_REPUTATION", Source: src, Note: note})
	}
	for _, p := range b.Details.Profiles {
		facts = append(facts, graph.Fact{From: seed, To: graph.NewEntity("service", p), Rel: "HAS_ACCOUNT_ON",
			Status: graph.Possible, Source: src, Note: "EmailRep reports a profile on this service; not checked by mosint"})
	}
	if b.Details.Spoofable {
		domain := email[strings.LastIndex(email, "@")+1:]
		facts = append(facts, graph.Fact{From: graph.NewEntity("domain", domain), To: graph.NewEntity("trait", "spoofable"),
			Rel: "HAS_TRAIT", Source: src, Note: "weak SPF/DMARC: mail claiming this domain may be forged"})
	}
	return facts, nil
}
