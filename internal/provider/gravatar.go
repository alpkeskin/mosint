package provider

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// Gravatar reads the public profile tied to an email hash. Only the hash leaves the machine.
type Gravatar struct{}

func (Gravatar) Name() string { return "gravatar" }

func (Gravatar) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	code, body, err := request(ctx, http.MethodGet, gravatarBase+gravatarHash(email), nil, nil)
	if err != nil {
		return nil, err
	}
	if code == http.StatusNotFound {
		return nil, nil
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("http %d", code)
	}

	var p struct {
		DisplayName      string `json:"display_name"`
		ProfileURL       string `json:"profile_url"`
		VerifiedAccounts []struct {
			ServiceLabel string `json:"service_label"`
			URL          string `json:"url"`
			IsHidden     bool   `json:"is_hidden"`
		} `json:"verified_accounts"`
	}
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, err
	}

	seed := graph.NewEntity("email", email)
	profile := graph.NewEntity("public_profile", p.ProfileURL)
	facts := []graph.Fact{{From: seed, To: profile, Rel: "HAS_PROFILE", Source: p.ProfileURL}}
	if p.DisplayName != "" {
		// Self-reported, so a lead and not proof of identity.
		facts = append(facts, graph.Fact{From: profile, To: graph.NewEntity("name", p.DisplayName),
			Rel: "DISPLAYS_NAME", Status: graph.Possible, Source: p.ProfileURL, Note: "self-reported on Gravatar"})
	}
	for _, a := range p.VerifiedAccounts {
		if a.IsHidden || a.URL == "" {
			continue
		}
		acct := graph.NewEntity("public_profile", a.URL)
		facts = append(facts, graph.Fact{From: profile, To: acct,
			Rel: "VERIFIED_ACCOUNT", Source: p.ProfileURL, Note: a.ServiceLabel + " account verified by Gravatar"})
		if u := usernameFromURL(a.URL); u != "" { // feeds the profiles pivot
			facts = append(facts, graph.Fact{From: acct, To: graph.NewEntity("username", u), Rel: "HAS_USERNAME", Source: a.URL})
		}
	}
	return facts, nil
}

var gravatarBase = "https://api.gravatar.com/v3/profiles/" // var so tests can point it at a fake server

// gravatarHash follows Gravatar's rule: hash the trimmed, lowercased address.
// Our normalized email keeps the local part's case, so Matt@ would miss otherwise.
func gravatarHash(email string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email))))
	return hex.EncodeToString(sum[:])
}

// usernameFromURL reads the handle out of profile URLs whose path is the username.
func usernameFromURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch host {
	case "github.com", "gitlab.com", "twitter.com", "x.com", "keybase.io", "instagram.com", "tiktok.com", "dev.to", "medium.com":
		return strings.TrimPrefix(parts[0], "@")
	case "reddit.com":
		if len(parts) == 2 && (parts[0] == "user" || parts[0] == "u") {
			return parts[1]
		}
	}
	return ""
}
