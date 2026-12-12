package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// Pivot is a provider that also runs on entities the email pass found.
type Pivot interface {
	Provider
	Pivot(ctx context.Context, e graph.Entity) ([]graph.Fact, error)
}

// Profiles looks for the same username on public profile pages (no signup or
// login flows). A matching username is a lead, not proof it is the same person.
type Profiles struct{}

func (Profiles) Name() string { return "profiles" }

// Investigate does nothing: Profiles only works on usernames other providers found.
func (Profiles) Investigate(context.Context, string) ([]graph.Fact, error) { return nil, nil }

type profileSite struct {
	name    string
	api     string // %s is the username
	profile string // %s is the username
	absent  func(body string) bool
	links   func(body []byte) []link // verified links to other accounts, used for cross-referencing
}

type link struct{ url, note string }

func exactly(s string) func(string) bool {
	return func(b string) bool { return strings.TrimSpace(b) == s }
}

// Each site was verified live with an existing and a random username. A 404 always means absent.
// GitHub is left out: usernames come from the GitHub provider, and its unauthenticated
// user API allows only 60 requests an hour.
var profileSites = []profileSite{
	{"gitlab", "https://gitlab.com/api/v4/users?username=%s", "https://gitlab.com/%s", exactly("[]"), nil},
	{"keybase", "https://keybase.io/_/api/1.0/user/lookup.json?fields=basics,proofs_summary&usernames=%s", "https://keybase.io/%s",
		func(b string) bool { return strings.Contains(b, `"them":[null]`) }, keybaseLinks},
	{"dockerhub", "https://hub.docker.com/v2/users/%s", "https://hub.docker.com/u/%s", nil, nil},
	{"devto", "https://dev.to/api/users/by_username?url=%s", "https://dev.to/%s", nil, devtoLinks},
	{"hackernews", "https://hacker-news.firebaseio.com/v0/user/%s.json", "https://news.ycombinator.com/user?id=%s", exactly("null"), nil},
	{"chess", "https://api.chess.com/pub/player/%s", "https://www.chess.com/member/%s", nil, nil},
	{"lichess", "https://lichess.org/api/user/%s", "https://lichess.org/@/%s", nil, nil},
}

func (Profiles) Pivot(ctx context.Context, e graph.Entity) ([]graph.Fact, error) {
	if e.Type != "username" {
		return nil, nil
	}
	name := url.PathEscape(e.Value)
	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		facts []graph.Fact
		errs  []error
	)
	for _, s := range profileSites {
		wg.Go(func() {
			api := fmt.Sprintf(s.api, name)
			code, body, err := request(ctx, "GET", api, nil, nil)
			found := code == 200 && (s.absent == nil || !s.absent(string(body)))
			if err == nil && code != 200 && code != 404 {
				err = fmt.Errorf("http %d", code)
			}
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err != nil:
				errs = append(errs, fmt.Errorf("%s: %w", s.name, err))
			case found:
				profile := graph.NewEntity("public_profile", fmt.Sprintf(s.profile, name))
				facts = append(facts, graph.Fact{From: e, To: profile,
					Rel: "SAME_USERNAME_AT", Status: graph.Possible, Source: api,
					Note: "an account with this username exists on " + s.name + "; it may belong to someone else"})
				if s.links != nil {
					for _, l := range s.links(body) {
						facts = append(facts, graph.Fact{From: profile, To: graph.NewEntity("public_profile", l.url),
							Rel: "VERIFIED_LINK", Source: api, Note: l.note})
					}
				}
			}
		})
	}
	wg.Wait()
	return facts, errors.Join(errs...)
}

// keybaseLinks returns accounts the Keybase user proved with a signed post; state 1 means the proof checks out.
func keybaseLinks(body []byte) []link {
	var r struct {
		Them []*struct {
			Proofs struct {
				All []struct {
					Type  string `json:"proof_type"`
					URL   string `json:"service_url"`
					State int    `json:"state"`
				} `json:"all"`
			} `json:"proofs_summary"`
		} `json:"them"`
	}
	if json.Unmarshal(body, &r) != nil || len(r.Them) == 0 || r.Them[0] == nil {
		return nil
	}
	var out []link
	for _, p := range r.Them[0].Proofs.All {
		if p.State == 1 && p.URL != "" {
			out = append(out, link{p.URL, "Keybase cryptographic proof (" + p.Type + ")"})
		}
	}
	return out
}

// devtoLinks returns the GitHub and Twitter accounts dev.to knows from OAuth sign-in, not self-typed fields.
func devtoLinks(body []byte) []link {
	var r struct {
		GitHub  string `json:"github_username"`
		Twitter string `json:"twitter_username"`
	}
	if json.Unmarshal(body, &r) != nil {
		return nil
	}
	var out []link
	if r.GitHub != "" {
		out = append(out, link{"https://github.com/" + r.GitHub, "connected via GitHub sign-in on dev.to"})
	}
	if r.Twitter != "" {
		out = append(out, link{"https://twitter.com/" + r.Twitter, "connected via Twitter sign-in on dev.to"})
	}
	return out
}
