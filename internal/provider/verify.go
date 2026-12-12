package provider

import (
	"context"
	"strings"

	"golang.org/x/net/publicsuffix"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// Verify flags address traits from local lists only: nothing leaves the machine.
type Verify struct{}

func (Verify) Name() string { return "verify" }

// shortcut: small hand-picked lists, swap in a maintained disposable-domain list if misses matter.
var (
	freeProviders = set("gmail.com", "googlemail.com", "yahoo.com", "ymail.com", "outlook.com", "hotmail.com",
		"live.com", "msn.com", "icloud.com", "me.com", "mac.com", "aol.com", "proton.me", "protonmail.com",
		"pm.me", "gmx.com", "gmx.de", "gmx.net", "web.de", "mail.com", "yandex.com", "yandex.ru", "mail.ru",
		"zoho.com", "tutanota.com", "tuta.io", "fastmail.com", "qq.com", "163.com", "126.com", "hey.com")
	disposableDomains = set("mailinator.com", "guerrillamail.com", "guerrillamail.net", "sharklasers.com",
		"10minutemail.com", "temp-mail.org", "tempmail.com", "yopmail.com", "trashmail.com", "getnada.com",
		"dispostable.com", "maildrop.cc", "throwawaymail.com", "fakeinbox.com", "mintemail.com",
		"mohmal.com", "emailondeck.com", "tempail.com", "burnermail.io", "mailnesia.com")
	roleLocals = set("admin", "administrator", "info", "support", "contact", "sales", "security", "abuse",
		"postmaster", "hostmaster", "webmaster", "noreply", "no-reply", "hello", "team", "office", "billing",
		"help", "hr", "jobs", "careers", "marketing", "press", "media", "legal", "privacy", "root")
)

func set(xs ...string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

func isFreeProvider(domain string) bool {
	return freeProviders[domain] || freeProviders[registrable(domain)]
}

// registrable returns the domain an organization actually registered, using the
// public suffix list: cs.stanford.edu → stanford.edu, mail.example.co.uk → example.co.uk.
func registrable(domain string) string {
	if d, err := publicsuffix.EffectiveTLDPlusOne(domain); err == nil {
		return d
	}
	return domain
}

// partOf links a subdomain to its registrable domain so facts about the latter
// stay connected to the email in the graph. Nil when they are the same.
func partOf(domain, reg, source string) []graph.Fact {
	if domain == reg {
		return nil
	}
	return []graph.Fact{{From: graph.NewEntity("domain", domain), To: graph.NewEntity("domain", reg),
		Rel: "PART_OF", Source: source, Note: "registrable domain from the public suffix list"}}
}

func (Verify) Investigate(_ context.Context, email string) ([]graph.Fact, error) {
	at := strings.LastIndex(email, "@")
	local, domain := strings.ToLower(email[:at]), email[at+1:]
	seed := graph.NewEntity("email", email)
	dom := graph.NewEntity("domain", domain)
	trait := func(from graph.Entity, name, note string) graph.Fact {
		return graph.Fact{From: from, To: graph.NewEntity("trait", name), Rel: "HAS_TRAIT", Source: "local list", Note: note}
	}
	var facts []graph.Fact
	if freeProviders[domain] {
		facts = append(facts, trait(dom, "free-provider", "anyone can register an address here; the domain says nothing about an employer"))
	}
	if disposableDomains[domain] {
		facts = append(facts, trait(dom, "disposable", "throwaway inbox service"))
	}
	if base, _, _ := strings.Cut(local, "+"); roleLocals[base] {
		facts = append(facts, trait(seed, "role-account", "shared function address, likely not one person"))
	}
	return facts, nil
}
