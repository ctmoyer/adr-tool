package query_test

import (
	"testing"

	"github.com/chrismoyer/adr-tool/internal/graph"
	"github.com/chrismoyer/adr-tool/internal/query"
)

func makeTestIndex() *graph.GraphIndex {
	idx := graph.NewGraphIndex("test")
	idx.Nodes = map[string]*graph.ADRNode{
		"0001": {ID: "0001", Title: "Use PostgreSQL", Status: "accepted", Filename: "0001-use-postgresql.md"},
		"0002": {ID: "0002", Title: "Use Connection Pooling", Status: "accepted", Filename: "0002-use-connection-pooling.md"},
		"0003": {ID: "0003", Title: "Use pgBouncer", Status: "proposed", Filename: "0003-use-pgbouncer.md"},
		"0004": {ID: "0004", Title: "Old Storage", Status: "deprecated", Filename: "0004-old-storage.md"},
	}
	idx.Edges = []graph.Edge{
		{From: "0001", To: "0002", Relation: graph.RelationRequires},
		{From: "0002", To: "0003", Relation: graph.RelationLinksTo},
		{From: "0001", To: "0004", Relation: graph.RelationSupersedes},
	}
	return idx
}

func TestExtract_Depth0(t *testing.T) {
	idx := makeTestIndex()
	sub, err := query.Extract(idx, query.Options{
		FocalIDs: []string{"0001"},
		Depth:    0,
	})
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if len(sub.Nodes) != 1 {
		t.Errorf("depth 0: expected 1 node, got %d", len(sub.Nodes))
	}
	if _, ok := sub.Nodes["0001"]; !ok {
		t.Error("depth 0: focal node 0001 not in subgraph")
	}
}

func TestExtract_Depth1(t *testing.T) {
	idx := makeTestIndex()
	sub, err := query.Extract(idx, query.Options{
		FocalIDs: []string{"0001"},
		Depth:    1,
	})
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	// 0001 + its direct neighbors: 0002, 0004
	if _, ok := sub.Nodes["0001"]; !ok {
		t.Error("expected 0001 in depth-1 subgraph")
	}
	if _, ok := sub.Nodes["0002"]; !ok {
		t.Error("expected 0002 in depth-1 subgraph")
	}
	if _, ok := sub.Nodes["0004"]; !ok {
		t.Error("expected 0004 in depth-1 subgraph")
	}
	// 0003 is 2 hops away, should NOT be included
	if _, ok := sub.Nodes["0003"]; ok {
		t.Error("unexpected 0003 in depth-1 subgraph")
	}
}

func TestExtract_Depth2(t *testing.T) {
	idx := makeTestIndex()
	sub, err := query.Extract(idx, query.Options{
		FocalIDs: []string{"0001"},
		Depth:    2,
	})
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	// All 4 nodes should be reachable within 2 hops
	for _, id := range []string{"0001", "0002", "0003", "0004"} {
		if _, ok := sub.Nodes[id]; !ok {
			t.Errorf("expected %s in depth-2 subgraph", id)
		}
	}
}

func TestExtract_PartialIDResolution(t *testing.T) {
	idx := makeTestIndex()
	sub, err := query.Extract(idx, query.Options{
		FocalIDs: []string{"postgresql"},
		Depth:    0,
	})
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if _, ok := sub.Nodes["0001"]; !ok {
		t.Error("partial title match 'postgresql' should resolve to 0001")
	}
}

func TestExtract_AmbiguousID(t *testing.T) {
	idx := makeTestIndex()
	_, err := query.Extract(idx, query.Options{
		FocalIDs: []string{"use"},
		Depth:    0,
	})
	if err == nil {
		t.Error("expected error for ambiguous identifier 'use'")
	}
}

func TestExtract_NotFound(t *testing.T) {
	idx := makeTestIndex()
	_, err := query.Extract(idx, query.Options{
		FocalIDs: []string{"9999"},
		Depth:    0,
	})
	if err == nil {
		t.Error("expected error for non-existent ID 9999")
	}
}

func TestExtract_EdgesOnlyBetweenIncludedNodes(t *testing.T) {
	idx := makeTestIndex()
	sub, err := query.Extract(idx, query.Options{
		FocalIDs: []string{"0001"},
		Depth:    1,
	})
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	// The edge 0002->0003 should NOT appear (0003 not in subgraph at depth 1)
	for _, e := range sub.Edges {
		if e.From == "0002" && e.To == "0003" {
			t.Error("edge 0002->0003 should not appear in depth-1 subgraph")
		}
	}
}
