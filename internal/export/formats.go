package export

import (
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// Writer renders a graph into one format.
type Writer func(io.Writer, *graph.Graph) error

// ByExt picks the format from a file name: .html .json .graphml .csv .md
func ByExt(name string) (Writer, bool) {
	w, ok := map[string]Writer{
		".html": HTML, ".json": JSON, ".graphml": GraphML, ".csv": CSV, ".md": Markdown,
	}[strings.ToLower(filepath.Ext(name))]
	return w, ok
}

func JSON(w io.Writer, g *graph.Graph) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(g)
}

// index gathers what every text format needs: entity values and evidence per edge.
type index struct {
	ents map[string]graph.Entity
	ev   map[string]graph.Evidence
}

func newIndex(g *graph.Graph) index {
	ix := index{map[string]graph.Entity{}, map[string]graph.Evidence{}}
	for _, e := range g.Entities {
		ix.ents[e.ID] = e
	}
	for _, e := range g.Evidence {
		ix.ev[e.ID] = e
	}
	return ix
}

// evidence returns the distinct providers, sources and notes behind an edge.
func (ix index) evidence(e graph.Edge) (providers, sources, notes []string) {
	add := func(list *[]string, v string) {
		if v != "" && !slices.Contains(*list, v) {
			*list = append(*list, v)
		}
	}
	for _, id := range e.Evidence {
		ev := ix.ev[id]
		add(&providers, ev.Provider)
		add(&sources, ev.Source)
		add(&notes, ev.Note)
	}
	return
}

// GraphML is the XML graph format Gephi, yEd and Cytoscape desktop import.
func GraphML(w io.Writer, g *graph.Graph) error {
	type data struct {
		Key   string `xml:"key,attr"`
		Value string `xml:",chardata"`
	}
	type node struct {
		ID   string `xml:"id,attr"`
		Data []data `xml:"data"`
	}
	type edge struct {
		Source string `xml:"source,attr"`
		Target string `xml:"target,attr"`
		Data   []data `xml:"data"`
	}
	type key struct {
		ID   string `xml:"id,attr"`
		For  string `xml:"for,attr"`
		Name string `xml:"attr.name,attr"`
		Type string `xml:"attr.type,attr"`
	}
	type doc struct {
		XMLName xml.Name `xml:"graphml"`
		NS      string   `xml:"xmlns,attr"`
		Keys    []key    `xml:"key"`
		Graph   struct {
			ID      string `xml:"id,attr"`
			Default string `xml:"edgedefault,attr"`
			Nodes   []node `xml:"node"`
			Edges   []edge `xml:"edge"`
		} `xml:"graph"`
	}
	d := doc{NS: "http://graphml.graphdrawing.org/xmlns"}
	for _, k := range []key{{"type", "node", "type", "string"}, {"value", "node", "value", "string"},
		{"rel", "edge", "relationship", "string"}, {"status", "edge", "status", "string"},
		{"providers", "edge", "providers", "string"}, {"notes", "edge", "notes", "string"}} {
		d.Keys = append(d.Keys, k)
	}
	d.Graph.ID, d.Graph.Default = "mosint", "directed"
	// GraphML ids are NMTOKENs (no spaces), so nodes get n0, n1...; type and value carry the identity.
	nid := map[string]string{}
	for i, e := range g.Entities {
		nid[e.ID] = fmt.Sprintf("n%d", i)
		d.Graph.Nodes = append(d.Graph.Nodes, node{nid[e.ID], []data{{"type", e.Type}, {"value", e.Value}}})
	}
	ix := newIndex(g)
	for _, e := range g.Edges {
		providers, _, notes := ix.evidence(e)
		d.Graph.Edges = append(d.Graph.Edges, edge{nid[e.From], nid[e.To], []data{{"rel", e.Type}, {"status", e.Status},
			{"providers", strings.Join(providers, ",")}, {"notes", strings.Join(notes, " | ")}}})
	}
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	return enc.Encode(d)
}

// CSV writes one row per edge, for spreadsheets.
func CSV(w io.Writer, g *graph.Graph) error {
	cw := csv.NewWriter(w)
	cw.Write([]string{"from_type", "from", "relationship", "to_type", "to", "status", "providers", "sources", "notes"})
	ix := newIndex(g)
	for _, e := range g.Edges {
		from, to := ix.ents[e.From], ix.ents[e.To]
		providers, sources, notes := ix.evidence(e)
		row := []string{from.Type, from.Value, e.Type, to.Type, to.Value, e.Status,
			strings.Join(providers, ","), strings.Join(sources, " "), strings.Join(notes, " | ")}
		for i := range row {
			row[i] = cellSafe(row[i])
		}
		cw.Write(row)
	}
	cw.Flush()
	return cw.Error()
}

