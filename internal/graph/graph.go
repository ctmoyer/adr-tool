package graph

import (
	"encoding/json"
	"os"
	"time"
)

// ADRNode represents a single parsed MADR decision file.
type ADRNode struct {
	ID             string   `json:"id"`              // "0001" — 4-digit prefix from filename
	Filename       string   `json:"filename"`        // "0001-use-postgresql.md"
	Title          string   `json:"title"`           // H1 heading text, stripped of leading "# "
	Status         string   `json:"status"`          // raw value from front matter status field
	Date           string   `json:"date"`            // YYYY-MM-DD string from front matter
	DecisionMakers []string `json:"decision_makers"` // parsed from decision-makers front matter field
	Consulted      []string `json:"consulted"`       // parsed from consulted front matter field
	Informed       []string `json:"informed"`        // parsed from informed front matter field

	// Relationship fields — populated during parsing and index resolution
	SupersededBy string   `json:"superseded_by,omitempty"` // ID of superseding ADR, if any
	Supersedes   string   `json:"supersedes,omitempty"`    // ID of ADR this one supersedes (inverse, resolved at index build time)
	RelatesTo    []string `json:"relates_to,omitempty"`    // from "relates-to" front matter field
	Requires     []string `json:"requires,omitempty"`      // from "requires" front matter field
	Constrains   []string `json:"constrains,omitempty"`    // from "constrains" front matter field
	BodyLinks    []string `json:"body_links,omitempty"`    // ADR IDs linked from Markdown body
}

// Edge represents a directed relationship between two ADR nodes.
type Edge struct {
	From     string `json:"from"`     // source ADR ID
	To       string `json:"to"`       // target ADR ID
	Relation string `json:"relation"` // see Relation constants below
}

// Relation constants — the full set of typed edge labels.
const (
	RelationSupersedes   = "supersedes"
	RelationSupersededBy = "superseded_by"
	RelatesTo            = "relates_to"
	RelationRequires     = "requires"
	RelationConstrains   = "constrains"
	RelationLinksTo      = "links_to"
)

// GraphIndex is the root persisted artifact written to adr-graph.json.
type GraphIndex struct {
	Version   string              `json:"version"`    // schema version string, currently "1"
	UpdatedAt string              `json:"updated_at"` // RFC3339 timestamp of last index build
	ADRDir    string              `json:"adr_dir"`    // the directory that was scanned
	Nodes     map[string]*ADRNode `json:"nodes"`      // keyed by ID ("0001", "0002", ...)
	Edges     []Edge              `json:"edges"`
}

// Subgraph is an in-memory query result: a focal set of nodes plus all
// nodes and edges reachable within the requested depth.
type Subgraph struct {
	Focal []string            `json:"focal"` // focal node IDs
	Nodes map[string]*ADRNode `json:"nodes"`
	Edges []Edge              `json:"edges"`
}

// NewGraphIndex returns an empty GraphIndex with version and timestamp set.
func NewGraphIndex(adrDir string) *GraphIndex {
	return &GraphIndex{
		Version:   "1",
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		ADRDir:    adrDir,
		Nodes:     make(map[string]*ADRNode),
		Edges:     []Edge{},
	}
}

// Save writes the GraphIndex to the given file path as indented JSON.
func (g *GraphIndex) Save(path string) error {
	data, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Load reads a GraphIndex from the given file path.
func Load(path string) (*GraphIndex, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var g GraphIndex
	if err := json.Unmarshal(data, &g); err != nil {
		return nil, err
	}
	return &g, nil
}
