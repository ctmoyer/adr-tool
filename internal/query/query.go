package query

import (
	"fmt"
	"strings"

	"github.com/chrismoyer/adr-tool/internal/graph"
)

// Options controls subgraph extraction.
type Options struct {
	FocalIDs []string // one or more ADR IDs to start from
	Depth    int      // number of hops to traverse (0 = focal only, 1 = direct neighbors, etc.)
	Status   string   // if non-empty, filter nodes to only include this status value
}

// Extract returns a Subgraph from the given GraphIndex according to Options.
// FocalIDs can be full IDs ("0001"), partial IDs, or title substrings.
func Extract(idx *graph.GraphIndex, opts Options) (*graph.Subgraph, error) {
	resolved, err := resolveIDs(idx, opts.FocalIDs)
	if err != nil {
		return nil, err
	}

	visited := map[string]bool{}
	queue := []string{}

	for _, id := range resolved {
		visited[id] = true
		queue = append(queue, id)
	}

	// BFS up to opts.Depth hops
	for depth := 0; depth < opts.Depth; depth++ {
		var nextQueue []string
		for _, id := range queue {
			for _, edge := range idx.Edges {
				var neighbor string
				if edge.From == id {
					neighbor = edge.To
				} else if edge.To == id {
					neighbor = edge.From
				}
				if neighbor != "" && !visited[neighbor] {
					visited[neighbor] = true
					nextQueue = append(nextQueue, neighbor)
				}
			}
		}
		queue = nextQueue
	}

	sub := &graph.Subgraph{
		Focal: resolved,
		Nodes: make(map[string]*graph.ADRNode),
		Edges: []graph.Edge{},
	}

	for id := range visited {
		if node, ok := idx.Nodes[id]; ok {
			if opts.Status == "" || strings.EqualFold(node.Status, opts.Status) {
				sub.Nodes[id] = node
			}
		}
	}

	// Include only edges where both endpoints are in the subgraph
	for _, edge := range idx.Edges {
		_, fromOK := sub.Nodes[edge.From]
		_, toOK := sub.Nodes[edge.To]
		if fromOK && toOK {
			sub.Edges = append(sub.Edges, edge)
		}
	}

	return sub, nil
}

// resolveIDs maps user-provided identifiers to canonical ADR IDs.
// Accepts: exact 4-digit ID, partial filename match, case-insensitive title substring.
func resolveIDs(idx *graph.GraphIndex, inputs []string) ([]string, error) {
	var result []string
	for _, input := range inputs {
		id, err := ResolveOne(idx, input)
		if err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, nil
}

// ResolveOne resolves a single user-provided identifier to a canonical ADR ID.
// Exported so commands can use it directly.
func ResolveOne(idx *graph.GraphIndex, input string) (string, error) {
	// Exact 4-digit ID match
	if _, ok := idx.Nodes[input]; ok {
		return input, nil
	}
	// Partial match against ID prefix of filename or title
	lower := strings.ToLower(input)
	var matches []string
	for id, node := range idx.Nodes {
		if strings.Contains(strings.ToLower(node.Filename), lower) ||
			strings.Contains(strings.ToLower(node.Title), lower) {
			matches = append(matches, id)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("ambiguous identifier %q matches: %s", input, strings.Join(matches, ", "))
	}
	return "", fmt.Errorf("no ADR found matching %q", input)
}
