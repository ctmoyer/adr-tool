package render

import (
	"fmt"
	"strings"

	"github.com/chrismoyer/adr-tool/internal/graph"
)

type DotRenderer struct{}

func (r *DotRenderer) Render(sub *graph.Subgraph) (string, error) {
	var sb strings.Builder
	sb.WriteString("digraph ADR {\n")
	sb.WriteString("  rankdir=LR;\n")
	sb.WriteString("  node [shape=box fontname=\"Helvetica\"];\n")

	ids := sortedNodeIDs(sub.Nodes)
	for _, id := range ids {
		node := sub.Nodes[id]
		status := node.Status
		if status == "" {
			status = "unknown"
		}
		label := fmt.Sprintf("%s\\n%s\\n%s", node.ID, node.Title, status)
		style := dotStyle(status)
		if style != "" {
			sb.WriteString(fmt.Sprintf("  %q [label=%q style=%s];\n", node.ID, label, style))
		} else {
			sb.WriteString(fmt.Sprintf("  %q [label=%q];\n", node.ID, label))
		}
	}

	edges := sortedEdges(sub.Edges)
	for _, e := range edges {
		sb.WriteString(fmt.Sprintf("  %q -> %q [label=%q];\n", e.From, e.To, e.Relation))
	}

	sb.WriteString("}\n")
	return sb.String(), nil
}

func dotStyle(status string) string {
	s := strings.ToLower(status)
	if strings.HasPrefix(s, "deprecated") || strings.HasPrefix(s, "superseded") {
		return "dashed"
	}
	if strings.HasPrefix(s, "proposed") {
		return "dotted"
	}
	return ""
}
