package render

import (
	"fmt"
	"sort"
	"strings"

	"github.com/chrismoyer/adr-tool/internal/graph"
)

type TextRenderer struct{}

func (r *TextRenderer) Render(sub *graph.Subgraph) (string, error) {
	var sb strings.Builder

	// Sort focal nodes for deterministic output
	focal := make([]string, len(sub.Focal))
	copy(focal, sub.Focal)
	sort.Strings(focal)

	for fi, fid := range focal {
		node, ok := sub.Nodes[fid]
		if !ok {
			continue
		}
		if fi > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(nodeLabel(node))
		sb.WriteString("\n")

		// Collect outgoing edges from this focal node
		var outEdges []graph.Edge
		for _, e := range sub.Edges {
			if e.From == fid {
				outEdges = append(outEdges, e)
			}
		}
		sort.Slice(outEdges, func(i, j int) bool {
			if outEdges[i].Relation != outEdges[j].Relation {
				return outEdges[i].Relation < outEdges[j].Relation
			}
			return outEdges[i].To < outEdges[j].To
		})

		for i, e := range outEdges {
			prefix := "├── "
			if i == len(outEdges)-1 {
				prefix = "└── "
			}
			target, ok := sub.Nodes[e.To]
			if !ok {
				continue
			}
			rel := fmt.Sprintf("%-16s", e.Relation)
			sb.WriteString(fmt.Sprintf("%s%s→ %s\n", prefix, rel, nodeLabel(target)))
		}
	}

	return sb.String(), nil
}

func nodeLabel(n *graph.ADRNode) string {
	status := n.Status
	if status == "" {
		status = "unknown"
	}
	return fmt.Sprintf("%s %s [%s]", n.ID, n.Title, status)
}
