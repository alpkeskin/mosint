package provider

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// keyed answers only when it has a key, like HIBP, Hunter and EmailRep.
type keyed struct{ Key string }

func (keyed) Name() string { return "keyed" }
func (k keyed) Investigate(_ context.Context, email string) ([]graph.Fact, error) {
	if k.Key == "" {
		return nil, nil
	}
	return []graph.Fact{{From: graph.NewEntity("email", email), To: graph.NewEntity("breach", "X"), Rel: "EXPOSED_IN"}}, nil
}

func TestCacheKeyIncludesProviderSettings(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	if facts, _ := Cached([]Provider{keyed{}}, dir, time.Hour)[0].Investigate(ctx, "a@b.com"); len(facts) != 0 {
		t.Fatal("no key should find nothing")
	}
	facts, _ := Cached([]Provider{keyed{Key: "k"}}, dir, time.Hour)[0].Investigate(ctx, "a@b.com")
	if len(facts) != 1 {
		t.Error("an answer cached without a key was served after the key was set")
	}
}

func TestCacheKeepsObservedTime(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	p := Cached([]Provider{keyed{Key: "k"}}, dir, 24*time.Hour)[0]
	p.Investigate(ctx, "a@b.com")
	files, _ := filepath.Glob(filepath.Join(dir, "keyed-*.json"))
	if len(files) != 1 {
		t.Fatalf("cache files: %v", files)
	}
	then := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	os.Chtimes(files[0], then, then)

	facts, _ := p.Investigate(ctx, "a@b.com")
	if len(facts) != 1 || !facts[0].ObservedAt.Equal(then.UTC()) {
		t.Errorf("cached evidence should keep its original time %v, got %+v", then.UTC(), facts)
	}
}

func TestRegistrable(t *testing.T) {
	for in, want := range map[string]string{
		"cs.stanford.edu":    "stanford.edu",
		"mail.example.co.uk": "example.co.uk",
		"python.org":         "python.org",
		"localhost":          "localhost",
	} {
		if got := registrable(in); got != want {
			t.Errorf("registrable(%q) = %q, want %q", in, got, want)
		}
	}
	if partOf("python.org", "python.org", "s") != nil {
		t.Error("same domain needs no PART_OF edge")
	}
	if !isFreeProvider("gmail.com") || isFreeProvider("stanford.edu") {
		t.Error("isFreeProvider")
	}
}

func TestSweepDeletesExpiredAnswers(t *testing.T) {
	dir := t.TempDir()
	old, fresh := filepath.Join(dir, "old.json"), filepath.Join(dir, "fresh.json")
	os.WriteFile(old, []byte("[]"), 0o600)
	os.WriteFile(fresh, []byte("[]"), 0o600)
	past := time.Now().Add(-2 * time.Hour)
	os.Chtimes(old, past, past)
	sweep(dir, time.Hour)
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Error("expired answer was kept")
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Error("fresh answer was deleted")
	}
}
