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
