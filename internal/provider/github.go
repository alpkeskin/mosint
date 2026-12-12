package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// GitHub finds accounts that GitHub itself links to commits by this email.
// A commit's author email can be faked, but GitHub only sets author.login when the
// email is verified on that account, so commits without a login are ignored.
type GitHub struct {
	Token string // optional; raises search limit from 10 to 30 requests/min
}

func (GitHub) Name() string { return "github" }

func (g GitHub) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	q := url.QueryEscape("author-email:" + email)
	code, body, err := request(ctx, http.MethodGet, githubAPI+"/search/commits?per_page=30&q="+q, nil, g.headers())
	if err != nil {
		return nil, err
	}
	if code == http.StatusForbidden || code == http.StatusTooManyRequests {
		return nil, errors.New("rate limited (set GITHUB_TOKEN for a higher limit)")
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("http %d", code)
	}

	var r struct {
		Items []struct {
			HTMLURL string `json:"html_url"`
			Author  *struct {
				Login string `json:"login"`
			} `json:"author"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}

	seed := graph.NewEntity("email", email)
	var facts []graph.Fact
	var errs []error
	seen := map[string]bool{}
	for _, it := range r.Items {
		if it.Author == nil || seen[it.Author.Login] {
			continue
		}
		seen[it.Author.Login] = true
		// Same URL shape as Gravatar's verified accounts, so both providers merge into one node.
		profile := graph.NewEntity("public_profile", "https://github.com/"+it.Author.Login)
		facts = append(facts,
			graph.Fact{From: seed, To: profile, Rel: "COMMITS_AS", Source: it.HTMLURL, Note: "GitHub links this commit email to the account"},
			graph.Fact{From: profile, To: graph.NewEntity("username", it.Author.Login), Rel: "HAS_USERNAME", Source: profile.Value},
		)
		if len(seen) <= githubMaxProfiles {
			more, err := g.profile(ctx, profile, it.Author.Login)
			facts = append(facts, more...)
			if err != nil {
				errs = append(errs, err)
			}
		}
	}
	return facts, errors.Join(errs...)
}

func (g GitHub) headers() map[string]string {
	h := map[string]string{"Accept": "application/vnd.github+json"}
	if g.Token != "" {
		h["Authorization"] = "Bearer " + g.Token
	}
	return h
}

const githubMaxProfiles = 3 // each profile costs one call of the 60/hour unauthenticated budget

var githubAPI = "https://api.github.com" // var so tests can point it at a fake server

// profile reads the public fields of an account. They are typed by the owner, so
// name, company and location are leads, while the listed links are observed; the Twitter handle feeds the profiles pivot.
func (g GitHub) profile(ctx context.Context, profile graph.Entity, login string) ([]graph.Fact, error) {
	src := githubAPI + "/users/" + url.PathEscape(login)
	var u struct {
		Name     string `json:"name"`
		Blog     string `json:"blog"`
		Company  string `json:"company"`
		Location string `json:"location"`
		Twitter  string `json:"twitter_username"`
	}
	if err := fetchJSON(ctx, http.MethodGet, src, nil, g.headers(), &u); err != nil {
		return nil, fmt.Errorf("profile %s: %w", login, err)
	}
	self := func(typ, value, rel string) graph.Fact {
		return graph.Fact{From: profile, To: graph.NewEntity(typ, value), Rel: rel, Status: graph.Possible,
			Source: profile.Value, Note: "self-reported on GitHub"}
	}
	var facts []graph.Fact
	if u.Name != "" {
		facts = append(facts, self("name", u.Name, "DISPLAYS_NAME"))
	}
	if u.Company != "" {
		facts = append(facts, self("organization", strings.TrimPrefix(u.Company, "@"), "WORKS_AT"))
	}
	if u.Location != "" {
		facts = append(facts, self("location", u.Location, "LOCATED_IN"))
	}
	if u.Blog != "" {
		facts = append(facts, graph.Fact{From: profile, To: graph.NewEntity("website", u.Blog), Rel: "LINKS_TO",
			Source: profile.Value, Note: "website listed on the GitHub profile"})
	}
	if u.Twitter != "" {
		tw := graph.NewEntity("public_profile", "https://twitter.com/"+u.Twitter)
		facts = append(facts, graph.Fact{From: profile, To: tw, Rel: "LINKS_TO", Source: profile.Value,
			Note: "Twitter account listed on the GitHub profile"},
			graph.Fact{From: tw, To: graph.NewEntity("username", u.Twitter), Rel: "HAS_USERNAME", Source: tw.Value})
	}
	return facts, nil
}
