package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

func TestUsernameFromURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://github.com/al":           "al",
		"https://www.x.com/al/":           "al",
		"https://instagram.com/al":        "al",
		"https://medium.com/@al":          "al",
		"https://reddit.com/user/al":      "al",
		"https://reddit.com/r/golang":     "",
		"https://example.com/al":          "",
		"https://linkedin.com/in/al-1234": "",
	} {
		if got := usernameFromURL(in); got != want {
			t.Errorf("%s: got %q, want %q", in, got, want)
		}
	}
}

func TestGitHubProfile(t *testing.T) {
	fake(t, &githubAPI, "", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/al" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Write([]byte(`{"login":"al","name":"Al B","company":"@acme","location":"Oslo","blog":"https://al.dev","twitter_username":"al_tw"}`))
	})
	profile := graph.NewEntity("public_profile", "https://github.com/al")
	facts, err := GitHub{}.profile(context.Background(), profile, "al")
	if err != nil {
		t.Fatal(err)
	}
	m := edges(facts)
	for key, status := range map[string]string{
		"DISPLAYS_NAME name:Al B":                           graph.Possible,
		"WORKS_AT organization:acme":                        graph.Possible,
		"LOCATED_IN location:Oslo":                          graph.Possible,
		"LINKS_TO website:https://al.dev":                   "",
		"LINKS_TO public_profile:https://twitter.com/al_tw": "",
		"HAS_USERNAME username:al_tw":                       "",
	} {
		f, ok := m[key]
		if !ok || f.Status != status {
			t.Errorf("%s: present %v, status %q, want %q", key, ok, f.Status, status)
		}
	}
	if _, err := (GitHub{}).profile(context.Background(), profile, "missing"); err == nil {
		t.Error("a failed profile call should report an error")
	}
}

func TestRDAP(t *testing.T) {
	body := []byte(`{"events":[{"eventAction":"registration","eventDate":"2026-11-30T10:00:00Z"},
		{"eventAction":"expiration","eventDate":"2027-11-30T10:00:00Z"}],
		"entities":[{"roles":["registrar"],"vcardArray":["vcard",[["version",{},"text","4.0"],["fn",{},"text","Gandi SAS"]]]}]}`)
	now := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	facts, err := parseRDAP("new.io", "src", body, now)
	if err != nil {
		t.Fatal(err)
	}
	m := edges(facts)
	if f := m["REGISTERED_WITH registrar:Gandi SAS"]; f.Note != "registered 2026-11-30 (11 days ago)" {
		t.Errorf("registrar note: %q", f.Note)
	}
	if _, ok := m["HAS_TRAIT trait:new-domain"]; !ok {
		t.Error("an 11 day old domain should be flagged new")
	}
	facts, _ = parseRDAP("old.io", "src", body, now.AddDate(1, 0, 0))
	if _, ok := edges(facts)["HAS_TRAIT trait:new-domain"]; ok {
		t.Error("a year-old domain is not new")
	}
	if facts, _ := (RDAP{}).Investigate(context.Background(), "a@gmail.com"); facts != nil {
		t.Error("free providers are skipped")
	}
}

func TestEveryProviderHasDisclosureAndCanary(t *testing.T) {
	for _, p := range append(Default(), Enumerate()...) {
		if d, ok := Disclosures[p.Name()]; !ok || d.Sends == "" || d.To == "" {
			t.Errorf("provider %q has no disclosure", p.Name())
		}
		if _, ok := canaries[p.Name()]; !ok {
			t.Errorf("provider %q has no canary for doctor", p.Name())
		}
	}
}

func TestGravatarHashIgnoresCase(t *testing.T) {
	var got []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.Path)
		if !strings.HasPrefix(r.Header.Get("User-Agent"), "mosint/") {
			t.Errorf("User-Agent %q", r.Header.Get("User-Agent"))
		}
		w.Write([]byte(`{"profile_url":"https://gravatar.com/m"}`))
	}))
	defer ts.Close()
	defer func(b string) { gravatarBase = b }(gravatarBase)
	gravatarBase = ts.URL + "/"
	for _, e := range []string{"Matt@mullenweg.com", "matt@mullenweg.com"} {
		if facts, err := (Gravatar{}).Investigate(context.Background(), e); err != nil || len(facts) == 0 {
			t.Fatalf("%s: %v %v", e, facts, err)
		}
	}
	if len(got) != 2 || got[0] != got[1] { // Gravatar hashes the lowercased address
		t.Fatalf("case changed the hash: %v", got)
	}
}
