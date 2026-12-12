// Package store keeps scan snapshots on disk as one JSON file per scan.
// Files hold investigation results, so the directory is private (0700/0600).
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

type Store struct{ Dir string }

// ErrNotFound means no snapshot has that id.
var ErrNotFound = errors.New("scan not found")

// Older ids have no fraction, or milliseconds only.
var validID = regexp.MustCompile(`^[0-9]{8}T[0-9]{6}(\.[0-9]{3}|\.[0-9]{9})?Z-[0-9a-f]{8}$`)

// NewID sorts by scan time (to the nanosecond: back-to-back scans can share a
// millisecond), so file order is history order.
func NewID(g *graph.Graph) string {
	b := make([]byte, 4)
	rand.Read(b)
	return g.ScannedAt.UTC().Format("20060102T150405.000000000Z") + "-" + hex.EncodeToString(b)
}

// Save writes g atomically under a new id and returns the id.
func (s Store) Save(g *graph.Graph) (string, error) {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return "", err
	}
	b, err := json.Marshal(g)
	if err != nil {
		return "", err
	}
	id := NewID(g)
	tmp, err := os.CreateTemp(s.Dir, ".tmp-*")
	if err != nil {
		return "", err
	}
	_, werr := tmp.Write(b)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	if err := os.Rename(tmp.Name(), filepath.Join(s.Dir, id+".json")); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return id, nil
}

// Load reads one snapshot. The id is checked first so it can never name a path outside Dir.
func (s Store) Load(id string) (*graph.Graph, error) {
	if !validID.MatchString(id) {
		return nil, ErrNotFound
	}
	b, err := os.ReadFile(filepath.Join(s.Dir, id+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var g graph.Graph
	return &g, json.Unmarshal(b, &g)
}

// History returns the ids of every snapshot of seedID, oldest first.
// shortcut: reads every snapshot file; add an index when the store holds thousands of scans.
func (s Store) History(seedID string) ([]string, error) {
	names, err := filepath.Glob(filepath.Join(s.Dir, "*.json"))
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	var ids []string
	for _, n := range names {
		id := strings.TrimSuffix(filepath.Base(n), ".json")
		g, err := s.Load(id)
		if err == nil && g.Seed == seedID {
			ids = append(ids, id)
		}
	}
	return ids, nil
}
