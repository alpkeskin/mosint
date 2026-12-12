package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// Accounts asks services' public signup checks whether the address is already
// registered. Opt-in only (--enumerate): it is off in Default(). It never uses
// password-reset flows, which would email the target, and never submits a password.
type Accounts struct{}

func (Accounts) Name() string { return "accounts" }

// Enumerate returns the opt-in providers that check the email against services directly.
func Enumerate() []Provider { return []Provider{Accounts{}} }

type accountCheck struct {
	service string // matches EmailRep's profile names so evidence merges onto one edge
	url     string
	check   func(ctx context.Context, url, email string) (bool, error)
}

// Each check was verified live against a known-registered and a random address.
var accountChecks = []accountCheck{
	{"firefox", "https://api.accounts.firefox.com/v1/account/status", func(ctx context.Context, u, email string) (bool, error) {
		var b struct {
			Exists *bool `json:"exists"`
		}
		if err := fetchJSON(ctx, http.MethodPost, u, map[string]string{"email": email}, nil, &b); err != nil {
			return false, err
		}
		if b.Exists == nil {
			return false, errors.New("unexpected response")
		}
		return *b.Exists, nil
	}},
	{"twitter", "https://api.twitter.com/i/users/email_available.json", func(ctx context.Context, u, email string) (bool, error) {
		var b struct {
			Taken *bool `json:"taken"`
		}
		if err := fetchJSON(ctx, http.MethodGet, u+"?email="+url.QueryEscape(email), nil, nil, &b); err != nil {
			return false, err
		}
		if b.Taken == nil {
			return false, errors.New("unexpected response")
		}
		return *b.Taken, nil
	}},
	{"chess", "https://www.chess.com/callback/email/available", func(ctx context.Context, u, email string) (bool, error) {
		var b struct {
			Available bool   `json:"isEmailAvailable"`
			Reason    string `json:"reason"`
		}
		if err := fetchJSON(ctx, http.MethodGet, u+"?email="+url.QueryEscape(email), nil, nil, &b); err != nil {
			return false, err
		}
		if !b.Available && b.Reason != "Email In Use" { // e.g. rejected as invalid: not an answer
			return false, errors.New("unexpected response: " + b.Reason)
		}
		return !b.Available, nil
	}},
	{"lastpass", "https://lastpass.com/create_account.php", func(ctx context.Context, u, email string) (bool, error) {
		body, err := fetch(ctx, http.MethodGet, u+"?check=avail&skipcontent=1&mistype=1&username="+url.QueryEscape(email), nil, nil)
		if err != nil {
			return false, err
		}
		switch strings.TrimSpace(string(body)) {
		case "no":
			return true, nil
		case "ok":
			return false, nil
		}
		return false, errors.New("unexpected response")
	}},
	{"adobe", "https://auth.services.adobe.com/signin/v2/users/accounts", func(ctx context.Context, u, email string) (bool, error) {
		var accts []json.RawMessage
		err := fetchJSON(ctx, http.MethodPost, u, map[string]string{"username": email},
			map[string]string{"X-IMS-ClientId": "adobedotcom2"}, &accts)
		return len(accts) > 0, err
	}},
}

func (Accounts) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	seed := graph.NewEntity("email", email)
	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		facts []graph.Fact
		errs  []error
	)
	for _, c := range accountChecks {
		wg.Go(func() {
			found, err := c.check(ctx, c.url, email)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err != nil:
				errs = append(errs, fmt.Errorf("%s: %w", c.service, err))
			case found:
				facts = append(facts, graph.Fact{From: seed, To: graph.NewEntity("service", c.service), Rel: "HAS_ACCOUNT_ON",
					Source: c.url, Note: "the service's signup check reports this address is already registered"})
			}
		})
	}
	wg.Wait()
	return facts, errors.Join(errs...)
}