// cellSafe stops spreadsheet apps from running provider-supplied text as a formula.
func cellSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// Markdown writes a readable report: exposures, established facts, then leads.
func Markdown(w io.Writer, g *graph.Graph) error {
	ix := newIndex(g)
	var exposures, facts, leads []graph.Edge
	for _, e := range g.Edges {
		switch {
		case e.Type == "EXPOSED_IN":
			exposures = append(exposures, e)
		case e.Status == graph.Observed:
			facts = append(facts, e)
		default:
			leads = append(leads, e)
		}
	}
	b := &strings.Builder{}
	fmt.Fprintf(b, "# mosint report: %s\n\n", md(ix.ents[g.Seed].Value))
	fmt.Fprintf(b, "Scanned %s. %d established facts, %d leads, %d exposures.\n",
		g.ScannedAt.Format("2006-01-02 15:04 MST"), len(facts), len(leads), len(exposures))
	fmt.Fprintf(b, "Leads are unconfirmed signals, not proof of identity.\n")
	section := func(title string, edges []graph.Edge) {
		if len(edges) == 0 {
			return
		}
		fmt.Fprintf(b, "\n## %s\n\n", title)
		for _, e := range edges {
			providers, sources, notes := ix.evidence(e)
			fmt.Fprintf(b, "- **%s** %s → %s (%s)\n", e.Type, md(ix.ents[e.From].Value), md(ix.ents[e.To].Value), strings.Join(providers, ", "))
			for _, n := range notes {
				fmt.Fprintf(b, "  - %s\n", md(n))
			}
			for _, s := range sources {
				fmt.Fprintf(b, "  - source: `%s`\n", strings.ReplaceAll(s, "`", "'"))
			}
		}
	}
	section("Exposures", exposures)
	section("Established facts", facts)
	section("Leads", leads)
	if len(g.Errors) > 0 {
		fmt.Fprintf(b, "\n## Providers that failed\n\nMissing results from these providers mean \"unknown\", not \"clean\".\n\n")
		for _, p := range slices.Sorted(maps.Keys(g.Errors)) {
			fmt.Fprintf(b, "- %s: %s\n", p, md(g.Errors[p]))
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// md escapes provider text so it cannot inject links, images or HTML into the report.
var md = strings.NewReplacer(`\`, `\\`, "[", `\[`, "]", `\]`, "<", "&lt;", ">", "&gt;", "*", `\*`, "_", `\_`, "`", "\\`", "\n", " ").Replace

// maltegoType maps entity types to Maltego's built-in entities.
var maltegoType = map[string]string{
	"email": "maltego.EmailAddress", "domain": "maltego.Domain", "ip": "maltego.IPv4Address",
	"public_profile": "maltego.URL", "web_page": "maltego.URL", "website": "maltego.URL",
	"username": "maltego.Alias", "name": "maltego.Person", "organization": "maltego.Company",
	"location": "maltego.Location", "mail_server": "maltego.MXRecord",
}

// Maltego writes a local-transform response: every entity found, labelled with how it links to the seed.
func Maltego(w io.Writer, g *graph.Graph) error {
	type field struct {
		Name    string `xml:"Name,attr"`
		Display string `xml:"DisplayName,attr"`
		Value   string `xml:",chardata"`
	}
	type entity struct {
		Type   string  `xml:"Type,attr"`
		Value  string  `xml:"Value"`
		Weight int     `xml:"Weight"`
		Fields []field `xml:"AdditionalFields>Field"`
	}
	type msg struct {
		XMLName  xml.Name `xml:"MaltegoMessage"`
		Entities []entity `xml:"MaltegoTransformResponseMessage>Entities>Entity"`
	}
	ix := newIndex(g)
	var m msg
	for _, e := range g.Edges {
		to := ix.ents[e.To]
		typ, ok := maltegoType[to.Type]
		if !ok {
			typ = "maltego.Phrase"
		}
		weight := 100
		if e.Status != graph.Observed {
			weight = 40
		}
		_, _, notes := ix.evidence(e)
		m.Entities = append(m.Entities, entity{typ, to.Value, weight, []field{
			{"link#maltego.link.label", "Label", e.Type},
			{"mosint.status", "Status", e.Status},
			{"mosint.notes", "Notes", strings.Join(notes, " | ")},
		}})
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	return enc.Encode(m)
}
