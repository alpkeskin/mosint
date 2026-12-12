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

// Hunter reads what hunter.io knows about the email's domain: the organization,
// its address pattern, and public pages where addresses on it were found.
// Key-gated: without HUNTER_API_KEY it stays silent. Free-provider domains are
// skipped because a gmail.com domain search says nothing about the person.
type Hunter struct {
	Key string
}

func (Hunter) Name() string { return "hunter" }

var hunterBase = "https://api.hunter.io/v2/domain-search" // var so tests can point it at a fake server

const (
	hunterMaxRelated = 10
	hunterMaxSources = 5
)

func (h Hunter) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	domain := email[strings.LastIndex(email, "@")+1:]
	if h.Key == "" || isFreeProvider(domain) {
		return nil, nil
	}
	reg := registrable(domain) // Hunter indexes company domains, not mail subdomains
	u := hunterBase + "?" + url.Values{"domain": {reg}, "limit": {"10"}, "api_key": {h.Key}}.Encode()
	code, body, err := request(ctx, http.MethodGet, u, nil, nil)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // url.Error prints the URL, which carries the API key
		}
		return nil, fmt.Errorf("hunter request: %w", err)
	}
	switch code {
	case http.StatusOK:
	case http.StatusTooManyRequests:
		return nil, errors.New("rate limited or monthly quota used")
	default:
		return nil, fmt.Errorf("http %d", code)
	}
	var b struct {
		Data struct {
			Organization string `json:"organization"`
			Pattern      string `json:"pattern"`
			Emails       []struct {
				Value      string `json:"value"`
				Type       string `json:"type"`
				Confidence int    `json:"confidence"`
				FirstName  string `json:"first_name"`
				LastName   string `json:"last_name"`
				Position   string `json:"position"`
				Sources    []struct {
					URI string `json:"uri"`
				} `json:"sources"`
			} `json:"emails"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &b); err != nil {
		return nil, err
	}

	const src = "https://hunter.io/"
	seed := graph.NewEntity("email", email)
	dom := graph.NewEntity("domain", reg)
	facts := partOf(domain, reg, src)
	if b.Data.Organization != "" {
		facts = append(facts, graph.Fact{From: dom, To: graph.NewEntity("organization", b.Data.Organization),
			Rel: "BELONGS_TO", Source: src})
	}
	if b.Data.Pattern != "" {
		facts = append(facts, graph.Fact{From: dom, To: graph.NewEntity("email_pattern", b.Data.Pattern+"@"+reg),
			Rel: "USES_PATTERN", Source: src, Note: "most common address format on this domain"})
	}
	related := 0
	for _, e := range b.Data.Emails {
		if strings.EqualFold(e.Value, email) {
			for i, s := range e.Sources {
				if i == hunterMaxSources {
					break
				}
				facts = append(facts, graph.Fact{From: seed, To: graph.NewEntity("web_page", s.URI),
					Rel: "MENTIONED_AT", Source: s.URI, Note: "public page where hunter.io found this address"})
			}
			if name := strings.TrimSpace(e.FirstName + " " + e.LastName); name != "" {
				note := "hunter.io attribution"
				if e.Position != "" {
					note += "; position: " + e.Position
				}
				facts = append(facts, graph.Fact{From: seed, To: graph.NewEntity("name", name),
					Rel: "DISPLAYS_NAME", Status: graph.Possible, Source: src, Note: note})
			}
			continue
		}
		if related == hunterMaxRelated {
			continue
		}
		related++
		s := src
		if len(e.Sources) > 0 {
			s = e.Sources[0].URI
		}
		facts = append(facts, graph.Fact{From: dom, To: graph.NewEntity("email", e.Value), Rel: "HAS_ADDRESS",
			Source: s, Note: fmt.Sprintf("%s address, hunter.io confidence %d%%", e.Type, e.Confidence)})
	}
	return facts, nil
}
