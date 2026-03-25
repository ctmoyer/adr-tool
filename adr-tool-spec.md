# ADR Tool — Implementation Specification

This document is a complete, self-contained specification for implementing the `adr` CLI tool in Go.
It is written to be consumed directly by a code-generation agent with no prior context.
Do not assume any specific working directory — implement the project in whatever directory you are given.

---

## Table of Contents

1. [Overview](#1-overview)
2. [Repository Layout](#2-repository-layout)
3. [Go Module and Dependencies](#3-go-module-and-dependencies)
4. [Data Model](#4-data-model)
5. [Config File](#5-config-file)
6. [Parser](#6-parser)
7. [Graph Index](#7-graph-index)
8. [Query / Subgraph Extraction](#8-query--subgraph-extraction)
9. [Render Interface and Implementations](#9-render-interface-and-implementations)
10. [Commands](#10-commands)
11. [Main Entrypoint](#11-main-entrypoint)
12. [Bootstrap ADR Files](#12-bootstrap-adr-files)
13. [Build, Test, and Install](#13-build-test-and-install)
14. [Implementation Checklist](#14-implementation-checklist)

---

## 1. Overview

`adr` is a CLI tool for working with MADR (Markdown Architectural Decision Records) v4.0.0 files.

It does three things:

1. **Indexes** a folder of MADR files into a persistent JSON graph (`adr-graph.json`), capturing nodes (decisions) and typed edges (relationships between decisions).
2. **Queries** that graph to extract subgraphs centered on one or more focal nodes, with configurable depth.
3. **Renders** those subgraphs in multiple output formats: Mermaid diagram, Graphviz DOT, hierarchical text tree, and JSON.

**Key properties:**
- Single binary, no runtime required on target machines
- One external dependency: `gopkg.in/yaml.v3`
- All other functionality uses Go stdlib
- Module path: `github.com/chrismoyer/adr-tool`
- Binary name: `adr`
- Go version: 1.22

---

## 2. Repository Layout

```
.
├── cmd/
│   └── adr/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── parser/
│   │   └── parser.go
│   ├── graph/
│   │   ├── graph.go
│   │   └── index.go
│   ├── query/
│   │   └── query.go
│   └── render/
│       ├── render.go
│       ├── text.go
│       ├── mermaid.go
│       ├── dot.go
│       └── json.go
├── docs/
│   └── decisions/
│       ├── .markdownlint.yml
│       ├── adr-template.md
│       ├── adr-template-bare.md
│       ├── 0000-use-madr.md
│       ├── 0001-use-go.md
│       ├── 0002-persist-graph-as-json.md
│       └── 0003-graph-index-data-model.md
├── go.mod
├── go.sum
└── README.md
```

### File purposes

| File | Purpose |
|---|---|
| `cmd/adr/main.go` | Entry point. Parses top-level flags and dispatches to subcommands. |
| `internal/config/config.go` | Reads and writes `.adr.toml` config file at the project root. |
| `internal/parser/parser.go` | Parses a single MADR `.md` file into an `ADRNode` struct. |
| `internal/graph/graph.go` | Defines `ADRNode`, `Edge`, `GraphIndex`, `Subgraph` types. JSON serde. |
| `internal/graph/index.go` | Scans a directory, calls parser, builds and persists `GraphIndex`. |
| `internal/query/query.go` | Extracts a `Subgraph` from a `GraphIndex` given focal IDs and depth. |
| `internal/render/render.go` | Defines the `Renderer` interface and a `NewRenderer(format string)` factory. |
| `internal/render/text.go` | `TextRenderer` — hierarchical text tree output. |
| `internal/render/mermaid.go` | `MermaidRenderer` — Mermaid flowchart output. |
| `internal/render/dot.go` | `DotRenderer` — Graphviz DOT output. |
| `internal/render/json.go` | `JSONRenderer` — JSON subgraph output. |

---

## 3. Go Module and Dependencies

### `go.mod`

```
module github.com/chrismoyer/adr-tool

go 1.22

require gopkg.in/yaml.v3 v3.0.1
```

Run `go mod tidy` after creating this file to generate `go.sum`.

### External dependencies

Only one: `gopkg.in/yaml.v3`. Used exclusively in `internal/parser/parser.go` to unmarshal YAML front matter.

Everything else — JSON encoding, regex, filepath walking, flag parsing, string manipulation — uses Go stdlib.

---

## 4. Data Model

All types live in `internal/graph/graph.go`.

```go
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
    Version   string               `json:"version"`    // schema version string, currently "1"
    UpdatedAt string               `json:"updated_at"` // RFC3339 timestamp of last index build
    ADRDir    string               `json:"adr_dir"`    // the directory that was scanned
    Nodes     map[string]*ADRNode  `json:"nodes"`      // keyed by ID ("0001", "0002", ...)
    Edges     []Edge               `json:"edges"`
}

// Subgraph is an in-memory query result: a focal set of nodes plus all
// nodes and edges reachable within the requested depth.
type Subgraph struct {
    Focal []string             `json:"focal"` // focal node IDs
    Nodes map[string]*ADRNode  `json:"nodes"`
    Edges []Edge               `json:"edges"`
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
```

---

## 5. Config File

### Format

`.adr.toml` is placed at the working directory root (the project using the tool, not the tool's own source directory).

```toml
[adr]
dir = "docs/decisions"
graph_file = "docs/decisions/adr-graph.json"
```

### `internal/config/config.go`

```go
package config

import (
    "fmt"
    "os"
    "strings"
)

const DefaultDir       = "docs/decisions"
const DefaultGraphFile = "docs/decisions/adr-graph.json"
const ConfigFilename   = ".adr.toml"

type Config struct {
    Dir       string
    GraphFile string
}

// Load reads .adr.toml from the current working directory.
// If the file does not exist, returns defaults without error.
func Load() (*Config, error) {
    cfg := &Config{Dir: DefaultDir, GraphFile: DefaultGraphFile}
    data, err := os.ReadFile(ConfigFilename)
    if os.IsNotExist(err) {
        return cfg, nil
    }
    if err != nil {
        return nil, err
    }
    for _, line := range strings.Split(string(data), "\n") {
        line = strings.TrimSpace(line)
        if strings.HasPrefix(line, "dir") {
            cfg.Dir = extractTOMLValue(line)
        }
        if strings.HasPrefix(line, "graph_file") {
            cfg.GraphFile = extractTOMLValue(line)
        }
    }
    return cfg, nil
}

// Save writes .adr.toml to the current working directory.
func Save(cfg *Config) error {
    content := fmt.Sprintf("[adr]\ndir = %q\ngraph_file = %q\n", cfg.Dir, cfg.GraphFile)
    return os.WriteFile(ConfigFilename, []byte(content), 0644)
}

// extractTOMLValue parses the value from a line like: key = "value"
func extractTOMLValue(line string) string {
    parts := strings.SplitN(line, "=", 2)
    if len(parts) != 2 {
        return ""
    }
    v := strings.TrimSpace(parts[1])
    v = strings.Trim(v, `"`)
    return v
}
```

**Notes:**
- Do not use a TOML library. The config format is simple enough to parse with string splitting.
- `Load` never returns an error if the file is absent — it returns defaults silently, so `adr index` and `adr show` work in any directory without requiring `adr init` first.
- When `--dir` is passed on the command line, the command updates the config file via `Save` after overriding `cfg.Dir` and recomputing `cfg.GraphFile` as `cfg.Dir + "/adr-graph.json"`.

---

## 6. Parser

### `internal/parser/parser.go`

Parses a single MADR `.md` file into an `ADRNode`.

```go
package parser

import (
    "os"
    "regexp"
    "strings"

    "github.com/chrismoyer/adr-tool/internal/graph"
    "gopkg.in/yaml.v3"
)

// filenameIDRe matches the 4-digit prefix of an ADR filename.
var filenameIDRe = regexp.MustCompile(`^(\d{4})-`)

// bodyLinkRe matches relative Markdown links to other ADR files: [text](NNNN-title.md)
var bodyLinkRe = regexp.MustCompile(`\[.*?\]\((?:\.\.?/)?(\d{4}-[^)]+\.md)\)`)

// supersededByRe extracts the target ID from status strings like
// "superseded by ADR-0005" or "superseded by ADR 0005" or "superseded by 0005"
var supersededByRe = regexp.MustCompile(`(?i)superseded\s+by\s+(?:ADR[-\s]?)?(\d{4})`)

// frontMatter is the raw YAML struct used for unmarshalling.
// Fields use yaml tags matching MADR v4 front matter field names.
type frontMatter struct {
    Status         string `yaml:"status"`
    Date           string `yaml:"date"`
    DecisionMakers string `yaml:"decision-makers"`
    Consulted      string `yaml:"consulted"`
    Informed       string `yaml:"informed"`
    RelatesTo      string `yaml:"relates-to"`
    Requires       string `yaml:"requires"`
    Constrains     string `yaml:"constrains"`
}

// ParseFile reads a MADR file at path and returns an ADRNode.
// Returns an error if the file cannot be read.
// Files that do not match the NNNN- filename pattern are skipped (return nil, nil).
func ParseFile(path string, filename string) (*graph.ADRNode, error) {
    m := filenameIDRe.FindStringSubmatch(filename)
    if m == nil {
        return nil, nil // not an ADR file (e.g. adr-template.md)
    }
    id := m[1]

    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    content := string(data)

    fm, body := splitFrontMatter(content)

    node := &graph.ADRNode{
        ID:       id,
        Filename: filename,
    }

    // Unmarshal front matter
    if fm != "" {
        var raw frontMatter
        if err := yaml.Unmarshal([]byte(fm), &raw); err == nil {
            node.Status         = strings.TrimSpace(raw.Status)
            node.Date           = strings.TrimSpace(raw.Date)
            node.DecisionMakers = splitCSV(raw.DecisionMakers)
            node.Consulted      = splitCSV(raw.Consulted)
            node.Informed       = splitCSV(raw.Informed)
            node.RelatesTo      = splitCSV(raw.RelatesTo)
            node.Requires       = splitCSV(raw.Requires)
            node.Constrains     = splitCSV(raw.Constrains)
        }
    }

    // Extract superseded_by from status field
    if sm := supersededByRe.FindStringSubmatch(node.Status); sm != nil {
        node.SupersededBy = sm[1]
    }

    // Extract H1 title from body
    node.Title = extractH1(body)

    // Extract body links to other ADR files
    node.BodyLinks = extractBodyLinks(body, id)

    return node, nil
}

// splitFrontMatter splits the content into (frontMatterYAML, body).
// Front matter is the content between the first and second "---" lines.
// If no front matter is found, returns ("", content).
func splitFrontMatter(content string) (string, string) {
    lines := strings.Split(content, "\n")
    if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
        return "", content
    }
    for i := 1; i < len(lines); i++ {
        if strings.TrimSpace(lines[i]) == "---" {
            fm := strings.Join(lines[1:i], "\n")
            body := strings.Join(lines[i+1:], "\n")
            return fm, body
        }
    }
    return "", content
}

// extractH1 returns the text of the first H1 heading found in the body.
func extractH1(body string) string {
    for _, line := range strings.Split(body, "\n") {
        if strings.HasPrefix(line, "# ") {
            return strings.TrimPrefix(line, "# ")
        }
    }
    return ""
}

// extractBodyLinks returns a deduplicated list of ADR IDs found as
// relative Markdown links in the body, excluding the node's own ID.
func extractBodyLinks(body string, selfID string) []string {
    matches := bodyLinkRe.FindAllStringSubmatch(body, -1)
    seen := map[string]bool{}
    var result []string
    for _, m := range matches {
        linkedFilename := m[1]
        // Extract the 4-digit ID from the linked filename
        idm := filenameIDRe.FindStringSubmatch(linkedFilename)
        if idm == nil {
            continue
        }
        linkedID := idm[1]
        if linkedID == selfID || seen[linkedID] {
            continue
        }
        seen[linkedID] = true
        result = append(result, linkedID)
    }
    return result
}

// splitCSV splits a comma-separated string into trimmed, non-empty parts.
func splitCSV(s string) []string {
    if strings.TrimSpace(s) == "" {
        return nil
    }
    parts := strings.Split(s, ",")
    var result []string
    for _, p := range parts {
        p = strings.TrimSpace(p)
        if p != "" {
            result = append(result, p)
        }
    }
    return result
}
```

---

## 7. Graph Index

### `internal/graph/index.go`

Scans a directory, calls the parser on each file, builds the full `GraphIndex`, resolves inverse edges, and writes `adr-graph.json`.

```go
package graph

import (
    "fmt"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "time"

    "github.com/chrismoyer/adr-tool/internal/parser"
)

// Build scans adrDir for MADR files, parses them, builds the GraphIndex,
// and writes it to graphFile. Returns a summary string on success.
func Build(adrDir string, graphFile string) (string, error) {
    entries, err := os.ReadDir(adrDir)
    if err != nil {
        return "", fmt.Errorf("cannot read ADR directory %q: %w", adrDir, err)
    }

    idx := NewGraphIndex(adrDir)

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
func buildEdges(nodes map[string]*ADRNode) []Edge {
    var edges []Edge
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
        edges = append(edges, Edge{From: from, To: to, Relation: relation})
    }

    for id, node := range nodes {
        if node.SupersededBy != "" {
            addEdge(id, node.SupersededBy, RelationSupersededBy)
            addEdge(node.SupersededBy, id, RelationSupersedes)
            // Set inverse on the target node struct as well
            if target, ok := nodes[node.SupersededBy]; ok {
                if target.Supersedes == "" {
                    target.Supersedes = id
                }
            }
        }
        for _, rel := range node.RelatesTo {
            addEdge(id, rel, RelatesTo)
        }
        for _, req := range node.Requires {
            addEdge(id, req, RelationRequires)
        }
        for _, con := range node.Constrains {
            addEdge(id, con, RelationConstrains)
        }
        for _, link := range node.BodyLinks {
            addEdge(id, link, RelationLinksTo)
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
```

---

## 8. Query / Subgraph Extraction

### `internal/query/query.go`

Extracts a `Subgraph` from a `GraphIndex` via BFS from one or more focal node IDs.

```go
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
        id, err := resolveOne(idx, input)
        if err != nil {
            return nil, err
        }
        result = append(result, id)
    }
    return result, nil
}

func resolveOne(idx *graph.GraphIndex, input string) (string, error) {
    // Exact 4-digit ID match
    if _, ok := idx.Nodes[input]; ok {
        return input, nil
    }
    // Partial match against ID prefix of filename or title
    input = strings.ToLower(input)
    var matches []string
    for id, node := range idx.Nodes {
        if strings.Contains(strings.ToLower(node.Filename), input) ||
            strings.Contains(strings.ToLower(node.Title), input) {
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
```

---

## 9. Render Interface and Implementations

### `internal/render/render.go`

```go
package render

import (
    "fmt"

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
```

---

### `internal/render/text.go`

Produces a hierarchical text tree. The focal node(s) are roots; edges are rendered as indented branches. For non-focal nodes reached via BFS, use a flat list after the tree if they are not reachable from the focal nodes directly.

**Exact output format:**

```
0001 Use PostgreSQL [accepted]
├── supersedes      → 0000 Use SQLite [deprecated]
├── requires        → 0003 Use connection pooling [accepted]
└── links_to        → 0005 Use pgBouncer [proposed]
```

Rules:
- Each line after the root uses `├── ` for all but the last, and `└── ` for the last edge from that node.
- The relation label is left-padded to 16 characters for alignment.
- Each target is formatted as `ID Title [status]`.
- If a node has no edges, print just the root line with no children.
- For a full graph render (`adr graph`), print each node as a root in sorted ID order, showing only its outgoing edges.

```go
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
```

---

### `internal/render/mermaid.go`

Produces a Mermaid `graph TD` flowchart.

**Exact output format:**

```
graph TD
  N0001["0001: Use PostgreSQL<br/>[accepted]"]
  N0000["0000: Use SQLite<br/>[deprecated]"]
  N0003["0003: Use connection pooling<br/>[accepted]"]
  N0001 -->|supersedes| N0000
  N0001 -->|requires| N0003
```

Rules:
- Node IDs in Mermaid must start with a letter; prefix with `N` (e.g., `N0001`).
- Node labels use `"ID: Title<br/>[status]"` syntax.
- Each edge is `From -->|relation| To`.
- Sort nodes by ID, then edges by From then To for deterministic output.
- Wrap in a fenced code block when writing to a Markdown file, but output raw when writing to stdout (so the caller can decide).
- For this tool, always output raw (no fences).

```go
package render

import (
    "fmt"
    "sort"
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
```

---

### `internal/render/dot.go`

Produces a Graphviz DOT digraph.

**Exact output format:**

```dot
digraph ADR {
  rankdir=LR;
  node [shape=box fontname="Helvetica"];
  "0001" [label="0001\nUse PostgreSQL\naccepted"];
  "0000" [label="0000\nUse SQLite\ndeprecated" style=dashed];
  "0001" -> "0000" [label="supersedes"];
}
```

Rules:
- `rankdir=LR` for left-to-right layout.
- Nodes with status `deprecated` or `superseded*` get `style=dashed`.
- Nodes with status `accepted` get no extra style.
- Nodes with status `proposed` get `style=dotted`.
- Label uses `\n` as separator: `ID\nTitle\nStatus`.
- Sort nodes by ID, edges by From then To.

```go
package render

import (
    "fmt"
    "sort"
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
```

---

### `internal/render/json.go`

Serializes the `Subgraph` as indented JSON.

```go
package render

import (
    "encoding/json"

    "github.com/chrismoyer/adr-tool/internal/graph"
)

type JSONRenderer struct{}

func (r *JSONRenderer) Render(sub *graph.Subgraph) (string, error) {
    data, err := json.MarshalIndent(sub, "", "  ")
    if err != nil {
        return "", err
    }
    return string(data), nil
}
```

---

### Shared helpers in `render` package

Add these helper functions to `render.go` (or a `helpers.go` file in the `render` package). They are used by multiple renderers.

```go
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
```

---

## 10. Commands

### Command structure

Use Go's `flag` package for top-level flags and a manual subcommand dispatch in `main`. Do not use a third-party CLI framework.

Pattern:
```go
switch subcommand {
case "init":   runInit(args)
case "index":  runIndex(args)
case "show":   runShow(args)
case "list":   runList(args)
case "graph":  runGraph(args)
default:       printUsage(); os.Exit(1)
}
```

Each `run*` function takes `[]string` (the remaining args after the subcommand name) and creates its own `flag.FlagSet`.

---

### `adr init`

```
adr init [--dir <path>]
```

Behavior:
1. Load existing config (or defaults if `.adr.toml` absent).
2. If `--dir` is provided, override `cfg.Dir` and set `cfg.GraphFile = cfg.Dir + "/adr-graph.json"`.
3. Write `.adr.toml`.
4. Run the index build (same as `adr index`).
5. Print: `Initialized. Config written to .adr.toml`
6. Print the index summary line.

Idempotent: safe to run multiple times.

---

### `adr index`

```
adr index [--dir <path>]
```

Behavior:
1. Load config. Override `dir` if `--dir` provided (and save updated config).
2. Call `graph.Build(cfg.Dir, cfg.GraphFile)`.
3. Print the summary string returned by `Build`.
4. Exit 0 on success, 1 on error (print error to stderr).

---

### `adr show`

```
adr show <id> [--depth <n>] [--format <fmt>] [--dir <path>]
```

Behavior:
1. Load config. Override dir if `--dir` provided.
2. Load `adr-graph.json` via `graph.Load(cfg.GraphFile)`. If file not found, print:
   `Graph index not found. Run 'adr index' first.` and exit 1.
3. Resolve `<id>` to a canonical ADR ID via `query.resolveOne`.
4. Call `query.Extract` with `Depth` (default 1), `FocalIDs: []string{id}`.
5. Render with `render.NewRenderer(format)` (default `"mermaid"`).
6. Print to stdout.

Flags:
- `--depth` int, default 1
- `--format` string, default `"mermaid"`
- `--dir` string, default `""`

---

### `adr list`

```
adr list [--status <status>] [--dir <path>]
```

Behavior:
1. Load config.
2. Load graph index.
3. Filter nodes by `--status` if provided (case-insensitive prefix match: `--status accepted` matches `"accepted"` and `"accepted 2024"`).
4. Sort by ID.
5. Print a table to stdout:

```
ID    Title                          Status      Date        Edges
0000  Use MADR                       accepted    2026-03-24  0
0001  Use Go for the ADR CLI         accepted    2026-03-24  1
```

Column widths: ID=5, Title=40 (truncated with `…` if longer), Status=20, Date=12, Edges=5.
Use `fmt.Printf` with fixed-width format strings. Print a header row and a separator line of dashes.

---

### `adr graph`

```
adr graph [--format <fmt>] [--status <status>] [--dir <path>]
```

Behavior:
1. Load config.
2. Load graph index.
3. Construct a `Subgraph` containing all nodes (filtered by `--status` if provided) and all edges between them.
4. Render with `render.NewRenderer(format)` (default `"mermaid"`).
5. Print to stdout.

This does NOT go through `query.Extract` — it directly assembles the full subgraph from the index.

---

## 11. Main Entrypoint

### `cmd/adr/main.go`

```go
package main

import (
    "fmt"
    "os"
)

const usage = `adr — MADR graph CLI

Usage:
  adr init   [--dir <path>]
  adr index  [--dir <path>]
  adr show   <id> [--depth <n>] [--format <fmt>] [--dir <path>]
  adr list   [--status <status>] [--dir <path>]
  adr graph  [--format <fmt>] [--status <status>] [--dir <path>]

Formats: mermaid (default), text, dot, json
`

func main() {
    if len(os.Args) < 2 {
        fmt.Fprint(os.Stderr, usage)
        os.Exit(1)
    }

    subcommand := os.Args[1]
    args := os.Args[2:]

    switch subcommand {
    case "init":
        runInit(args)
    case "index":
        runIndex(args)
    case "show":
        runShow(args)
    case "list":
        runList(args)
    case "graph":
        runGraph(args)
    case "--help", "-h", "help":
        fmt.Fprint(os.Stdout, usage)
    default:
        fmt.Fprintf(os.Stderr, "unknown subcommand %q\n\n%s", subcommand, usage)
        os.Exit(1)
    }
}
```

Implement `runInit`, `runIndex`, `runShow`, `runList`, `runGraph` as functions in the same `main` package, either in `main.go` or in separate files within `cmd/adr/` (e.g., `cmd/adr/commands.go`). Keep `main.go` to just the dispatch above.

Each `run*` function:
- Creates a `flag.FlagSet` named after the subcommand with `flag.ContinueOnError`.
- Parses flags from `args`.
- Loads config, performs work, prints to stdout or stderr.
- Calls `os.Exit(1)` on error after printing the error to stderr.

---

## 12. Bootstrap ADR Files

These four files go in `docs/decisions/` in the tool's own repository. They are the first corpus the tool indexes against itself. Write them verbatim.

---

### `docs/decisions/.markdownlint.yml`

```yaml
default: true
MD013: false
MD024: false
```

---

### `docs/decisions/adr-template.md`

Copy verbatim from https://github.com/adr/madr/blob/4.0.0/template/adr-template.md
(The full MADR v4.0.0 template with guidance text and YAML front matter placeholders.)

---

### `docs/decisions/adr-template-bare.md`

Copy verbatim from https://github.com/adr/madr/blob/4.0.0/template/adr-template-bare.md

---

### `docs/decisions/0000-use-madr.md`

```markdown
---
status: accepted
date: 2026-03-24
decision-makers: Chris Moyer
consulted:
informed:
---

# Use Markdown Architectural Decision Records

## Context and Problem Statement

This tool needs a structured format for recording its own architectural decisions in a way that is version-controlled, human-readable, and parseable by the tool itself.

## Considered Options

* Markdown Architectural Decision Records (MADR) v4.0.0
* Michael Nygard's ADR format
* No structured decision records

## Decision Outcome

Chosen option: "Markdown Architectural Decision Records (MADR) v4.0.0", because it is the format this tool is built to parse and support, making it the natural choice for the tool's own decision log.

### Consequences

* Good, because the tool can index and graph its own decisions, serving as a live demo.
* Good, because YAML front matter is machine-readable for status, date, and relationship fields.
* Neutral, because authors must remember to update the status field as decisions evolve.
```

---

### `docs/decisions/0001-use-go.md`

```markdown
---
status: accepted
date: 2026-03-24
decision-makers: Chris Moyer
consulted:
informed:
---

# Use Go for the CLI Implementation

## Context and Problem Statement

The ADR CLI tool needs to be portable across projects and machines without requiring a language runtime to be installed. It must parse files, build a graph, and render output quickly, and must be implementable by a code-generation agent from a spec.

## Considered Options

* Go
* Python
* Rust

## Decision Outcome

Chosen option: "Go", because it produces a single statically-linked binary with no runtime dependency, has a comprehensive standard library, compiles quickly, and is straightforward for a code-generation agent to implement from a structured spec.

### Consequences

* Good, because the binary runs on any machine without installing Go.
* Good, because one external dependency only: gopkg.in/yaml.v3.
* Good, because cross-compilation to Linux/Windows/macOS is trivial.
* Bad, because binary is slightly larger than an equivalent Rust binary (~5-10 MB).
```

---

### `docs/decisions/0002-persist-graph-as-json.md`

```markdown
---
status: accepted
date: 2026-03-24
decision-makers: Chris Moyer
consulted:
informed:
---

# Persist the Graph Index as JSON

## Context and Problem Statement

The graph index needs to be persisted between CLI invocations so that `adr show` and `adr list` do not require a full re-parse every time. The format must be human-readable, git-trackable, and parseable by the Go standard library without additional dependencies.

## Considered Options

* JSON file (adr-graph.json)
* SQLite database
* Both JSON and SQLite

## Decision Outcome

Chosen option: "JSON file", because it is human-readable, can be committed to git for review, requires no external library (Go stdlib encoding/json), and is fast enough for corpora of hundreds of ADRs.

### Consequences

* Good, because adr-graph.json can be diffed in pull requests to see what relationships changed.
* Good, because no database driver or file format library needed.
* Good, because the file is portable — copy the folder, get the index.
* Neutral, because full re-index is required to update (no partial updates), which is acceptable given typical ADR corpus sizes.
* Bad, because JSON is not suitable for complex graph queries at scale; a future migration to SQLite is reasonable if the corpus exceeds ~1000 ADRs.
```

---

### `docs/decisions/0003-graph-index-data-model.md`

```markdown
---
status: accepted
date: 2026-03-24
decision-makers: Chris Moyer
consulted:
informed:
---

# Graph Index Data Model

## Context and Problem Statement

The graph index must represent ADR nodes with their parsed metadata and typed directed edges between nodes. The model must support both automatically inferred relationships (from status fields and body links) and explicitly declared relationships (from front matter fields), and must be extensible as new relationship types are introduced.

## Decision Outcome

Chosen option: nodes keyed by 4-digit ID in a map, with a flat edge list of typed directed edges.

The node struct captures all MADR v4 front matter fields plus inferred relationship fields. The edge list uses string constants for relation types: supersedes, superseded_by, relates_to, requires, constrains, links_to.

### Consequences

* Good, because the flat edge list is easy to serialize, filter, and extend with new relation types.
* Good, because both inferred and explicit relationships use the same Edge struct — no special cases in rendering code.
* Good, because adding a new front matter relationship field (e.g., "implements:") requires only adding a field to ADRNode and a case in buildEdges.
* Neutral, because supersedes/superseded_by are stored as both a node field and edges — redundant but makes both directions fast to access.

## More Information

Relationship types sourced from:
- `status` field: superseded_by (and inverse: supersedes)
- `relates-to` front matter field: relates_to
- `requires` front matter field: requires
- `constrains` front matter field: constrains
- Markdown body links to NNNN-*.md files: links_to
```

---

## 13. Build, Test, and Install

### Build

```bash
go build -o adr ./cmd/adr
```

Produces a binary named `adr` in the current directory.

### Cross-compile

```bash
GOOS=linux   GOARCH=amd64 go build -o adr-linux-amd64 ./cmd/adr
GOOS=darwin  GOARCH=arm64 go build -o adr-darwin-arm64 ./cmd/adr
GOOS=windows GOARCH=amd64 go build -o adr.exe ./cmd/adr
```

### Run tests

```bash
go test ./...
```

Write tests for at minimum:
- `internal/parser`: parse a synthetic MADR file with all front matter fields populated; verify all fields; test superseded_by extraction; test body link extraction.
- `internal/graph`: build an index from a temp directory of synthetic files; verify node count, edge count, inverse edge resolution.
- `internal/query`: extract subgraphs at depth 0, 1, 2; verify node and edge membership.
- `internal/render`: for each renderer, render a known Subgraph and verify output contains expected strings.
- `internal/config`: write and read a config file; verify values round-trip.

### Install globally

```bash
go install github.com/chrismoyer/adr-tool/cmd/adr@latest
```

This installs the `adr` binary to `$GOPATH/bin` (or `$HOME/go/bin`).

### First use in a project

```bash
cd /path/to/your/project
adr init                    # creates .adr.toml and adr-graph.json
adr list                    # shows all indexed ADRs
adr show 0001               # shows subgraph for ADR 0001 in mermaid format
adr show 0001 --format text # hierarchical text tree
adr graph --format dot      # full graph as Graphviz DOT
```

---

## 14. Implementation Checklist

Use this checklist to verify completeness before considering the implementation done.

### Module and structure
- [ ] `go.mod` with correct module path and Go version
- [ ] `go.sum` generated via `go mod tidy`
- [ ] All directories and files created per Section 2 layout

### Packages
- [ ] `internal/config` — Load, Save, defaults
- [ ] `internal/parser` — ParseFile, all regex patterns, front matter splitting, H1 extraction, body link extraction
- [ ] `internal/graph` — ADRNode, Edge, GraphIndex, Subgraph types; Save, Load; Build with edge resolution
- [ ] `internal/query` — Extract with BFS, resolveIDs with partial matching
- [ ] `internal/render` — Renderer interface, NewRenderer factory, all four renderers

### Commands
- [ ] `adr init` — creates config, runs index, idempotent
- [ ] `adr index` — full rebuild, prints summary
- [ ] `adr show` — loads index, resolves ID, extracts subgraph, renders
- [ ] `adr list` — tabular output, status filter
- [ ] `adr graph` — full graph render, format and status flags

### Tests
- [ ] Parser tests
- [ ] Graph build tests (including inverse edge resolution)
- [ ] Query tests (depth 0, 1, 2)
- [ ] Render tests (all four formats)
- [ ] Config round-trip test

### Bootstrap ADRs
- [ ] `docs/decisions/0000-use-madr.md`
- [ ] `docs/decisions/0001-use-go.md`
- [ ] `docs/decisions/0002-persist-graph-as-json.md`
- [ ] `docs/decisions/0003-graph-index-data-model.md`
- [ ] `docs/decisions/adr-template.md`
- [ ] `docs/decisions/adr-template-bare.md`
- [ ] `docs/decisions/.markdownlint.yml`

### Verification
- [ ] `go build -o adr ./cmd/adr` succeeds with no errors
- [ ] `go test ./...` passes
- [ ] `./adr init` in a project with `docs/decisions/` produces `.adr.toml` and `adr-graph.json`
- [ ] `./adr show 0000 --format text` produces a readable tree
- [ ] `./adr graph --format mermaid` produces valid Mermaid syntax
