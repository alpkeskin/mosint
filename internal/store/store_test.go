package store

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

func TestSaveLoadHistory(t *testing.T) {
	s := Store{Dir: filepath.Join(t.TempDir(), "scans")}
	a := graph.New(graph.NewEntity("email", "a@b.com"))
	b := graph.New(graph.NewEntity("email", "b@b.com"))
	a2 := graph.New(graph.NewEntity("email", "a@b.com"))
	a2.ScannedAt = a.ScannedAt.Add(time.Hour)

	var ids []string
	for _, g := range []*graph.Graph{a2, b, a} { // saved out of order on purpose
		id, err := s.Save(g)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	got, err := s.History("email:a@b.com")
	if err != nil || !slices.Equal(got, []string{ids[2], ids[0]}) {
		t.Fatalf("history: %v %v, want oldest first %v", got, err, []string{ids[2], ids[0]})
	}
	g, err := s.Load(ids[1])
	if err != nil || g.Seed != "email:b@b.com" {
		t.Fatalf("load: %v %v", g, err)
	}
	if fi, _ := os.Stat(s.Dir); fi.Mode().Perm() != 0o700 {
		t.Errorf("store dir mode %v, want 0700", fi.Mode().Perm())
	}
	for _, bad := range []string{"../../etc/passwd", "nope", ""} {
		if _, err := s.Load(bad); err != ErrNotFound {
			t.Errorf("Load(%q) = %v, want ErrNotFound", bad, err)
		}
	}
}

func TestSameSecondScansKeepOrder(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	base := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	var want []string
	for _, us := range []int{900, 100, 500} { // microseconds apart: inside one millisecond
		g := graph.New(graph.NewEntity("email", "a@b.com"))
		g.ScannedAt = base.Add(time.Duration(us) * time.Microsecond)
		id, _ := s.Save(g)
		want = append(want, id)
	}
	got, _ := s.History("email:a@b.com")
	if !slices.Equal(got, []string{want[1], want[2], want[0]}) {
		t.Errorf("history %v, want by time %v", got, []string{want[1], want[2], want[0]})
	}
	for _, old := range []string{"20261212T131500Z-5a6e3dd4", "20261212T131500.123Z-5a6e3dd4"} {
		if _, err := s.Load(old); err != ErrNotFound {
			t.Errorf("old-format id %s must still be accepted (and here not found): %v", old, err)
		}
	}
}
