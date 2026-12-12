// Package server exposes the scan core over REST (/v1) and MCP (/mcp) on one port.
package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alpkeskin/mosint/v4/internal/export"
	"github.com/alpkeskin/mosint/v4/internal/graph"
	"github.com/alpkeskin/mosint/v4/internal/provider"
	"github.com/alpkeskin/mosint/v4/internal/scan"
	"github.com/alpkeskin/mosint/v4/internal/store"
)

const maxStored = 1000

type Server struct {
	Token     string
	Providers []provider.Provider
	PerMinute int          // scans allowed per minute across all callers; protects paid provider keys
	Store     *store.Store // optional; nil keeps scans in memory only, lost on restart

	mu      sync.Mutex
	scans   map[string]*graph.Graph
	window  time.Time
	counter int
}

func (s *Server) Handler(version string) http.Handler {
	s.scans = map[string]*graph.Graph{}

	m := mcp.NewServer(&mcp.Implementation{Name: "mosint", Version: version}, nil)
	type scanIn struct {
		Email string `json:"email" jsonschema:"the email address to investigate"`
	}
	type scanOut struct {
		ID    string       `json:"id" jsonschema:"pass to get_scan or explain_edge"`
		Graph *graph.Graph `json:"graph"`
	}
	mcp.AddTool(m, &mcp.Tool{
		Name:        "scan_email",
		Description: "Build an evidence-backed graph of public signals for an email. Every edge lists evidence IDs; edges with status 'possible' are leads, not facts.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in scanIn) (*mcp.CallToolResult, scanOut, error) {
		g, id, err := s.scan(ctx, in.Email)
		return nil, scanOut{id, g}, err
	})
	type idIn struct {
		ID string `json:"id" jsonschema:"scan id returned by scan_email"`
	}
	mcp.AddTool(m, &mcp.Tool{
		Name:        "get_scan",
		Description: "Return a stored scan graph by id, without querying providers again.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in idIn) (*mcp.CallToolResult, *graph.Graph, error) {
		g, ok := s.get(in.ID)
		if !ok {
			return nil, nil, store.ErrNotFound
		}
		return nil, g, nil
	})
	type explainIn struct {
		ID   string `json:"id" jsonschema:"scan id returned by scan_email"`
		From string `json:"from" jsonschema:"edge source entity id, e.g. username:torvalds"`
		To   string `json:"to" jsonschema:"edge target entity id, e.g. public_profile:https://keybase.io/torvalds"`
	}
	mcp.AddTool(m, &mcp.Tool{
		Name:        "explain_edge",
		Description: "Explain why a relationship is in the graph: its status, what that status means, and every piece of evidence (provider, source, note) behind it.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in explainIn) (*mcp.CallToolResult, explainOut, error) {
		g, ok := s.get(in.ID)
		if !ok {
			return nil, explainOut{}, store.ErrNotFound
		}
		out := explain(g, in.From, in.To)
		if len(out.Edges) == 0 {
			return nil, out, errors.New("no edge between those entities")
		}
		return nil, out, nil
	})

	mux := http.NewServeMux()
	// Without a timeout the SDK keeps every idle session forever.
	mux.Handle("/mcp", mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return m },
		&mcp.StreamableHTTPOptions{SessionTimeout: 30 * time.Minute}))
	mux.HandleFunc("POST /v1/scan", s.postScan)
	mux.HandleFunc("GET /v1/scans/{id}", s.getScan)
	mux.HandleFunc("GET /v1/scans/{id}/graph.html", s.getScanHTML)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	return s.auth(mux)
}

var errRateLimited = errors.New("rate limit exceeded, try again in a minute")

func (s *Server) scan(ctx context.Context, email string) (*graph.Graph, string, error) {
	if _, err := scan.Normalize(email); err != nil { // a typo must not use up the shared quota
		return nil, "", err
	}
	if !s.allow() {
		return nil, "", errRateLimited
	}
	g, err := scan.Run(ctx, email, s.Providers)
	if err != nil {
		return nil, "", err
	}
	if s.Store != nil {
		id, err := s.Store.Save(g)
		return g, id, err
	}
	id := newID()
	s.mu.Lock()
	if len(s.scans) >= maxStored {
		for k := range s.scans { // evict an arbitrary entry to bound memory
			delete(s.scans, k)
			break
		}
	}
	s.scans[id] = g
	s.mu.Unlock()
	return g, id, nil
}

func (s *Server) allow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.window) > time.Minute {
		s.window, s.counter = time.Now(), 0
	}
	s.counter++
	return s.counter <= s.PerMinute
}

func (s *Server) postScan(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "body must be {\"email\": \"...\"}"})
		return
	}
	g, id, err := s.scan(r.Context(), in.Email)
	switch {
	case errors.Is(err, scan.ErrInvalidEmail):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, errRateLimited):
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": err.Error()})
	case err != nil:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
	default:
		writeJSON(w, http.StatusOK, map[string]any{"id": id, "graph": g})
	}
}

// get finds a scan in the store, or in memory when there is no store.
func (s *Server) get(id string) (*graph.Graph, bool) {
	if s.Store != nil {
		g, err := s.Store.Load(id)
		return g, err == nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.scans[id]
	return g, ok
}

func (s *Server) lookup(w http.ResponseWriter, r *http.Request) (*graph.Graph, bool) {
	g, ok := s.get(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "scan not found"})
	}
	return g, ok
}

func (s *Server) getScan(w http.ResponseWriter, r *http.Request) {
	if g, ok := s.lookup(w, r); ok {
		writeJSON(w, http.StatusOK, g)
	}
}

func (s *Server) getScanHTML(w http.ResponseWriter, r *http.Request) {
	g, ok := s.lookup(w, r)
	if !ok {
		return
	}
	var buf bytes.Buffer // render fully first so a template error never sends half a page
	if err := export.HTML(&buf, g); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

// auth requires "Authorization: Bearer <token>" when a token is set. /healthz stays open for load balancers.
func (s *Server) auth(next http.Handler) http.Handler {
	want := []byte("Bearer " + s.Token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.Token != "" && r.URL.Path != "/healthz" &&
			subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing or invalid bearer token"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

type explainOut struct {
	Edges []explainedEdge `json:"edges"`
}

type explainedEdge struct {
	Type     string           `json:"type"`
	Status   string           `json:"status"`
	Meaning  string           `json:"meaning"`
	Evidence []graph.Evidence `json:"evidence"`
}

var statusMeaning = map[string]string{
	graph.Observed: "a source directly states this",
	graph.Possible: "a lead, not an established fact; do not treat it as proof of identity",
}

// explain returns every edge from one entity to another with the evidence behind it.
func explain(g *graph.Graph, from, to string) explainOut {
	ev := map[string]graph.Evidence{}
	for _, e := range g.Evidence {
		ev[e.ID] = e
	}
	out := explainOut{Edges: []explainedEdge{}}
	for _, e := range g.Edges {
		if e.From != from || e.To != to {
			continue
		}
		x := explainedEdge{Type: e.Type, Status: e.Status, Meaning: statusMeaning[e.Status]}
		for _, id := range e.Evidence {
			x.Evidence = append(x.Evidence, ev[id])
		}
		out.Edges = append(out.Edges, x)
	}
	return out
}
