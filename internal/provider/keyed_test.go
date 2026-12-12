package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// Fake servers below follow each service's documented response contract.

func fake(t *testing.T, base *string, path string, h http.HandlerFunc) {
	ts := httptest.NewServer(h)
	old := *base
	*base = ts.URL + path
	t.Cleanup(func() { ts.Close(); *base = old })
}

func edges(facts []graph.Fact) map[string]graph.Fact {
	m := map[string]graph.Fact{}
	for _, f := range facts {
		m[f.Rel+" "+f.To.ID] = f
	}
	return m
}

func TestHunterContract(t *testing.T) {
	fake(t, &hunterBase, "/v2/domain-search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("api_key") != "k" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if q.Get("domain") != "acme.io" {
			t.Errorf("domain %q", q.Get("domain"))
		}
		w.Write([]byte(`{"data":{"domain":"acme.io","organization":"Acme","pattern":"{first}",
			"emails":[
			 {"value":"jane@acme.io","type":"personal","confidence":97,"first_name":"Jane","last_name":"Doe","position":"CTO",
			  "sources":[{"uri":"https://acme.io/team"},{"uri":"https://blog.acme.io/post"}]},
			 {"value":"sales@acme.io","type":"generic","confidence":90,"sources":[{"uri":"https://acme.io/contact"}]}]},
			"meta":{"results":2}}`))
	})
	ctx := context.Background()

	facts, err := Hunter{Key: "k"}.Investigate(ctx, "jane@acme.io")
	if err != nil {
		t.Fatal(err)
	}
	m := edges(facts)
	for _, want := range []string{"BELONGS_TO organization:Acme", "USES_PATTERN email_pattern:{first}@acme.io",
		"MENTIONED_AT web_page:https://acme.io/team", "MENTIONED_AT web_page:https://blog.acme.io/post",
		"HAS_ADDRESS email:sales@acme.io"} {
		if _, ok := m[want]; !ok {
			t.Errorf("missing %s in %v", want, m)
		}
	}
	if f := m["DISPLAYS_NAME name:Jane Doe"]; f.Status != graph.Possible || !strings.Contains(f.Note, "CTO") {
		t.Errorf("name fact: %+v", f)
	}
	if _, ok := m["HAS_ADDRESS email:jane@acme.io"]; ok {
		t.Error("the queried address must not be listed as a related one")
	}

	_, err = Hunter{Key: "bad"}.Investigate(ctx, "jane@acme.io")
	if err == nil || strings.Contains(err.Error(), "bad") {
		t.Errorf("bad key should error without echoing the key: %v", err)
	}
	if facts, err := (Hunter{Key: "k"}).Investigate(ctx, "jane@gmail.com"); facts != nil || err != nil {
		t.Errorf("free provider should be skipped: %v %v", facts, err)
	}
	if facts, err := (Hunter{}).Investigate(ctx, "jane@acme.io"); facts != nil || err != nil {
		t.Errorf("no key should be silent: %v %v", facts, err)
	}
}

func TestHunterErrorHidesKey(t *testing.T) {
	hunterBase = "http://127.0.0.1:1/v2/domain-search" // connection refused
	defer func() { hunterBase = "https://api.hunter.io/v2/domain-search" }()
	_, err := Hunter{Key: "SECRETKEY"}.Investigate(context.Background(), "a@acme.io")
	if err == nil || strings.Contains(err.Error(), "SECRETKEY") {
		t.Fatalf("error leaks key or is nil: %v", err)
	}
}

