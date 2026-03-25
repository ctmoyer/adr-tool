package index_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chrismoyer/adr-tool/internal/graph"
	"github.com/chrismoyer/adr-tool/internal/index"
)

func writeADR(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
		t.Fatalf("failed to write %s: %v", name, err)
	}
}

func TestBuild_BasicIndex(t *testing.T) {
	tmp := t.TempDir()

	writeADR(t, tmp, "0001-use-postgresql.md", `---
status: accepted
date: 2026-01-01
decision-makers: Alice
consulted:
informed:
---

# Use PostgreSQL
`)
	writeADR(t, tmp, "0002-use-connection-pooling.md", `---
status: accepted
date: 2026-01-02
decision-makers: Alice
consulted:
informed:
requires: 0001
---

# Use Connection Pooling
`)
	writeADR(t, tmp, "0003-old-decision.md", `---
status: superseded by ADR-0001
date: 2025-01-01
decision-makers: Alice
consulted:
informed:
---

# Old Decision
`)

	graphFile := filepath.Join(tmp, "adr-graph.json")
	summary, err := index.Build(tmp, graphFile)
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}

	if summary == "" {
		t.Error("expected non-empty summary")
	}

	// Load and verify
	idx, err := graph.Load(graphFile)
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}

	if len(idx.Nodes) != 3 {
		t.Errorf("expected 3 nodes, got %d", len(idx.Nodes))
	}

	// Check requires edge
	var hasRequires bool
	for _, e := range idx.Edges {
		if e.From == "0002" && e.To == "0001" && e.Relation == graph.RelationRequires {
			hasRequires = true
		}
	}
	if !hasRequires {
		t.Error("expected requires edge from 0002 to 0001")
	}
}

func TestBuild_InverseSupersedes(t *testing.T) {
	tmp := t.TempDir()

	writeADR(t, tmp, "0001-new.md", `---
status: accepted
date: 2026-01-01
decision-makers: Alice
consulted:
informed:
---

# New Decision
`)
	writeADR(t, tmp, "0002-old.md", `---
status: superseded by ADR-0001
date: 2025-01-01
decision-makers: Alice
consulted:
informed:
---

# Old Decision
`)

	graphFile := filepath.Join(tmp, "adr-graph.json")
	_, err := index.Build(tmp, graphFile)
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}

	idx, err := graph.Load(graphFile)
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}

	// Should have superseded_by edge: 0002 -> 0001
	// And supersedes edge: 0001 -> 0002
	var hasSupersededBy, hasSupersedes bool
	for _, e := range idx.Edges {
		if e.From == "0002" && e.To == "0001" && e.Relation == graph.RelationSupersededBy {
			hasSupersededBy = true
		}
		if e.From == "0001" && e.To == "0002" && e.Relation == graph.RelationSupersedes {
			hasSupersedes = true
		}
	}
	if !hasSupersededBy {
		t.Error("expected superseded_by edge from 0002 to 0001")
	}
	if !hasSupersedes {
		t.Error("expected supersedes edge from 0001 to 0002")
	}

	// Check inverse field on node
	node0001 := idx.Nodes["0001"]
	if node0001 == nil {
		t.Fatal("node 0001 not found")
	}
	if node0001.Supersedes != "0002" {
		t.Errorf("expected Supersedes=0002, got %q", node0001.Supersedes)
	}
}

func TestBuild_SkipsTemplates(t *testing.T) {
	tmp := t.TempDir()

	writeADR(t, tmp, "adr-template.md", "# Template\n")
	writeADR(t, tmp, "adr-template-bare.md", "# Bare template\n")
	writeADR(t, tmp, "0001-real.md", `---
status: accepted
date: 2026-01-01
decision-makers: Alice
consulted:
informed:
---

# Real Decision
`)

	graphFile := filepath.Join(tmp, "adr-graph.json")
	_, err := index.Build(tmp, graphFile)
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}

	idx, err := graph.Load(graphFile)
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}

	if len(idx.Nodes) != 1 {
		t.Errorf("expected 1 node (template files skipped), got %d", len(idx.Nodes))
	}
}
