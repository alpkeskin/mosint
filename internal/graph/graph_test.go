package graph

import "testing"

func TestAddMergesEntitiesAndEdges(t *testing.T) {
	email := NewEntity("email", "a@b.com")
	user := NewEntity("username", "ab")
	g := New(email)
	g.Add("p1", Fact{From: email, To: user, Rel: "HAS_USERNAME"})
	g.Add("p2", Fact{From: email, To: user, Rel: "HAS_USERNAME"})

	if len(g.Entities) != 2 {
		t.Fatalf("entities = %d, want 2", len(g.Entities))
	}
	if len(g.Edges) != 1 || len(g.Edges[0].Evidence) != 2 {
		t.Fatalf("want 1 edge with 2 evidence, got %+v", g.Edges)
	}
	if g.Edges[0].Status != Observed {
		t.Fatalf("status = %s, want observed", g.Edges[0].Status)
	}

	g.Add("p3", Fact{From: email, To: user, Rel: "HAS_USERNAME", Status: Possible})
	if g.Edges[0].Status != Observed {
		t.Fatalf("a weaker lead must not downgrade an observation, got %s", g.Edges[0].Status)
	}
}

func TestCompare(t *testing.T) {
	seed := NewEntity("email", "a@b.com")
	old, cur := New(seed), New(seed)
	kb := NewEntity("public_profile", "https://keybase.io/a")
	old.Add("p", Fact{From: seed, To: kb, Rel: "SAME_USERNAME_AT", Status: Possible})
	old.Add("p", Fact{From: seed, To: NewEntity("domain", "b.com"), Rel: "USES_DOMAIN"})
	cur.Add("p", Fact{From: seed, To: kb, Rel: "SAME_USERNAME_AT"})
	cur.Add("p", Fact{From: seed, To: NewEntity("exposure", "infostealer-log"), Rel: "EXPOSED_IN"})
	cur.Errors = map[string]string{"dns": "timeout"}

	d := Compare(old, cur)
	if len(d.Added) != 1 || d.Added[0].Type != "EXPOSED_IN" {
		t.Errorf("added: %+v", d.Added)
	}
	if len(d.NotSeen) != 1 || d.NotSeen[0].Type != "USES_DOMAIN" {
		t.Errorf("not seen: %+v", d.NotSeen)
	}
	if len(d.StatusChanged) != 1 || d.StatusChanged[0].Was != Possible || d.StatusChanged[0].Edge.Status != Observed {
		t.Errorf("status: %+v", d.StatusChanged)
	}
	if d.NewErrors["dns"] != "timeout" || d.Empty() {
		t.Errorf("errors %v empty %v", d.NewErrors, d.Empty())
	}
	if !Compare(cur, cur).Empty() {
		t.Error("a scan compared with itself must be empty")
	}
}

func TestCompareIgnoresIPsAndSeesExposureChanges(t *testing.T) {
	seed := NewEntity("email", "a@gmail.com")
	dom := NewEntity("domain", "gmail.com")
	exp := NewEntity("exposure", "infostealer-log")
	scan := func(ip, note string) *Graph {
		g := New(seed)
		g.Add("dns", Fact{From: dom, To: NewEntity("ip", ip), Rel: "RESOLVES_TO"})
		g.Add("ipapi", Fact{From: NewEntity("ip", ip), To: NewEntity("network", "AS15169 Google"), Rel: "HOSTED_BY"})
		g.Add("infostealer", Fact{From: seed, To: exp, Rel: "EXPOSED_IN", Note: note})
		return g
	}
	d := Compare(scan("1.1.1.1", "found in 5 logs"), scan("2.2.2.2", "found in 5 logs"))
	if !d.Empty() {
		t.Errorf("a rotated IP alone must not count as a change: %+v", d)
	}
	d = Compare(scan("1.1.1.1", "found in 5 logs"), scan("1.1.1.1", "found in 6 logs"))
	if len(d.Exposure) != 1 || d.Exposure[0].Was != "found in 5 logs" || d.Exposure[0].Now != "found in 6 logs" {
		t.Errorf("a new infostealer log must be reported: %+v", d)
	}
}

func TestComparePartialFailureIsNotNew(t *testing.T) {
	seed := NewEntity("email", "a@b.com")
	old := New(seed)
	cur := New(seed)
	cur.Add("accounts", Fact{From: seed, To: NewEntity("service", "firefox"), Rel: "HAS_ACCOUNT_ON"})
	cur.Errors = map[string]string{"accounts": "lastpass: http 429", "breach": "http 429"}
	d := Compare(old, cur)
	if _, ok := d.NewErrors["accounts"]; ok {
		t.Error("accounts still answered; one failed site must not alert")
	}
	if _, ok := d.NewErrors["breach"]; !ok {
		t.Error("breach answered nothing; that failure must alert")
	}
}
