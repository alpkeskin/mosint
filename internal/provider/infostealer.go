package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sort"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// Infostealer reports whether an address shows up in infostealer-malware logs
// (Hudson Rock's free Cavalier endpoint). It surfaces only the fact of
// exposure, the dates and service counts — never the victim's computer name,
// malware path, IP or any credential.
type Infostealer struct{}

func (Infostealer) Name() string { return "infostealer" }

const infostealerSource = "https://cavalier.hudsonrock.com/api/json/v2/osint-tools/search-by-email?email="

func (Infostealer) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	var body struct {
		Stealers []struct {
			DateCompromised string `json:"date_compromised"`
			OS              string `json:"operating_system"`
		} `json:"stealers"`
		Corporate int `json:"total_corporate_services"`
		User      int `json:"total_user_services"`
	}
	// A clean address returns an empty list; a reserved-domain/error body is not
	// JSON and fails here, which the caller records as uncertain, not "clean".
	if err := fetchJSON(ctx, http.MethodGet, infostealerSource+url.QueryEscape(email), nil, nil, &body); err != nil {
		return nil, err
	}
	if len(body.Stealers) == 0 {
		return nil, nil
	}

	dates := make([]string, 0, len(body.Stealers))
	for _, s := range body.Stealers {
		if len(s.DateCompromised) >= 10 {
			dates = append(dates, s.DateCompromised[:10]) // keep the day, drop the time
		}
	}
	sort.Strings(dates)
	latest := ""
	if len(dates) > 0 {
		latest = dates[len(dates)-1]
	}
	note := fmt.Sprintf("found in %d infostealer log(s); latest %s; the infected device(s) held logins for %d corporate and %d personal services",
		len(body.Stealers), latest, body.Corporate, body.User)
	seed := graph.NewEntity("email", email)
	return []graph.Fact{{From: seed, To: graph.NewEntity("exposure", "infostealer-log"),
		Rel: "EXPOSED_IN", Source: "infostealer log aggregator", Note: note}}, nil
}
