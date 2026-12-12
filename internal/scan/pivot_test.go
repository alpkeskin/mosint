package scan

import (
	"context"
	"errors"
	"testing"

	"github.com/alpkeskin/mosint/v4/internal/graph"
	"github.com/alpkeskin/mosint/v4/internal/provider"
)

type finder struct{}

func (finder) Name() string { return "finder" }
func (finder) Investigate(_ context.Context, email string) ([]graph.Fact, error) {
	seed := graph.NewEntity("email", email)
	var facts []graph.Fact
	for _, u := range []string{"u1", "u2", "u3", "u4", "u5", "u6"} {
		facts = append(facts, graph.Fact{From: seed, To: graph.NewEntity("username", u), Rel: "HAS_USERNAME"})
	}
	return facts, nil
}

type pivoter struct{ calls chan string }

func (pivoter) Name() string                                              { return "pivoter" }
func (pivoter) Investigate(context.Context, string) ([]graph.Fact, error) { return nil, nil }
func (p pivoter) Pivot(_ context.Context, e graph.Entity) ([]graph.Fact, error) {
	p.calls <- e.Value
	if e.Value == "u2" {
		return nil, errors.New("boom")
	}
	return []graph.Fact{{From: e, To: graph.NewEntity("public_profile", "https://x/"+e.Value), Rel: "SAME_USERNAME_AT"}}, nil
}

func TestPivotPass(t *testing.T) {
	p := pivoter{calls: make(chan string, 10)}
	g, err := Run(context.Background(), "a@b.com", []provider.Provider{finder{}, p})
	if err != nil {
		t.Fatal(err)
	}
	close(p.calls)
	n := 0
	for range p.calls {
		n++
	}
	if n != maxPivots {
		t.Errorf("pivoted %d usernames, want cap %d", n, maxPivots)
	}
	for _, e := range g.Entities {
		if e.ID == "public_profile:https://x/u6" {
			t.Error("the cap must keep the first usernames in sorted order, not whichever answered first")
		}
	}
	profiles := 0
	for _, e := range g.Edges {
		if e.Type == "SAME_USERNAME_AT" {
			profiles++
		}
	}
	if profiles != maxPivots-1 || g.Errors["pivoter"] != "boom" {
		t.Errorf("profiles %d, errors %v", profiles, g.Errors)
	}
}

func TestCorroborate(t *testing.T) {
	seed := graph.NewEntity("email", "a@b.com")
	gh := graph.NewEntity("public_profile", "https://github.com/al")
	user := graph.NewEntity("username", "al")
	kb := graph.NewEntity("public_profile", "https://keybase.io/al")
	lx := graph.NewEntity("public_profile", "https://lichess.org/@/al")
	g := graph.New(seed)
	g.Add("github", graph.Fact{From: seed, To: gh, Rel: "COMMITS_AS"})
	g.Add("github", graph.Fact{From: gh, To: user, Rel: "HAS_USERNAME"})
	g.Add("profiles", graph.Fact{From: user, To: kb, Rel: "SAME_USERNAME_AT", Status: graph.Possible})
	g.Add("profiles", graph.Fact{From: kb, To: gh, Rel: "VERIFIED_LINK"})
	g.Add("profiles", graph.Fact{From: user, To: lx, Rel: "SAME_USERNAME_AT", Status: graph.Possible})
	g.Add("profiles", graph.Fact{From: lx, To: graph.NewEntity("public_profile", "https://github.com/other"), Rel: "VERIFIED_LINK"})

	corroborate(g)
	status := map[string]string{}
	for _, e := range g.Edges {
		if e.Type == "SAME_USERNAME_AT" {
			status[e.To] = e.Status
		}
	}
	if status[kb.ID] != graph.Observed {
		t.Errorf("keybase proves the github account the email commits as: want observed, got %s", status[kb.ID])
	}
	if status[lx.ID] != graph.Possible {
		t.Errorf("a link to an unrelated account must not upgrade: got %s", status[lx.ID])
	}
}

func TestCorroborateDistrustsOwnerClaimsAndIgnoresCase(t *testing.T) {
	seed := graph.NewEntity("email", "a@b.com")
	gh := graph.NewEntity("public_profile", "https://github.com/AlKey")
	user := graph.NewEntity("username", "AlKey")
	tw := graph.NewEntity("public_profile", "https://twitter.com/someone")
	kb := graph.NewEntity("public_profile", "https://keybase.io/AlKey")
	dev := graph.NewEntity("public_profile", "https://dev.to/AlKey")
	g := graph.New(seed)
	g.Add("github", graph.Fact{From: seed, To: gh, Rel: "COMMITS_AS"})
	g.Add("github", graph.Fact{From: gh, To: user, Rel: "HAS_USERNAME"})
	g.Add("github", graph.Fact{From: gh, To: tw, Rel: "LINKS_TO"}) // the owner's own claim
	g.Add("profiles", graph.Fact{From: user, To: dev, Rel: "SAME_USERNAME_AT", Status: graph.Possible})
	g.Add("profiles", graph.Fact{From: dev, To: tw, Rel: "VERIFIED_LINK"})
	g.Add("profiles", graph.Fact{From: user, To: kb, Rel: "SAME_USERNAME_AT", Status: graph.Possible})
	g.Add("profiles", graph.Fact{From: kb, To: graph.NewEntity("public_profile", "https://github.com/alkey"), Rel: "VERIFIED_LINK"})

	corroborate(g)
	for _, e := range g.Edges {
		if e.Type != "SAME_USERNAME_AT" {
			continue
		}
		if e.To == dev.ID && e.Status != graph.Possible {
			t.Error("a link to an account the owner merely listed must not upgrade the lead")
		}
		if e.To == kb.ID && e.Status != graph.Observed {
			t.Error("a proof to github.com/alkey must match github.com/AlKey")
		}
	}
}
