// Package provider defines the contract every data source implements.
package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

type Provider interface {
	Name() string
	// Investigate returns facts about the email. An empty result with nil error means "nothing found".
	Investigate(ctx context.Context, email string) ([]graph.Fact, error)
}

// Default is the provider set every install gets. All work without keys; env keys raise limits.
func Default() []Provider {
	return []Provider{
		Gravatar{}, DNS{}, PGP{}, GitHub{Token: os.Getenv("GITHUB_TOKEN")},
		Breach{}, Infostealer{}, Verify{}, IPAPI{}, RDAP{}, Profiles{},
		HIBP{Key: os.Getenv("HIBP_API_KEY")}, Hunter{Key: os.Getenv("HUNTER_API_KEY")},
		EmailRep{Key: os.Getenv("EMAILREP_API_KEY")}, LeakCheck{Key: os.Getenv("LEAKCHECK_API_KEY")},
		Netlas{Key: os.Getenv("NETLAS_API_KEY")},
	}
}

// fetch returns the body of a 2xx response; anything else is an error.
func fetch(ctx context.Context, method, u string, jsonBody any, headers map[string]string) ([]byte, error) {
	code, body, err := request(ctx, method, u, jsonBody, headers)
	if err == nil && code/100 != 2 {
		err = fmt.Errorf("http %d", code)
	}
	return body, err
}

// UserAgent names mosint and its version on every request; main sets the version.
var UserAgent = "mosint/dev"

// request does one call with mosint's own User-Agent (never a browser one) and returns status and body.
func request(ctx context.Context, method, u string, jsonBody any, headers map[string]string) (int, []byte, error) {
	var rd io.Reader
	if jsonBody != nil {
		b, err := json.Marshal(jsonBody)
		if err != nil {
			return 0, nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	if jsonBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, body, err
}

func fetchJSON(ctx context.Context, method, u string, jsonBody any, headers map[string]string, out any) error {
	body, err := fetch(ctx, method, u, jsonBody, headers)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, out)
}
