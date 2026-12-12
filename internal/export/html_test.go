package export

import (
	"bytes"
	"strings"
	"testing"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

func TestHTMLEscapesProviderData(t *testing.T) {
	seed := graph.NewEntity("email", "a@b.com")
	g := graph.New(seed)
	g.Add("evil", graph.Fact{From: seed, To: graph.NewEntity("name", "</script><img src=x onerror=alert(1)>"), Rel: "DISPLAYS_NAME"})

	var buf bytes.Buffer
	if err := HTML(&buf, g); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, "</script><img") {
		t.Fatal("provider data broke out of the script block")
	}
	if !strings.Contains(out, `"seed":"email:a@b.com"`) {
		t.Fatal("graph JSON missing from page")
	}
}
