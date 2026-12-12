package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

const taken, free = "taken@x.io", "free@x.io"

// fakeAccounts answers like each real signup check: taken@x.io is registered, free@x.io is not.
func fakeAccounts(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("User-Agent"), "mosint/") {
			t.Errorf("%s: User-Agent %q", r.URL.Path, r.Header.Get("User-Agent"))
		}
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		email := r.URL.Query().Get("email")
		switch r.URL.Path {
		case "/firefox":
			w.Write([]byte(`{"exists":` + map[bool]string{true: "true", false: "false"}[body["email"] == taken] + `}`))
		case "/twitter":
			if email == taken {
				w.Write([]byte(`{"valid":false,"msg":"Email has already been taken.","taken":true}`))
			} else {
				w.Write([]byte(`{"valid":true,"msg":"Available!","taken":false}`))
			}
		case "/chess":
			if email == taken {
				w.Write([]byte(`{"isEmailAvailable":false,"reason":"Email In Use"}`))
			} else {
				w.Write([]byte(`{"isEmailAvailable":true,"reason":"Email Available"}`))
			}
		case "/lastpass":
			w.Write([]byte(map[bool]string{true: "no", false: "ok"}[r.URL.Query().Get("username") == taken]))
		case "/adobe":
			if r.Header.Get("X-IMS-ClientId") == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if body["username"] == taken {
				w.Write([]byte(`[{"type":"individual","authenticationMethods":[{"id":"password"}]}]`))
			} else {
				w.Write([]byte(`[]`))
			}
		}
	}))
	old := slices.Clone(accountChecks)
	for i := range accountChecks {
		accountChecks[i].url = ts.URL + "/" + accountChecks[i].service
	}
	t.Cleanup(func() { ts.Close(); accountChecks = old })
}

func TestAccountsContract(t *testing.T) {
	fakeAccounts(t)
	ctx := context.Background()

	facts, err := Accounts{}.Investigate(ctx, taken)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range facts {
		if f.Rel != "HAS_ACCOUNT_ON" || f.Status != "" {
			t.Errorf("fact: %+v", f)
		}
		got = append(got, f.To.Value)
	}
	slices.Sort(got)
	if want := []string{"adobe", "chess", "firefox", "lastpass", "twitter"}; !slices.Equal(got, want) {
		t.Errorf("taken: got %v, want %v", got, want)
	}

	if facts, err := (Accounts{}).Investigate(ctx, free); err != nil || len(facts) != 0 {
		t.Errorf("free: %v %v", facts, err)
	}
}

func TestAccountsUnexpectedIsError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/chess":
			w.Write([]byte(`{"isEmailAvailable":false,"reason":"Invalid email"}`))
		case "/lastpass":
			w.Write([]byte(`emailinvalid`))
		default:
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer ts.Close()
	old := slices.Clone(accountChecks)
	defer func() { accountChecks = old }()
	for i := range accountChecks {
		accountChecks[i].url = ts.URL + "/" + accountChecks[i].service
	}
	facts, err := Accounts{}.Investigate(context.Background(), taken)
	if len(facts) != 0 {
		t.Errorf("an unclear answer must not become a fact: %v", facts)
	}
	for _, s := range []string{"firefox", "twitter", "chess", "lastpass", "adobe"} {
		if err == nil || !strings.Contains(err.Error(), s+":") {
			t.Errorf("want an error naming %s, got %v", s, err)
		}
	}
}

func TestProfilesContract(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		exists := strings.Contains(r.URL.String(), "jdoe")
		switch {
		case strings.HasPrefix(r.URL.Path, "/gitlab"):
			w.Write([]byte(map[bool]string{true: `[{"id":1,"username":"jdoe"}]`, false: `[]`}[exists]))
		case strings.HasPrefix(r.URL.Path, "/keybase"):
			w.Write([]byte(map[bool]string{true: `{"status":{"code":0},"them":[{"id":"1"}]}`, false: `{"status":{"code":0},"them":[null]}`}[exists]))
		case strings.HasPrefix(r.URL.Path, "/hackernews"):
			w.Write([]byte(map[bool]string{true: `{"id":"jdoe","karma":1}`, false: `null`}[exists]))
		case strings.HasPrefix(r.URL.Path, "/lichess") && exists:
			w.WriteHeader(http.StatusTooManyRequests)
		case exists:
			w.Write([]byte(`{"login":"jdoe"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()
	old := slices.Clone(profileSites)
	defer func() { profileSites = old }()
	for i := range profileSites {
		profileSites[i].api = ts.URL + "/" + profileSites[i].name + "/%s"
	}
	ctx := context.Background()

	facts, err := Profiles{}.Pivot(ctx, graph.NewEntity("username", "jdoe"))
	if err == nil || !strings.Contains(err.Error(), "lichess: http 429") {
		t.Errorf("lichess 429 should be reported, got %v", err)
	}
	if len(facts) != len(profileSites)-1 {
		t.Errorf("want %d profiles, got %d: %v", len(profileSites)-1, len(facts), facts)
	}
	for _, f := range facts {
		if f.Rel != "SAME_USERNAME_AT" || f.Status != graph.Possible || f.To.Type != "public_profile" {
			t.Errorf("fact: %+v", f)
		}
	}

	if facts, err := (Profiles{}).Pivot(ctx, graph.NewEntity("username", "nobody")); err != nil || len(facts) != 0 {
		t.Errorf("absent everywhere: %v %v", facts, err)
	}
	if facts, _ := (Profiles{}).Pivot(ctx, graph.NewEntity("name", "jdoe")); facts != nil {
		t.Error("only usernames are pivoted")
	}
}
