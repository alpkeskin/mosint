package export

import (
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"strings"
	"testing"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

func sample() *graph.Graph {
	seed := graph.NewEntity("email", "a@b.com")
	g := graph.New(seed)
	g.Add("gravatar", graph.Fact{From: seed, To: graph.NewEntity("name", "=HYPERLINK(\"http://x\")"), Rel: "DISPLAYS_NAME",
		Status: graph.Possible, Note: "see [here](http://evil) <b>"})
	g.Add("breach", graph.Fact{From: seed, To: graph.NewEntity("exposure", "leaked-credentials"), Rel: "EXPOSED_IN", Note: "appears 2 times"})
	g.Add("dns", graph.Fact{From: seed, To: graph.NewEntity("domain", "b.com"), Rel: "USES_DOMAIN", Source: "dns"})
	g.Errors = map[string]string{"pgp": "timeout"}
	return g
}

func TestFormats(t *testing.T) {
	g := sample()
	for _, name := range []string{"x.html", "x.JSON", "x.graphml", "x.csv", "x.md"} {
		w, ok := ByExt(name)
		if !ok {
			t.Fatalf("no writer for %s", name)
		}
		var buf bytes.Buffer
		if err := w(&buf, g); err != nil || buf.Len() == 0 {
			t.Errorf("%s: %v (%d bytes)", name, err, buf.Len())
		}
	}
	if _, ok := ByExt("x.pdf"); ok {
		t.Error("unknown extension accepted")
	}
}

func TestCSVBlocksFormulas(t *testing.T) {
	var buf bytes.Buffer
	CSV(&buf, sample())
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 4 || rows[1][4] != `'=HYPERLINK("http://x")` {
		t.Errorf("rows: %q", rows)
	}
}

func TestMarkdownEscapesProviderText(t *testing.T) {
	var buf bytes.Buffer
	Markdown(&buf, sample())
	out := buf.String()
	if strings.Contains(out, "<b>") || !strings.Contains(out, `\[here\](http://evil)`) {
		t.Errorf("provider text not escaped:\n%s", out)
	}
	for _, want := range []string{"## Exposures", "## Leads", "1 established facts, 1 leads, 1 exposures", "- pgp: timeout"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestGraphMLAndMaltegoParse(t *testing.T) {
	for name, w := range map[string]Writer{"graphml": GraphML, "maltego": Maltego} {
		var buf bytes.Buffer
		if err := w(&buf, sample()); err != nil {
			t.Fatal(err)
		}
		var v struct {
			Nodes []struct {
				ID string `xml:"id,attr"`
			} `xml:"graph>node"`
			Entities []struct {
				Type   string `xml:"Type,attr"`
				Weight int    `xml:"Weight"`
			} `xml:"MaltegoTransformResponseMessage>Entities>Entity"`
		}
		if err := xml.Unmarshal(buf.Bytes(), &v); err != nil {
			t.Fatalf("%s is not valid XML: %v", name, err)
		}
		if name == "graphml" {
			if len(v.Nodes) != 4 {
				t.Errorf("graphml nodes: %d", len(v.Nodes))
			}
			for _, n := range v.Nodes {
				if strings.ContainsAny(n.ID, " \t") {
					t.Errorf("GraphML ids are NMTOKENs; %q has whitespace", n.ID)
				}
			}
		}
		if name == "maltego" && (len(v.Entities) != 3 || v.Entities[0].Type != "maltego.Person" || v.Entities[0].Weight != 40) {
			t.Errorf("maltego entities: %+v", v.Entities)
		}
	}
}
