// Package graph holds the evidence-backed identity graph that every interface returns.
package graph

import (
	"fmt"
	"time"
)

// Relationship statuses.
const (
	Observed = "observed" // a source directly states it
	Possible = "possible" // a lead, not an established fact
)

type Entity struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

type Edge struct {
	From     string   `json:"from"`
	To       string   `json:"to"`
	Type     string   `json:"type"`
	Status   string   `json:"status"`
	Evidence []string `json:"evidence"`
}

type Evidence struct {
	ID         string    `json:"id"`
	Provider   string    `json:"provider"`
	Source     string    `json:"source,omitempty"`
	ObservedAt time.Time `json:"observed_at"`
	Note       string    `json:"note,omitempty"`
}

// Fact is what a provider reports: one edge plus the evidence behind it.
type Fact struct {
	From, To   Entity
	Rel        string
	Status     string
	Source     string
	Note       string
	ObservedAt time.Time // zero means now; set when the answer comes from a cache
}

type Graph struct {
	Seed      string            `json:"seed"`
	ScannedAt time.Time         `json:"scanned_at"`
	Entities  []Entity          `json:"entities"`
	Edges     []Edge            `json:"edges"`
	Evidence  []Evidence        `json:"evidence"`
	Errors    map[string]string `json:"errors,omitempty"`
}

// NewEntity gives entities a deterministic ID so the same value from two providers merges.
func NewEntity(typ, value string) Entity {
	return Entity{ID: typ + ":" + value, Type: typ, Value: value}
}

func New(seed Entity) *Graph {
	g := &Graph{Seed: seed.ID, ScannedAt: time.Now().UTC()}
	g.addEntity(seed)
	return g
}

func (g *Graph) addEntity(e Entity) {
	for _, x := range g.Entities {
		if x.ID == e.ID {
			return
		}
	}
	g.Entities = append(g.Entities, e)
}

// Add merges a provider fact: entities and edges dedupe, evidence always accumulates.
func (g *Graph) Add(provider string, f Fact) {
	g.addEntity(f.From)
	g.addEntity(f.To)
	at := f.ObservedAt
	if at.IsZero() {
		at = time.Now().UTC()
	}
	ev := Evidence{
		ID:         fmt.Sprintf("ev_%d", len(g.Evidence)+1),
		Provider:   provider,
		Source:     f.Source,
		ObservedAt: at,
		Note:       f.Note,
	}
	g.Evidence = append(g.Evidence, ev)
	status := f.Status
	if status == "" {
		status = Observed
	}
	for i, e := range g.Edges {
		if e.From == f.From.ID && e.To == f.To.ID && e.Type == f.Rel {
			g.Edges[i].Evidence = append(e.Evidence, ev.ID)
			if status == Observed { // a direct observation outranks a lead
				g.Edges[i].Status = Observed
			}
			return
		}
	}
	g.Edges = append(g.Edges, Edge{From: f.From.ID, To: f.To.ID, Type: f.Rel, Status: status, Evidence: []string{ev.ID}})
}
