package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// RDAP reads the email domain's registration record (the JSON successor of WHOIS):
// registrar and age. A very young domain is a strong fraud signal.
// Free-provider domains are skipped: gmail.com's age says nothing about the person.
type RDAP struct{}

func (RDAP) Name() string { return "rdap" }

var rdapBase = "https://rdap.org/domain/" // bootstrap service; redirects to the registry's RDAP server

const newDomainAge = 90 * 24 * time.Hour

func (RDAP) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	domain := email[strings.LastIndex(email, "@")+1:]
	if isFreeProvider(domain) {
		return nil, nil
	}
	reg := registrable(domain) // registries only hold registered domains, not subdomains
	src := rdapBase + url.PathEscape(reg)
	code, body, err := request(ctx, http.MethodGet, src, nil, map[string]string{"Accept": "application/rdap+json"})
	if err != nil {
		return nil, err
	}
	if code == http.StatusNotFound {
		return nil, nil // unregistered, or a TLD without RDAP
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("http %d", code)
	}
	facts, err := parseRDAP(reg, src, body, time.Now())
	if len(facts) == 0 {
		return facts, err
	}
	return append(partOf(domain, reg, src), facts...), err
}

func parseRDAP(domain, src string, body []byte, now time.Time) ([]graph.Fact, error) {
	var r struct {
		Events []struct {
			Action string    `json:"eventAction"`
			Date   time.Time `json:"eventDate"`
		} `json:"events"`
		Entities []struct {
			Roles []string `json:"roles"`
			VCard []any    `json:"vcardArray"` // ["vcard", [[name, params, type, value], ...]]
		} `json:"entities"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	dom := graph.NewEntity("domain", domain)
	var facts []graph.Fact
	var registered time.Time
	for _, e := range r.Events {
		if e.Action == "registration" {
			registered = e.Date
		}
	}
	registrar := ""
	for _, e := range r.Entities {
		if len(e.VCard) == 2 && slices.Contains(e.Roles, "registrar") {
			registrar = vcardFN(e.VCard[1])
		}
	}
	note := ""
	if !registered.IsZero() {
		note = fmt.Sprintf("registered %s (%d days ago)", registered.Format("2006-01-02"), int(now.Sub(registered).Hours()/24))
	}
	if registrar != "" {
		facts = append(facts, graph.Fact{From: dom, To: graph.NewEntity("registrar", registrar),
			Rel: "REGISTERED_WITH", Source: src, Note: note})
	}
	if !registered.IsZero() && now.Sub(registered) < newDomainAge {
		facts = append(facts, graph.Fact{From: dom, To: graph.NewEntity("trait", "new-domain"),
			Rel: "HAS_TRAIT", Source: src, Note: note + "; young domains are common in phishing and fraud"})
	}
	return facts, nil
}

// vcardFN returns the "fn" (formatted name) property of a jCard property list.
func vcardFN(props any) string {
	list, _ := props.([]any)
	for _, p := range list {
		if f, ok := p.([]any); ok && len(f) == 4 && f[0] == "fn" {
			s, _ := f[3].(string)
			return s
		}
	}
	return ""
}
