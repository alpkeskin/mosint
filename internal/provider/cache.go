package provider

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// Cached wraps providers so a repeat query inside ttl is answered from disk
// instead of the service: it keeps repeat scans inside free rate limits.
// Only successful answers are stored ("nothing found" included); errors are retried.
func Cached(ps []Provider, dir string, ttl time.Duration) []Provider {
	sweep(dir, ttl)
	go func() { // serve and monitor run for days; a CLI scan exits long before the first tick
		for range time.Tick(time.Hour) {
			sweep(dir, ttl)
		}
	}()
	out := make([]Provider, len(ps))
	for i, p := range ps {
		c := cached{p, dir, ttl}
		if pv, ok := p.(Pivot); ok {
			out[i] = cachedPivot{c, pv}
		} else {
			out[i] = c
		}
	}
	return out
}

type cached struct {
	Provider
	dir string
	ttl time.Duration
}

func (c cached) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	return c.do("email:"+email, func() ([]graph.Fact, error) { return c.Provider.Investigate(ctx, email) })
}

type cachedPivot struct {
	cached
	pv Pivot
}

func (c cachedPivot) Pivot(ctx context.Context, e graph.Entity) ([]graph.Fact, error) {
	return c.do("pivot:"+e.ID, func() ([]graph.Fact, error) { return c.pv.Pivot(ctx, e) })
}

func (c cached) do(key string, query func() ([]graph.Fact, error)) ([]graph.Fact, error) {
	// The provider's settings are part of the key: an answer given without an API
	// key must not be served after one is set. Hashed, so neither leaks into file names.
	sum := sha256.Sum256(fmt.Appendf(nil, "%T%+v|%s", c.Provider, c.Provider, key))
	path := filepath.Join(c.dir, c.Name()+"-"+hex.EncodeToString(sum[:16])+".json")
	if fi, err := os.Stat(path); err == nil && time.Since(fi.ModTime()) < c.ttl {
		if b, err := os.ReadFile(path); err == nil {
			var facts []graph.Fact
			if json.Unmarshal(b, &facts) == nil {
				for i := range facts { // evidence keeps the time the provider actually answered
					facts[i].ObservedAt = fi.ModTime().UTC()
				}
				return facts, nil
			}
		}
	}
	facts, err := query()
	if err == nil {
		c.store(path, facts)
	}
	return facts, err
}

// sweep deletes answers older than ttl. They are never served again, and they
// describe people, so keeping them past the promised 24h is a privacy leak.
func sweep(dir string, ttl time.Duration) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if fi, err := e.Info(); err == nil && fi.Mode().IsRegular() && time.Since(fi.ModTime()) > ttl {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// store writes atomically; a failed write only costs a cache miss next time.
func (c cached) store(path string, facts []graph.Fact) {
	b, err := json.Marshal(facts)
	if err != nil || os.MkdirAll(c.dir, 0o700) != nil {
		return
	}
	tmp, err := os.CreateTemp(c.dir, ".tmp-*")
	if err != nil {
		return
	}
	_, werr := tmp.Write(b)
	if cerr := tmp.Close(); werr != nil || cerr != nil || os.Rename(tmp.Name(), path) != nil {
		os.Remove(tmp.Name())
	}
}
