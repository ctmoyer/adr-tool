package render

import (
	"fmt"
	"strings"

	"github.com/chrismoyer/adr-tool/internal/graph"
)

type MermaidRenderer struct{}

func (r *MermaidRenderer) Render(sub *graph.Subgraph) (string, error) {
	var sb strings.Builder
	sb.WriteString("graph TD\n")

	ids := sortedNodeIDs(sub.Nodes)
	for _, id := range ids {
		node := sub.Nodes[id]
		status := node.Status
		if status == "" {
			status = "unknown"
		}
		label := fmt.Sprintf("%s: %s<br/>[%s]", node.ID, node.Title, status)
		sb.WriteString(fmt.Sprintf("  N%s[\"%s\"]\n", node.ID, label))
	}

	edges := sortedEdges(sub.Edges)
	for _, e := range edges {
		sb.WriteString(fmt.Sprintf("  N%s -->|%s| N%s\n", e.From, e.Relation, e.To))
	}

	return sb.String(), nil
}
