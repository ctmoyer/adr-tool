package index

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chrismoyer/adr-tool/internal/graph"
	"github.com/chrismoyer/adr-tool/internal/parser"
)

// Build scans adrDir for MADR files, parses them, builds the GraphIndex,
// and writes it to graphFile. Returns a summary string on success.
func Build(adrDir string, graphFile string) (string, error) {
	entries, err := os.ReadDir(adrDir)
	if err != nil {
		return "", fmt.Errorf("cannot read ADR directory %q: %w", adrDir, err)
	}

	idx := graph.NewGraphIndex(adrDir)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".md") {
			continue
		}
		// Skip template files
		if strings.HasPrefix(name, "adr-template") {
			continue
		}

		fullPath := filepath.Join(adrDir, name)
		node, err := parser.ParseFile(fullPath, name)
		if err != nil {
			return "", fmt.Errorf("error parsing %s: %w", name, err)
		}
		if node == nil {
			continue // file did not match NNNN- pattern
		}
		idx.Nodes[node.ID] = node
	}

	// Build edges from node relationship fields
	idx.Edges = buildEdges(idx.Nodes)

	// Update timestamp
	idx.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := idx.Save(graphFile); err != nil {
		return "", fmt.Errorf("error writing graph file: %w", err)
	}

	return fmt.Sprintf("Indexed %d ADRs, %d edges → %s", len(idx.Nodes), len(idx.Edges), graphFile), nil
}

// buildEdges constructs the full edge list from node relationship fields,
// including resolution of inverse supersedes/superseded_by edges.
func buildEdges(nodes map[string]*graph.ADRNode) []graph.Edge {
	var edges []graph.Edge
	seen := map[string]bool{}

	addEdge := func(from, to, relation string) {
		key := from + "|" + to + "|" + relation
		if seen[key] {
			return
		}
		// Only add edge if both nodes exist in the index
		if _, ok := nodes[from]; !ok {
			return
		}
		if _, ok := nodes[to]; !ok {
			return
		}
		seen[key] = true
		edges = append(edges, graph.Edge{From: from, To: to, Relation: relation})
	}

	for id, node := range nodes {
		if node.SupersededBy != "" {
			addEdge(id, node.SupersededBy, graph.RelationSupersededBy)
			addEdge(node.SupersededBy, id, graph.RelationSupersedes)
			// Set inverse on the target node struct as well
			if target, ok := nodes[node.SupersededBy]; ok {
				if target.Supersedes == "" {
					target.Supersedes = id
				}
			}
		}
		for _, rel := range node.RelatesTo {
			addEdge(id, rel, graph.RelatesTo)
		}
		for _, req := range node.Requires {
			addEdge(id, req, graph.RelationRequires)
		}
		for _, con := range node.Constrains {
			addEdge(id, con, graph.RelationConstrains)
		}
		for _, link := range node.BodyLinks {
			addEdge(id, link, graph.RelationLinksTo)
		}
	}

	// Sort edges for deterministic output
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		if edges[i].To != edges[j].To {
			return edges[i].To < edges[j].To
		}
		return edges[i].Relation < edges[j].Relation
	})

	return edges
}
