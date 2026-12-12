package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Fake server follows the documented HIBP v3 contract:
// GET /api/v3/breachedaccount/{account}?truncateResponse=false with hibp-api-key and User-Agent;
// 200 = JSON array of breaches, 404 = not pwned, 401 = bad key.
func TestHIBPContract(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("hibp-api-key") != "k" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Header.Get("User-Agent") == "" || r.URL.Query().Get("truncateResponse") != "false" {
			t.Errorf("bad request: UA %q query %q", r.Header.Get("User-Agent"), r.URL.RawQuery)
		}
		switch strings.TrimPrefix(r.URL.Path, "/api/v3/breachedaccount/") {
		case "pwned@x.com":
			w.Write([]byte(`[{"Name":"Adobe","Title":"Adobe","BreachDate":"2013-10-04","PwnCount":152445165,
				"DataClasses":["Email addresses","Password hints","Passwords","Usernames"],"IsVerified":true},
				{"Name":"Dropbox","BreachDate":"2012-07-01","DataClasses":[]}]`))
		case "garbage@x.com":
			w.Write([]byte(`<html>`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()
	old := hibpBase
	hibpBase = ts.URL + "/api/v3/breachedaccount/"
	defer func() { hibpBase = old }()
	ctx := context.Background()

	facts, err := HIBP{Key: "k"}.Investigate(ctx, "pwned@x.com")
	if err != nil || len(facts) != 2 {
		t.Fatalf("pwned: %d facts, err %v", len(facts), err)
	}
	f := facts[0]
	if f.Rel != "EXPOSED_IN" || f.To.Type != "breach" || f.To.Value != "Adobe" ||
		f.Note != "2013-10-04; exposed: Email addresses, Password hints, Passwords, Usernames" {
		t.Errorf("fact: %+v", f)
	}
	if facts[1].Note != "2012-07-01" {
		t.Errorf("no data classes: note %q", facts[1].Note)
	}

	if facts, err := (HIBP{Key: "k"}).Investigate(ctx, "clean@x.com"); err != nil || len(facts) != 0 {
		t.Errorf("404 should mean nothing found: %v %v", facts, err)
	}
	if _, err := (HIBP{Key: "bad"}).Investigate(ctx, "pwned@x.com"); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("bad key should error with 401, got %v", err)
	}
	if _, err := (HIBP{Key: "k"}).Investigate(ctx, "garbage@x.com"); err == nil {
		t.Error("non-JSON body should error")
	}

	hibpBase = "http://127.0.0.1:1/" // must not be contacted without a key
	if facts, err := (HIBP{}).Investigate(ctx, "pwned@x.com"); err != nil || facts != nil {
		t.Errorf("no key should be silent: %v %v", facts, err)
	}
}
