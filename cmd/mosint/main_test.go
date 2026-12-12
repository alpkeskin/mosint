package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

func TestPrintTree(t *testing.T) {
	seed := graph.NewEntity("email", "a@b.com")
	g := graph.New(seed)
	dom := graph.NewEntity("domain", "b.com")
	g.Add("dns", graph.Fact{From: seed, To: dom, Rel: "USES_DOMAIN", Note: "domain part"})
	g.Add("x", graph.Fact{From: dom, To: graph.NewEntity("ip", "1.2.3.4"), Rel: "RESOLVES_TO"})
	g.Add("y", graph.Fact{From: dom, To: graph.NewEntity("ip", "1.2.3.4"), Rel: "RESOLVES_TO"})
	g.Add("z", graph.Fact{From: seed, To: graph.NewEntity("name", "Al"), Rel: "DISPLAYS_NAME",
		Status: graph.Possible, Note: "self-reported"})
	g.Add("z", graph.Fact{From: seed, To: graph.NewEntity("name", "Al"), Rel: "DISPLAYS_NAME",
		Status: graph.Possible, Note: "self-reported"})

	var buf bytes.Buffer
	printTree(&buf, g, false)
	want := `a@b.com
├── USES_DOMAIN → b.com  [ev_1]
│     domain part
│   └── RESOLVES_TO → 1.2.3.4  [ev_2,ev_3]
└── DISPLAYS_NAME → Al (possible)  [ev_4,ev_5]
      self-reported
`
	if buf.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", buf.String(), want)
	}

	buf.Reset()
	printTree(&buf, g, true)
	if !strings.Contains(buf.String(), yellow+"(possible)"+reset) || !strings.Contains(buf.String(), dim+"self-reported"+reset) {
		t.Errorf("color output missing styles: %q", buf.String())
	}

	g.Errors = map[string]string{"zeta": "z", "alpha": "a"}
	buf.Reset()
	printErrors(&buf, g, false)
	if buf.String() != "! alpha: a\n! zeta: z\n" {
		t.Errorf("errors: %q", buf.String())
	}
}
