package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/chrismoyer/adr-tool/internal/config"
	"github.com/chrismoyer/adr-tool/internal/graph"
	"github.com/chrismoyer/adr-tool/internal/index"
	"github.com/chrismoyer/adr-tool/internal/query"
	"github.com/chrismoyer/adr-tool/internal/render"
)

// runInit implements `adr init [--dir <path>]`
func runInit(args []string) {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	dir := fs.String("dir", "", "ADR directory path")
	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}

	if *dir != "" {
		cfg.Dir = *dir
		cfg.GraphFile = cfg.Dir + "/adr-graph.json"
	}

	if err := config.Save(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "error saving config: %v\n", err)
		os.Exit(1)
	}

	summary, err := index.Build(cfg.Dir, cfg.GraphFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error building index: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Initialized. Config written to .adr.toml")
	fmt.Println(summary)
}

// runIndex implements `adr index [--dir <path>]`
func runIndex(args []string) {
	fs := flag.NewFlagSet("index", flag.ContinueOnError)
	dir := fs.String("dir", "", "ADR directory path")
	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}

	if *dir != "" {
		cfg.Dir = *dir
		cfg.GraphFile = cfg.Dir + "/adr-graph.json"
		if err := config.Save(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "error saving config: %v\n", err)
			os.Exit(1)
		}
	}

	summary, err := index.Build(cfg.Dir, cfg.GraphFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error building index: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(summary)
}

// runShow implements `adr show <id> [--depth <n>] [--format <fmt>] [--dir <path>]`
func runShow(args []string) {
	// Extract the positional <id> argument (first non-flag arg) before flag parsing,
	// since Go's flag package stops at the first non-flag argument.
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "usage: adr show <id> [--depth <n>] [--format <fmt>] [--dir <path>]\n")
		os.Exit(1)
	}
	var id string
	var flagArgs []string
	for i, a := range args {
		if len(a) > 0 && a[0] == '-' {
			flagArgs = append(flagArgs, args[i:]...)
			break
		}
		if id == "" {
			id = a
		} else {
			flagArgs = append(flagArgs, a)
		}
	}
	if id == "" {
		fmt.Fprintf(os.Stderr, "usage: adr show <id> [--depth <n>] [--format <fmt>] [--dir <path>]\n")
		os.Exit(1)
	}

	fs := flag.NewFlagSet("show", flag.ContinueOnError)
	depth := fs.Int("depth", 1, "BFS depth")
	format := fs.String("format", "mermaid", "output format: mermaid, text, dot, json")
	dir := fs.String("dir", "", "ADR directory path")
	if err := fs.Parse(flagArgs); err != nil {
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}
	if *dir != "" {
		cfg.Dir = *dir
		cfg.GraphFile = cfg.Dir + "/adr-graph.json"
	}

	idx, err := graph.Load(cfg.GraphFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Graph index not found. Run 'adr index' first.\n")
		} else {
			fmt.Fprintf(os.Stderr, "error loading graph: %v\n", err)
		}
		os.Exit(1)
	}

	resolvedID, err := query.ResolveOne(idx, id)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	sub, err := query.Extract(idx, query.Options{
		FocalIDs: []string{resolvedID},
		Depth:    *depth,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error extracting subgraph: %v\n", err)
		os.Exit(1)
	}

	r, err := render.NewRenderer(*format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	out, err := r.Render(sub)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error rendering: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(out)
}

// runList implements `adr list [--status <status>] [--dir <path>]`
func runList(args []string) {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	status := fs.String("status", "", "filter by status (prefix match)")
	dir := fs.String("dir", "", "ADR directory path")
	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}
	if *dir != "" {
		cfg.Dir = *dir
		cfg.GraphFile = cfg.Dir + "/adr-graph.json"
	}

	idx, err := graph.Load(cfg.GraphFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Graph index not found. Run 'adr index' first.\n")
		} else {
			fmt.Fprintf(os.Stderr, "error loading graph: %v\n", err)
		}
		os.Exit(1)
	}

	// Collect and filter nodes
	var ids []string
	for id, node := range idx.Nodes {
		if *status == "" || strings.HasPrefix(strings.ToLower(node.Status), strings.ToLower(*status)) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)

	// Count edges per node
	edgeCount := map[string]int{}
	for _, e := range idx.Edges {
		edgeCount[e.From]++
		edgeCount[e.To]++
	}

	// Print table
	// Column widths: ID=5, Title=40, Status=20, Date=12, Edges=5
	fmt.Printf("%-5s  %-40s  %-20s  %-12s  %s\n", "ID", "Title", "Status", "Date", "Edges")
	fmt.Printf("%-5s  %-40s  %-20s  %-12s  %s\n",
		"-----", "----------------------------------------",
		"--------------------", "------------", "-----")

	for _, id := range ids {
		node := idx.Nodes[id]
		title := node.Title
		if len([]rune(title)) > 40 {
			runes := []rune(title)
			title = string(runes[:39]) + "…"
		}
		statusVal := node.Status
		if len([]rune(statusVal)) > 20 {
			runes := []rune(statusVal)
			statusVal = string(runes[:19]) + "…"
		}
		fmt.Printf("%-5s  %-40s  %-20s  %-12s  %d\n",
			node.ID, title, statusVal, node.Date, edgeCount[id])
	}
}

// runGraph implements `adr graph [--format <fmt>] [--status <status>] [--dir <path>]`
func runGraph(args []string) {
	fs := flag.NewFlagSet("graph", flag.ContinueOnError)
	format := fs.String("format", "mermaid", "output format: mermaid, text, dot, json")
	status := fs.String("status", "", "filter by status (case-insensitive prefix match)")
	dir := fs.String("dir", "", "ADR directory path")
	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}
	if *dir != "" {
		cfg.Dir = *dir
		cfg.GraphFile = cfg.Dir + "/adr-graph.json"
	}

	idx, err := graph.Load(cfg.GraphFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Graph index not found. Run 'adr index' first.\n")
		} else {
			fmt.Fprintf(os.Stderr, "error loading graph: %v\n", err)
		}
		os.Exit(1)
	}

	// Build full subgraph directly (not via query.Extract)
	sub := &graph.Subgraph{
		Focal: []string{},
		Nodes: make(map[string]*graph.ADRNode),
		Edges: []graph.Edge{},
	}

	for id, node := range idx.Nodes {
		if *status == "" || strings.HasPrefix(strings.ToLower(node.Status), strings.ToLower(*status)) {
			sub.Nodes[id] = node
			sub.Focal = append(sub.Focal, id)
		}
	}
	sort.Strings(sub.Focal)

	// Include only edges where both endpoints are in the filtered set
	for _, e := range idx.Edges {
		_, fromOK := sub.Nodes[e.From]
		_, toOK := sub.Nodes[e.To]
		if fromOK && toOK {
			sub.Edges = append(sub.Edges, e)
		}
	}

	r, err := render.NewRenderer(*format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	out, err := r.Render(sub)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error rendering: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(out)
}
