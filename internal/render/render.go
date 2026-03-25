package render

import (
	"fmt"
	"sort"

	"github.com/chrismoyer/adr-tool/internal/graph"
)

// Renderer produces a string representation of a Subgraph.
type Renderer interface {
	Render(sub *graph.Subgraph) (string, error)
}

// NewRenderer returns a Renderer for the given format string.
// Valid formats: "text", "mermaid", "dot", "json".
// Returns an error for unknown formats.
func NewRenderer(format string) (Renderer, error) {
	switch format {
	case "text":
		return &TextRenderer{}, nil
	case "mermaid":
		return &MermaidRenderer{}, nil
	case "dot":
		return &DotRenderer{}, nil
	case "json":
		return &JSONRenderer{}, nil
	default:
		return nil, fmt.Errorf("unknown format %q: valid formats are text, mermaid, dot, json", format)
	}
}

// sortedNodeIDs returns node IDs sorted ascending.
func sortedNodeIDs(nodes map[string]*graph.ADRNode) []string {
	ids := make([]string, 0, len(nodes))
	for id := range nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// sortedEdges returns edges sorted by From then To then Relation.
func sortedEdges(edges []graph.Edge) []graph.Edge {
	out := make([]graph.Edge, len(edges))
	copy(out, edges)
	sort.Slice(out, func(i, j int) bool {
		if out[i].From != out[j].From {
			return out[i].From < out[j].From
		}
		if out[i].To != out[j].To {
			return out[i].To < out[j].To
		}
		return out[i].Relation < out[j].Relation
	})
	return out
}
