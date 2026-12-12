package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alpkeskin/mosint/v4/internal/graph"
	"github.com/alpkeskin/mosint/v4/internal/provider"
	"github.com/alpkeskin/mosint/v4/internal/store"
)

// stepProvider reports more facts on each call, like a breach appearing between scans.
type stepProvider struct{ calls *int }

func (stepProvider) Name() string { return "step" }
func (p stepProvider) Investigate(_ context.Context, email string) ([]graph.Fact, error) {
	*p.calls++
	seed := graph.NewEntity("email", email)
	facts := []graph.Fact{{From: seed, To: graph.NewEntity("domain", "b.com"), Rel: "USES_DOMAIN"}}
	if *p.calls >= 3 {
		facts = append(facts, graph.Fact{From: seed, To: graph.NewEntity("exposure", "infostealer-log"), Rel: "EXPOSED_IN"})
	}
	return facts, nil
}

func TestMonitorOnce(t *testing.T) {
	var hooks []map[string]any
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		hooks = append(hooks, body)
	}))
	defer hook.Close()
	calls := 0
	ps := []provider.Provider{stepProvider{&calls}}
	st := &store.Store{Dir: t.TempDir()}
	ctx := context.Background()

	for i, want := range []string{"baseline saved", "no changes", "+ email:a@b.com  EXPOSED_IN →  exposure:infostealer-log"} {
		var out bytes.Buffer
		if err := monitorOnce(ctx, "a@b.com", ps, st, hook.URL, &out); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), want) {
			t.Errorf("run %d: want %q in %q", i+1, want, out.String())
		}
	}
	if len(hooks) != 1 || hooks[0]["email"] != "a@b.com" {
		t.Errorf("webhook should fire once, on the change: %v", hooks)
	}
}

func TestOptionsFilter(t *testing.T) {
	o := &options{only: "dns, verify", noCache: true}
	var names []string
	for _, p := range o.providers() {
		names = append(names, p.Name())
	}
	if strings.Join(names, ",") != "dns,verify" {
		t.Errorf("--only: %v", names)
	}
	o = &options{skip: "breach", enumerate: true, noCache: true}
	for _, p := range o.providers() {
		if p.Name() == "breach" {
			t.Error("--skip breach still runs breach")
		}
	}
}

// scriptProvider plays back one answer per call: nil means it errored that time.
type scriptProvider struct {
	calls  *int
	script []bool
}

func (scriptProvider) Name() string { return "breach" }
func (p scriptProvider) Investigate(_ context.Context, email string) ([]graph.Fact, error) {
	ok := p.script[*p.calls]
	*p.calls++
	if !ok {
		return nil, errors.New("http 429")
	}
	return []graph.Fact{{From: graph.NewEntity("email", email), To: graph.NewEntity("exposure", "leaked-credentials"),
		Rel: "EXPOSED_IN", Note: "appears 1 time(s)"}}, nil
}

func TestMonitorSurvivesProviderFailure(t *testing.T) {
	var hooks int
	hook := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hooks++ }))
	defer hook.Close()
	calls := 0
	ps := []provider.Provider{scriptProvider{&calls, []bool{true, false, false, true}}}
	st := &store.Store{Dir: t.TempDir()}

	want := []struct{ has, hasNot string }{
		{"baseline saved", ""},
		{"! breach: http 429", "not seen"},   // first failure alerts, without a false "not seen"
		{"still failing", ": changes since"}, // a persistent failure is shown, not silent
		{"no changes", "+ email:a@b.com"},    // recovery is not a "new" leak
	}
	for i, w := range want {
		var out bytes.Buffer
		if err := monitorOnce(context.Background(), "a@b.com", ps, st, hook.URL, &out); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), w.has) || (w.hasNot != "" && strings.Contains(out.String(), w.hasNot)) {
			t.Errorf("run %d: want %q and not %q in:\n%s", i+1, w.has, w.hasNot, out.String())
		}
	}
	if hooks != 1 {
		t.Errorf("webhook fired %d times, want 1 (on the first failure only)", hooks)
	}
	// mosint diff <email> must agree with monitor: the recovery is no change.
	ids, _ := st.History("email:a@b.com")
	base, err := baseline(st, ids[:len(ids)-1])
	if err != nil {
		t.Fatal(err)
	}
	cur, _ := st.Load(ids[len(ids)-1])
	if d := graph.Compare(base, cur); len(d.Added) != 0 {
		t.Errorf("diff reports the recovered source as new: %v", d.Added)
	}
}
