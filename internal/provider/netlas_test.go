package provider

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestNetlasContract(t *testing.T) {
	var asked []string
	fake(t, &netlasBase, "/api", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		asked = append(asked, q)
		if strings.Contains(r.URL.String(), "SECRET") {
			t.Error("the key must not travel in the URL")
		}
		switch {
		case r.Header.Get("Authorization") != "Bearer SECRET":
			w.WriteHeader(http.StatusBadRequest) // what the live API answers
			w.Write([]byte(`{"detail":"Request had invalid authorization credentials: API key not found"}`))
		case strings.Contains(q, "acme.io"):
			w.Write([]byte(`{"items":[
			 {"data":{"host":"acme.io","ip":"192.0.2.1","port":443,"protocol":"https","certificate":{"subject_dn":"CN=*.acme.io",
			  "issuer_dn":"O=Let's Encrypt","fingerprint_sha256":"ab12","validity":{"end":"2027-02-09T00:00:38Z"}}}},
			 {"data":{"host":"vpn.acme.io","ip":"192.0.2.2","port":443,"protocol":"https","certificate":{"subject_dn":"CN=*.acme.io"}}},
			 {"data":{"host":"vpn.acme.io","ip":"192.0.2.2","port":80,"protocol":"http"}},
			 {"data":{"host":"notacme.io","ip":"192.0.2.9","port":80,"protocol":"http"}}]}`))
		default:
			w.Write([]byte(`{"items":[]}`))
		}
	})
	ctx := context.Background()

	facts, err := Netlas{Key: "SECRET"}.Investigate(ctx, "jane@mail.acme.io")
	if err != nil {
		t.Fatal(err)
	}
	if asked[0] != `host:("acme.io" OR *.acme.io)` {
		t.Errorf("query %q", asked[0])
	}
	m := edges(facts)
	for _, want := range []string{"PART_OF domain:acme.io", "HAS_SUBDOMAIN domain:vpn.acme.io", "RESOLVES_TO ip:192.0.2.1",
		"RESOLVES_TO ip:192.0.2.2", "HAS_OPEN_PORT open_port:acme.io:443", "HAS_OPEN_PORT open_port:vpn.acme.io:443",
		"HAS_OPEN_PORT open_port:vpn.acme.io:80", "SERVES_CERTIFICATE certificate:CN=*.acme.io"} {
		if _, ok := m[want]; !ok {
			t.Errorf("missing %s in %v", want, m)
		}
	}
	if len(facts) != 9 { // both hosts serve the wildcard certificate; notacme.io is dropped
		t.Errorf("want 9 facts, got %d: %v", len(facts), facts)
	}
	for _, f := range facts {
		if f.Rel == "SERVES_CERTIFICATE" && f.From.Value == "acme.io" && f.Note != "issued by O=Let's Encrypt; valid until 2027-02-09; SHA-256 ab12" {
			t.Errorf("certificate note %q", f.Note)
		}
	}

	_, err = Netlas{Key: "WRONG"}.Investigate(ctx, "jane@acme.io")
	if err == nil || !strings.Contains(err.Error(), "API key not found") || strings.Contains(err.Error(), "WRONG") {
		t.Errorf("wrong key: %v", err)
	}
	if facts, err := (Netlas{Key: "SECRET"}).Investigate(ctx, "jane@nothing.io"); facts != nil || err != nil {
		t.Errorf("no results: %v %v", facts, err)
	}
	if (Netlas{Key: "SECRET"}).Investigate(ctx, "jane@bücher.de"); asked[len(asked)-1] != `host:("xn--bcher-kva.de" OR *.xn--bcher-kva.de)` {
		t.Errorf("IDN query %q", asked[len(asked)-1])
	}

	n := len(asked)
	for _, c := range []struct{ key, email string }{{"", "jane@acme.io"}, {"SECRET", "jane@gmail.com"},
		{"SECRET", "jane@*"}, {"SECRET", "jane@a*.io"}, {"SECRET", "jane@[192.0.2.1]"}} {
		if facts, err := (Netlas{Key: c.key}).Investigate(ctx, c.email); facts != nil || err != nil {
			t.Errorf("%v should be silent: %v %v", c, facts, err)
		}
	}
	if len(asked) != n {
		t.Errorf("no key, a free provider or a non-DNS domain must not reach Netlas: %v", asked[n:])
	}
}
