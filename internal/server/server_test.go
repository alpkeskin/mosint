package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alpkeskin/mosint/v4/internal/graph"
	"github.com/alpkeskin/mosint/v4/internal/provider"
	"github.com/alpkeskin/mosint/v4/internal/store"
)

type fakeProvider struct{}

func (fakeProvider) Name() string { return "fake" }
func (fakeProvider) Investigate(_ context.Context, email string) ([]graph.Fact, error) {
	return []graph.Fact{{From: graph.NewEntity("email", email), To: graph.NewEntity("username", "u"), Rel: "HAS_USERNAME"}}, nil
}

func TestScanThenHTML(t *testing.T) {
	s := &Server{Token: "t", Providers: []provider.Provider{fakeProvider{}}, PerMinute: 10}
	ts := httptest.NewServer(s.Handler("test"))
	defer ts.Close()

	do := func(method, path, body, token string) *http.Response {
		req, _ := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	if r := do("POST", "/v1/scan", `{"email":"a@b.com"}`, ""); r.StatusCode != 401 {
		t.Fatalf("no token: status %d, want 401", r.StatusCode)
	}
	r := do("POST", "/v1/scan", `{"email":"a@b.com"}`, "t")
	var out struct{ ID string }
	json.NewDecoder(r.Body).Decode(&out)
	if r.StatusCode != 200 || out.ID == "" {
		t.Fatalf("scan: status %d id %q", r.StatusCode, out.ID)
	}

	if r := do("GET", "/v1/scans/"+out.ID+"/graph.html", "", ""); r.StatusCode != 401 {
		t.Fatalf("html without token: status %d, want 401", r.StatusCode)
	}
	r = do("GET", "/v1/scans/"+out.ID+"/graph.html", "", "t")
	if r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("html: status %d type %q", r.StatusCode, r.Header.Get("Content-Type"))
	}
	if r := do("GET", "/v1/scans/nope/graph.html", "", "t"); r.StatusCode != 404 {
		t.Fatalf("unknown id: status %d, want 404", r.StatusCode)
	}
}

func TestStoreSurvivesRestart(t *testing.T) {
	st := &store.Store{Dir: t.TempDir()}
	s1 := &Server{Providers: []provider.Provider{fakeProvider{}}, PerMinute: 10, Store: st}
	ts1 := httptest.NewServer(s1.Handler("test"))
	r, err := http.Post(ts1.URL+"/v1/scan", "application/json", strings.NewReader(`{"email":"a@b.com"}`))
	if err != nil {
		t.Fatal(err)
	}
	var out struct{ ID string }
	json.NewDecoder(r.Body).Decode(&out)
	ts1.Close()

	s2 := &Server{PerMinute: 10, Store: st} // a fresh process reading the same directory
	ts2 := httptest.NewServer(s2.Handler("test"))
	defer ts2.Close()
	r, err = http.Get(ts2.URL + "/v1/scans/" + out.ID)
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("after restart: %v %v", r.StatusCode, err)
	}
}

func TestExplain(t *testing.T) {
	seed := graph.NewEntity("email", "a@b.com")
	u := graph.NewEntity("username", "u")
	g := graph.New(seed)
	g.Add("fake", graph.Fact{From: seed, To: u, Rel: "HAS_USERNAME", Status: graph.Possible, Source: "src", Note: "why"})
	out := explain(g, seed.ID, u.ID)
	if len(out.Edges) != 1 || out.Edges[0].Evidence[0].Note != "why" || out.Edges[0].Meaning != statusMeaning[graph.Possible] {
		t.Errorf("explain: %+v", out)
	}
	if len(explain(g, u.ID, seed.ID).Edges) != 0 {
		t.Error("edges are directed")
	}
}

func TestRateLimit(t *testing.T) {
	s := &Server{Providers: []provider.Provider{fakeProvider{}}, PerMinute: 2}
	ts := httptest.NewServer(s.Handler("test"))
	defer ts.Close()
	post := func(email string) int {
		r, err := http.Post(ts.URL+"/v1/scan", "application/json", strings.NewReader(`{"email":"`+email+`"}`))
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r.StatusCode
	}
	if c := post("not-an-email"); c != 400 {
		t.Fatalf("invalid email: %d, want 400", c)
	}
	// The invalid request above must not have used up quota: two scans still pass.
	for i, want := range []int{200, 200, 429} {
		if c := post("a@b.com"); c != want {
			t.Errorf("scan %d: %d, want %d", i+1, c, want)
		}
	}
}
