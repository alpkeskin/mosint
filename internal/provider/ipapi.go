package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// IPAPI names the network hosting the email domain's website (ipapi.co).
// Only the domain's public IP is sent, never the address.
type IPAPI struct{}

func (IPAPI) Name() string { return "ipapi" }

var ipapiBase = "https://ipapi.co/" // var so tests can point it at a fake server

func (IPAPI) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	domain := email[strings.LastIndex(email, "@")+1:]
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", domain)
	if err != nil || len(ips) == 0 {
		return nil, nil // no website; DNS already reports what the domain has
	}
	return ipapiLookup(ctx, domain, ips[0].String()) // one IP keeps us inside the free quota
}

func ipapiLookup(ctx context.Context, domain, ip string) ([]graph.Fact, error) {
	src := ipapiBase + ip + "/json/"
	code, body, err := request(ctx, http.MethodGet, src, nil, nil)
	if err != nil {
		return nil, err
	}
	if code == http.StatusTooManyRequests {
		return nil, fmt.Errorf("rate limited (ipapi.co free quota is per IP per day)")
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("http %d", code)
	}
	var b struct {
		Error   bool   `json:"error"`
		Reason  string `json:"reason"`
		ASN     string `json:"asn"`
		Org     string `json:"org"`
		City    string `json:"city"`
		Country string `json:"country_name"`
	}
	if err := json.Unmarshal(body, &b); err != nil {
		return nil, err
	}
	if b.Error { // e.g. reserved ranges come back 200 with error:true
		return nil, fmt.Errorf("ipapi: %s", b.Reason)
	}
	if b.Org == "" && b.ASN == "" {
		return nil, nil
	}
	ipEnt := graph.NewEntity("ip", ip)
	loc := strings.Trim(b.City+", "+b.Country, ", ")
	return []graph.Fact{
		{From: graph.NewEntity("domain", domain), To: ipEnt, Rel: "RESOLVES_TO", Source: "dns:A " + domain},
		{From: ipEnt, To: graph.NewEntity("network", strings.TrimSpace(b.ASN+" "+b.Org)), Rel: "HOSTED_BY",
			Source: src, Note: "IP geolocation: " + loc + " (hosting location, not the person's)"},
	}, nil
}
