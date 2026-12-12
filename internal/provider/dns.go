package provider

import (
	"context"
	"net"
	"strings"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// DNS reads the email domain's mail setup. Only the domain is queried, never the full address.
type DNS struct{}

func (DNS) Name() string { return "dns" }

func (DNS) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	domain := email[strings.LastIndex(email, "@")+1:]
	seed := graph.NewEntity("email", email)
	dom := graph.NewEntity("domain", domain)
	facts := []graph.Fact{{From: seed, To: dom, Rel: "USES_DOMAIN", Note: "domain part of the address"}}

	var r net.Resolver
	mxs, err := r.LookupMX(ctx, domain)
	if err != nil && !isNotFound(err) {
		return facts, err
	}
	for _, mx := range mxs {
		host := strings.TrimSuffix(mx.Host, ".")
		if host == "" { // RFC 7505 null MX: the domain declares it receives no mail
			facts = append(facts, graph.Fact{From: dom, To: graph.NewEntity("trait", "accepts-no-mail"),
				Rel: "HAS_TRAIT", Source: "dns:MX " + domain, Note: "null MX record"})
			continue
		}
		facts = append(facts, graph.Fact{From: dom, To: graph.NewEntity("mail_server", host),
			Rel: "HAS_MX", Source: "dns:MX " + domain})
	}

	txts, _ := r.LookupTXT(ctx, domain) // missing SPF is a finding, not an error
	for _, t := range txts {
		if strings.HasPrefix(t, "v=spf1") {
			facts = append(facts, graph.Fact{From: dom, To: graph.NewEntity("spf_record", t),
				Rel: "HAS_SPF", Source: "dns:TXT " + domain})
		}
	}
	dmarc, _ := r.LookupTXT(ctx, "_dmarc."+domain)
	for _, t := range dmarc {
		if strings.HasPrefix(t, "v=DMARC1") {
			facts = append(facts, graph.Fact{From: dom, To: graph.NewEntity("dmarc_record", t),
				Rel: "HAS_DMARC", Source: "dns:TXT _dmarc." + domain})
		}
	}
	ips, _ := r.LookupIP(ctx, "ip4", domain) // mail-only domains often have no A record
	for _, ip := range ips {
		facts = append(facts, graph.Fact{From: dom, To: graph.NewEntity("ip", ip.String()),
			Rel: "RESOLVES_TO", Source: "dns:A " + domain})
	}
	return facts, nil
}

func isNotFound(err error) bool {
	de, ok := err.(*net.DNSError)
	return ok && de.IsNotFound
}
