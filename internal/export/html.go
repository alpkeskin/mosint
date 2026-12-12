// Package export renders a graph into formats meant for people.
package export

import (
	_ "embed"
	"html/template"
	"io"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

//go:embed graph.html
var page string

var tmpl = template.Must(template.New("graph").Parse(page))

// HTML writes a single-file interactive graph. html/template JSON-escapes the
// graph inside <script>, so provider data cannot inject markup.
func HTML(w io.Writer, g *graph.Graph) error {
	return tmpl.Execute(w, g)
}
