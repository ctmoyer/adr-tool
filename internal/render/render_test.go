package render_test

import (
	"strings"
	"testing"

	"github.com/chrismoyer/adr-tool/internal/graph"
	"github.com/chrismoyer/adr-tool/internal/render"
)

func makeTestSubgraph() *graph.Subgraph {
	return &graph.Subgraph{
		Focal: []string{"0001"},
		Nodes: map[string]*graph.ADRNode{
			"0001": {ID: "0001", Title: "Use PostgreSQL", Status: "accepted"},
			"0002": {ID: "0002", Title: "Use Connection Pooling", Status: "accepted"},
			"0003": {ID: "0003", Title: "Old Storage", Status: "deprecated"},
		},
		Edges: []graph.Edge{
			{From: "0001", To: "0002", Relation: graph.RelationRequires},
			{From: "0001", To: "0003", Relation: graph.RelationSupersedes},
		},
	}
}

func TestTextRenderer(t *testing.T) {
	r := &struct{ render.Renderer }{}
	_ = r
	renderer, err := render.NewRenderer("text")
	if err != nil {
		t.Fatalf("NewRenderer error: %v", err)
	}

	sub := makeTestSubgraph()
	out, err := renderer.Render(sub)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}

	// Should contain the focal node label
	if !strings.Contains(out, "0001") {
		t.Error("text output should contain node ID 0001")
	}
	if !strings.Contains(out, "Use PostgreSQL") {
		t.Error("text output should contain title 'Use PostgreSQL'")
	}
	if !strings.Contains(out, "[accepted]") {
		t.Error("text output should contain status [accepted]")
	}
	// Should contain tree connectors
	if !strings.Contains(out, "→") {
		t.Error("text output should contain arrow →")
	}
}

func TestMermaidRenderer(t *testing.T) {
	renderer, err := render.NewRenderer("mermaid")
	if err != nil {
		t.Fatalf("NewRenderer error: %v", err)
	}

	sub := makeTestSubgraph()
	out, err := renderer.Render(sub)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}

	if !strings.HasPrefix(out, "graph TD\n") {
		t.Errorf("mermaid output should start with 'graph TD\\n', got %q", out[:min(30, len(out))])
	}
	if !strings.Contains(out, "N0001") {
		t.Error("mermaid output should contain N0001")
	}
	if !strings.Contains(out, "-->|") {
		t.Error("mermaid output should contain edge syntax '-->|'")
	}
	if !strings.Contains(out, "requires") {
		t.Error("mermaid output should contain relation label 'requires'")
	}
}

func TestDotRenderer(t *testing.T) {
	renderer, err := render.NewRenderer("dot")
	if err != nil {
		t.Fatalf("NewRenderer error: %v", err)
	}

	sub := makeTestSubgraph()
	out, err := renderer.Render(sub)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}

	if !strings.HasPrefix(out, "digraph ADR {") {
		t.Errorf("dot output should start with 'digraph ADR {', got %q", out[:min(30, len(out))])
	}
	if !strings.Contains(out, "rankdir=LR") {
		t.Error("dot output should contain rankdir=LR")
	}
	if !strings.Contains(out, "dashed") {
		t.Error("dot output should contain dashed style for deprecated node")
	}
	if !strings.Contains(out, `->`) {
		t.Error("dot output should contain edge '->'")
	}
}

func TestJSONRenderer(t *testing.T) {
	renderer, err := render.NewRenderer("json")
	if err != nil {
		t.Fatalf("NewRenderer error: %v", err)
	}

	sub := makeTestSubgraph()
	out, err := renderer.Render(sub)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}

	if !strings.Contains(out, `"focal"`) {
		t.Error("json output should contain 'focal' key")
	}
	if !strings.Contains(out, `"nodes"`) {
		t.Error("json output should contain 'nodes' key")
	}
	if !strings.Contains(out, `"edges"`) {
		t.Error("json output should contain 'edges' key")
	}
	if !strings.Contains(out, "0001") {
		t.Error("json output should contain node ID 0001")
	}
}

func TestNewRenderer_UnknownFormat(t *testing.T) {
	_, err := render.NewRenderer("xml")
	if err == nil {
		t.Error("expected error for unknown format 'xml'")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