func TestEmailRepContract(t *testing.T) {
	fake(t, &emailrepBase, "/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Key") != "k" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Header.Get("User-Agent") == "" {
			t.Error("emailrep requires a User-Agent")
		}
		switch r.URL.Path {
		case "/bill@microsoft.com":
			w.Write([]byte(`{"email":"bill@microsoft.com","reputation":"high","suspicious":false,"references":79,
				"details":{"first_seen":"07/01/2008","last_seen":"05/24/2019","spoofable":true,
				"profiles":["myspace","twitter","linkedin"]}}`))
		case "/ghost@nowhere.io":
			w.Write([]byte(`{"reputation":"none","references":0,"details":{"first_seen":"never","profiles":[]}}`))
		default:
			w.WriteHeader(http.StatusTooManyRequests)
		}
	})
	ctx := context.Background()

	facts, err := EmailRep{Key: "k"}.Investigate(ctx, "bill@microsoft.com")
	if err != nil {
		t.Fatal(err)
	}
	m := edges(facts)
	if f := m["HAS_REPUTATION reputation:high"]; !strings.Contains(f.Note, "79 reference") || !strings.Contains(f.Note, "07/01/2008") {
		t.Errorf("reputation: %+v", f)
	}
	if f := m["HAS_ACCOUNT_ON service:twitter"]; f.Status != graph.Possible {
		t.Errorf("profiles are leads: %+v", f)
	}
	if _, ok := m["HAS_TRAIT trait:spoofable"]; !ok || len(facts) != 5 {
		t.Errorf("want reputation + 3 profiles + spoofable, got %v", m)
	}

	if facts, err := (EmailRep{Key: "k"}).Investigate(ctx, "ghost@nowhere.io"); err != nil || len(facts) != 0 {
		t.Errorf("unknown address should yield nothing: %v %v", facts, err)
	}
	if _, err := (EmailRep{Key: "k"}).Investigate(ctx, "busy@x.io"); err == nil || !strings.Contains(err.Error(), "rate limited") {
		t.Errorf("429: %v", err)
	}
	if _, err := (EmailRep{Key: "bad"}).Investigate(ctx, "bill@microsoft.com"); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("bad key: %v", err)
	}
	if facts, err := (EmailRep{}).Investigate(ctx, "bill@microsoft.com"); facts != nil || err != nil {
		t.Errorf("no key should be silent: %v %v", facts, err)
	}
}

func TestIPAPIContract(t *testing.T) {
	fake(t, &ipapiBase, "/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/8.8.8.8/json/":
			w.Write([]byte(`{"ip":"8.8.8.8","city":"Mountain View","country_name":"United States","asn":"AS15169","org":"GOOGLE"}`))
		case "/10.0.0.1/json/":
			w.Write([]byte(`{"ip":"10.0.0.1","error":true,"reason":"Reserved IP Address","reserved":true}`))
		default:
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"reason":"RateLimited","error":true}`))
		}
	})
	ctx := context.Background()

	facts, err := ipapiLookup(ctx, "example.com", "8.8.8.8")
	if err != nil {
		t.Fatal(err)
	}
	m := edges(facts)
	if _, ok := m["RESOLVES_TO ip:8.8.8.8"]; !ok {
		t.Errorf("missing RESOLVES_TO: %v", m)
	}
	if f, ok := m["HOSTED_BY network:AS15169 GOOGLE"]; !ok || !strings.Contains(f.Note, "Mountain View, United States") {
		t.Errorf("hosting: %+v", f)
	}
	if _, err := ipapiLookup(ctx, "example.com", "10.0.0.1"); err == nil || !strings.Contains(err.Error(), "Reserved") {
		t.Errorf("reserved: %v", err)
	}
	if _, err := ipapiLookup(ctx, "example.com", "1.1.1.1"); err == nil || !strings.Contains(err.Error(), "rate limited") {
		t.Errorf("429: %v", err)
	}
}

func TestHunterUsesRegistrableDomain(t *testing.T) {
	var asked string
	fake(t, &hunterBase, "/v2/domain-search", func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Query().Get("domain")
		w.Write([]byte(`{"data":{"organization":"Stanford","pattern":"{first}","emails":[]}}`))
	})
	facts, err := Hunter{Key: "k"}.Investigate(context.Background(), "ali@cs.stanford.edu")
	if err != nil {
		t.Fatal(err)
	}
	m := edges(facts)
	if asked != "stanford.edu" {
		t.Errorf("asked Hunter about %q, want stanford.edu", asked)
	}
	for _, want := range []string{"PART_OF domain:stanford.edu", "BELONGS_TO organization:Stanford", "USES_PATTERN email_pattern:{first}@stanford.edu"} {
		if _, ok := m[want]; !ok {
			t.Errorf("missing %s in %v", want, m)
		}
	}
}
