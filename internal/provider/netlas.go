package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/idna"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// Netlas lists what netlas.io's internet scans saw behind the email's domain:
// hosts, their open ports and the TLS certificates they serve.
// Key-gated: without NETLAS_API_KEY it stays silent. Free-provider domains are
// skipped because Gmail's servers say nothing about the person.
type Netlas struct {
	Key string
}

func (Netlas) Name() string { return "netlas" }

const (
	netlasLink = "https://netlas.io"
	// Only these fields are requested: full responses carry page bodies and pass the 1 MiB cap.
	netlasFields = "host,ip,port,protocol,certificate.subject_dn,certificate.issuer_dn,certificate.validity,certificate.fingerprint_sha256"
)

var netlasBase = "https://app.netlas.io/api" // var so tests can point it at a fake server

func (n Netlas) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	domain := email[strings.LastIndex(email, "@")+1:]
	if n.Key == "" || isFreeProvider(domain) {
		return nil, nil
	}
	reg := registrable(domain)
	// The domain goes into a query language, and an address may legally hold characters like "*".
	// Lookup rejects those and turns IDNs into the punycode Netlas indexes.
	host, err := idna.Lookup.ToASCII(reg)
	if err != nil {
		return nil, nil // not a DNS name, e.g. an address literal
	}
	// shortcut: one page of 20 responses, so large domains are sampled; page with start= if users ask for full coverage.
	u := netlasBase + "/responses/?" + url.Values{
		"q": {fmt.Sprintf(`host:("%s" OR *.%s)`, host, host)}, "fields": {netlasFields}}.Encode()
	code, body, err := request(ctx, http.MethodGet, u, nil, map[string]string{"Authorization": "Bearer " + n.Key})
	if err != nil {
		return nil, err
	}
	if code != http.StatusOK {
		var e struct {
			Detail string `json:"detail"`
		}
		if json.Unmarshal(body, &e) == nil && e.Detail != "" { // e.g. a wrong key is a 400 with a reason
			return nil, fmt.Errorf("http %d: %s", code, e.Detail)
		}
		return nil, fmt.Errorf("http %d", code)
	}
	var b struct {
		Items []struct {
			Data struct {
				Host        string `json:"host"`
				IP          string `json:"ip"`
				Port        int    `json:"port"`
				Protocol    string `json:"protocol"`
				Certificate struct {
					Subject  string `json:"subject_dn"`
					Issuer   string `json:"issuer_dn"`
					SHA256   string `json:"fingerprint_sha256"`
					Validity struct {
						End string `json:"end"`
					} `json:"validity"`
				} `json:"certificate"`
			} `json:"data"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &b); err != nil {
		return nil, err
	}

	var facts []graph.Fact
	seen := map[string]bool{} // one host answers on many ports and IPs
	add := func(from, to graph.Entity, rel, note string) {
		if k := from.ID + rel + to.ID; !seen[k] {
			seen[k] = true
			facts = append(facts, graph.Fact{From: from, To: to, Rel: rel, Source: netlasLink, Note: note})
		}
	}
	dom := graph.NewEntity("domain", reg)
	for _, it := range b.Items {
		d := it.Data
		from := dom
		if d.Host != host {
			if !strings.HasSuffix(d.Host, "."+host) {
				continue
			}
			from = graph.NewEntity("domain", d.Host)
			add(dom, from, "HAS_SUBDOMAIN", "")
		}
		if d.IP != "" {
			add(from, graph.NewEntity("ip", d.IP), "RESOLVES_TO", "address Netlas scanned for this host")
		}
		if d.Port != 0 {
			add(from, graph.NewEntity("open_port", fmt.Sprintf("%s:%d", d.Host, d.Port)), "HAS_OPEN_PORT", "answers "+d.Protocol)
		}
		if c := d.Certificate; c.Subject != "" {
			end, _, _ := strings.Cut(c.Validity.End, "T")
			add(from, graph.NewEntity("certificate", c.Subject), "SERVES_CERTIFICATE",
				fmt.Sprintf("issued by %s; valid until %s; SHA-256 %s", c.Issuer, end, c.SHA256))
		}
	}
	if len(facts) == 0 {
		return nil, nil
	}
	return append(partOf(domain, reg, netlasLink), facts...), nil
}
