package parser_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ctmoyer/adr-tool/internal/parser"
)

const sampleADR = `---
status: accepted
date: 2026-01-15
decision-makers: Alice, Bob
consulted: Carol
informed: Dave
relates-to: 0002
requires: 0003
constrains: 0004
---

# Use PostgreSQL

## Context and Problem Statement

We need a database.

## Decision Outcome

Chosen option: "PostgreSQL", because it is reliable.

See also [connection pooling](0003-connection-pooling.md) and [pgBouncer](0005-pgbouncer.md).
`

func writeTempADR(t *testing.T, name, content string) (string, string) {
	t.Helper()
	tmp := t.TempDir()
	path := filepath.Join(tmp, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	return path, name
}

func TestParseFile_AllFields(t *testing.T) {
	path, name := writeTempADR(t, "0001-use-postgresql.md", sampleADR)
	node, err := parser.ParseFile(path, name)
	if err != nil {
		t.Fatalf("ParseFile error: %v", err)
	}
	if node == nil {
		t.Fatal("expected node, got nil")
	}

	if node.ID != "0001" {
		t.Errorf("ID: want 0001, got %s", node.ID)
	}
	if node.Filename != name {
		t.Errorf("Filename: want %s, got %s", name, node.Filename)
	}
	if node.Title != "Use PostgreSQL" {
		t.Errorf("Title: want 'Use PostgreSQL', got %q", node.Title)
	}
	if node.Status != "accepted" {
		t.Errorf("Status: want 'accepted', got %q", node.Status)
	}
	if node.Date != "2026-01-15" {
		t.Errorf("Date: want '2026-01-15', got %q", node.Date)
	}
	if len(node.DecisionMakers) != 2 || node.DecisionMakers[0] != "Alice" || node.DecisionMakers[1] != "Bob" {
		t.Errorf("DecisionMakers: want [Alice Bob], got %v", node.DecisionMakers)
	}
	if len(node.Consulted) != 1 || node.Consulted[0] != "Carol" {
		t.Errorf("Consulted: want [Carol], got %v", node.Consulted)
	}
	if len(node.Informed) != 1 || node.Informed[0] != "Dave" {
		t.Errorf("Informed: want [Dave], got %v", node.Informed)
	}
	if len(node.RelatesTo) != 1 || node.RelatesTo[0] != "0002" {
		t.Errorf("RelatesTo: want [0002], got %v", node.RelatesTo)
	}
	if len(node.Requires) != 1 || node.Requires[0] != "0003" {
		t.Errorf("Requires: want [0003], got %v", node.Requires)
	}
	if len(node.Constrains) != 1 || node.Constrains[0] != "0004" {
		t.Errorf("Constrains: want [0004], got %v", node.Constrains)
	}
}

func TestParseFile_SupersededBy(t *testing.T) {
	content := `---
status: superseded by ADR-0005
date: 2025-01-01
decision-makers: Alice
consulted:
informed:
---

# Old Decision
`
	path, name := writeTempADR(t, "0002-old.md", content)
	node, err := parser.ParseFile(path, name)
	if err != nil {
		t.Fatalf("ParseFile error: %v", err)
	}
	if node.SupersededBy != "0005" {
		t.Errorf("SupersededBy: want 0005, got %q", node.SupersededBy)
	}
}

func TestParseFile_BodyLinks(t *testing.T) {
	path, name := writeTempADR(t, "0001-use-postgresql.md", sampleADR)
	node, err := parser.ParseFile(path, name)
	if err != nil {
		t.Fatalf("ParseFile error: %v", err)
	}
	// Should find 0003 and 0005 from body links (not 0001 = self)
	found := map[string]bool{}
	for _, id := range node.BodyLinks {
		found[id] = true
	}
	if !found["0003"] {
		t.Errorf("expected body link to 0003, got %v", node.BodyLinks)
	}
	if !found["0005"] {
		t.Errorf("expected body link to 0005, got %v", node.BodyLinks)
	}
	if found["0001"] {
		t.Error("should not include self-link 0001 in BodyLinks")
	}
}

func TestParseFile_BodyLinks_AllStyles(t *testing.T) {
	content := `---
status: accepted
date: 2026-01-01
decision-makers: Alice
consulted:
informed:
---

# Test Link Styles

Standard hyperlink: [Use Go](0001-use-go.md)
Deep relative path: [Use Go](../../docs/decisions/0001-use-go.md)
Wikilink slug: [[0002-persist-graph-as-json]]
Wikilink with display text: [[0003-graph-index-data-model|Data Model]]
Wikilink bare ID: [[0004]]
Self-link should be excluded: [[0010-self]]
`
	path, name := writeTempADR(t, "0010-self.md", content)
	node, err := parser.ParseFile(path, name)
	if err != nil {
		t.Fatalf("ParseFile error: %v", err)
	}

	found := map[string]bool{}
	for _, id := range node.BodyLinks {
		found[id] = true
	}

	cases := []struct {
		id   string
		desc string
	}{
		{"0001", "standard hyperlink [text](0001-foo.md)"},
		{"0002", "wikilink slug [[0002-foo]]"},
		{"0003", "wikilink with display text [[0003-foo|Display]]"},
		{"0004", "wikilink bare ID [[0004]]"},
	}
	for _, tc := range cases {
		if !found[tc.id] {
			t.Errorf("expected body link %s from %s, got %v", tc.id, tc.desc, node.BodyLinks)
		}
	}
	if found["0010"] {
		t.Error("self-link 0010 should not appear in BodyLinks")
	}
	// 0001 should appear only once even though linked via hyperlink and could match relative path
	count := 0
	for _, id := range node.BodyLinks {
		if id == "0001" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("0001 should appear exactly once, got %d", count)
	}
}

func TestParseFile_NonADRFilename(t *testing.T) {
	path, name := writeTempADR(t, "adr-template.md", "# Template\n")
	node, err := parser.ParseFile(path, name)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if node != nil {
		t.Errorf("expected nil for non-ADR filename, got %+v", node)
	}
}
