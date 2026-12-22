package provider

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// Fake server follows LeakCheck's documented contract (docs.leakcheck.io):
// public: GET /public?check=, 200 always, success=false + "Not found" when clean.
// v2: GET /v2/query/{email}?type=email with X-API-Key; one row per record, errors as {"error":...}.
func TestLeakCheckContract(t *testing.T) {
	fake(t, &leakcheckBase, "", func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("User-Agent"), "mosint/") {
			t.Errorf("User-Agent %q", r.Header.Get("User-Agent"))
		}
		if r.URL.Path == "/public" {
			if r.Header.Get("X-API-Key") != "" {
				t.Error("public endpoint must not get a key")
			}
			switch r.URL.Query().Get("check") {
			case "pwned@x.com":
				w.Write([]byte(`{"success":true,"found":3,"fields":["username","password"],
					"sources":[{"name":"Evony.com","date":"2016-07"},{"name":"Gamevn.com","date":""}]}`))
			case "bad@x.com":
				w.Write([]byte(`{"success":false,"error":"Invalid characters in query"}`))
			default:
				w.Write([]byte(`{"success": false, "error": "Not found"}`))
			}
			return
		}
		if r.URL.Query().Get("type") != "email" {
			t.Errorf("type %q", r.URL.Query().Get("type"))
		}
		switch r.Header.Get("X-API-Key") {
		case "k":
		case "spent":
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte(`{"success":false,"error":"Limit reached"}`))
			return
		default:
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"success":false,"error":"Invalid X-API-Key"}`))
			return
		}
		switch strings.TrimPrefix(r.URL.Path, "/v2/query/") {
		case "pwned@x.com":
			w.Write([]byte(`{"success":true,"found":3,"quota":400,"result":[
				{"email":"pwned@x.com","password":"hunter2","username":"pw","fields":["username","password"],
				 "source":{"name":"Evony.com","breach_date":"2016-07","unverified":0,"passwordless":0,"compilation":0}},
				{"email":"pwned@x.com","first_name":"Pat","fields":["first_name","password"],
				 "source":{"name":"Evony.com","breach_date":"2016-07"}},
				{"email":"pwned@x.com","password":"s3cret","fields":["password","origin"],
				 "source":{"name":"Stealer Logs","breach_date":"","collected":"2024-05-02"}}]}`))
		case "huge@x.com":
			w.Write([]byte(`{"success":true,"result":[{"fields":["pass`)) // cut off, as the 1 MiB cap does
		default:
			w.Write([]byte(`{"success": true, "found": 0, "quota": 400, "result": []}`))
		}
	})
	ctx := context.Background()

	facts, err := LeakCheck{}.Investigate(ctx, "pwned@x.com")
	if err != nil || len(facts) != 2 {
		t.Fatalf("public: %d facts, err %v", len(facts), err)
	}
	m := edges(facts)
	if f := m["EXPOSED_IN breach:Evony.com"]; f.Note != "2016-07; exposed across all its breaches: username, password" ||
		f.Source != "https://leakcheck.io/?from=gh_mosint" {
		t.Errorf("public fact: %+v", f)
	}
	if f := m["EXPOSED_IN breach:Gamevn.com"]; !strings.HasPrefix(f.Note, "exposed ") {
		t.Errorf("undated breach note: %q", f.Note)
	}
	if facts, err := (LeakCheck{}).Investigate(ctx, "clean@x.com"); err != nil || len(facts) != 0 {
		t.Errorf("public not found should be empty: %v %v", facts, err)
	}
	if _, err := (LeakCheck{}).Investigate(ctx, "bad@x.com"); err == nil || !strings.Contains(err.Error(), "Invalid characters") {
		t.Errorf("rejected query should error: %v", err)
	}

	facts, err = LeakCheck{Key: "k"}.Investigate(ctx, "pwned@x.com")
	if err != nil || len(facts) != 2 {
		t.Fatalf("v2: %d facts, err %v", len(facts), err)
	}
	m = edges(facts)
	if f := m["EXPOSED_IN breach:Evony.com"]; f.Note != "2016-07; exposed first_name, password, username" {
		t.Errorf("rows of one breach should merge: %q", f.Note)
	}
	if f := m["EXPOSED_IN breach:Stealer Logs"]; f.Note != "infostealer log collected 2024-05-02; exposed origin, password" {
		t.Errorf("stealer note: %q", f.Note)
	}
	for _, f := range facts {
		if strings.Contains(f.Note, "hunter2") || strings.Contains(f.Note, "s3cret") || strings.Contains(f.Note, "Pat") {
			t.Errorf("leaked value reached the graph: %q", f.Note)
		}
	}
	if facts, err := (LeakCheck{Key: "k"}).Investigate(ctx, "clean@x.com"); err != nil || len(facts) != 0 {
		t.Errorf("v2 not found should be empty: %v %v", facts, err)
	}
	if facts, err := (LeakCheck{Key: "k"}).Investigate(ctx, "huge@x.com"); err != nil || len(facts) != 0 {
		t.Errorf("cut-off body should fall back to public (clean here): %v %v", facts, err)
	}
	_, err = LeakCheck{Key: "SECRETKEY"}.Investigate(ctx, "pwned@x.com")
	if err == nil || !strings.Contains(err.Error(), "401") || strings.Contains(err.Error(), "SECRETKEY") {
		t.Errorf("bad key should error with 401 and hide the key: %v", err)
	}
	if _, err := (LeakCheck{Key: "spent"}).Investigate(ctx, "pwned@x.com"); err == nil || !strings.Contains(err.Error(), "Limit reached") {
		t.Errorf("quota error should carry LeakCheck's reason: %v", err)
	}
}
