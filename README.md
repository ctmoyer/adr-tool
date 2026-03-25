# adr

A CLI tool for working with [MADR](https://adr.github.io/madr/) (Markdown Architectural Decision Records) v4.0.0 files.

It indexes a folder of MADR files into a persistent JSON graph, queries that graph as subgraphs, and renders those subgraphs in multiple formats.

## Install

```bash
go install github.com/chrismoyer/adr-tool/cmd/adr@latest
```

Or build from source:

```bash
go build -o adr ./cmd/adr
```

## Usage

```
adr init   [--dir <path>]
adr index  [--dir <path>]
adr show   <id> [--depth <n>] [--format <fmt>] [--dir <path>]
adr list   [--status <status>] [--dir <path>]
adr graph  [--format <fmt>] [--status <status>] [--dir <path>]

Formats: mermaid (default), text, dot, json
```

### Quick start

```bash
cd /path/to/your/project
adr init                         # creates .adr.toml and adr-graph.json
adr list                         # table of all indexed ADRs
adr show 0001                    # subgraph for ADR 0001 (mermaid format)
adr show 0001 --format text      # hierarchical text tree
adr graph --format dot           # full graph as Graphviz DOT
```

### Commands

| Command | Description |
|---|---|
| `adr init` | Create `.adr.toml` config and run the initial index |
| `adr index` | Scan the ADR directory and rebuild `adr-graph.json` |
| `adr show <id>` | Show the subgraph centered on an ADR |
| `adr list` | List all indexed ADRs in a table |
| `adr graph` | Render the full graph |

### Flags

- `--dir <path>` — override the ADR directory (default: `docs/decisions`)
- `--depth <n>` — BFS depth for `adr show` (default: 1)
- `--format <fmt>` — output format: `mermaid`, `text`, `dot`, `json` (default: `mermaid`)
- `--status <status>` — filter by status prefix (case-insensitive)

### ID resolution for `adr show`

The `<id>` argument accepts:
- Exact 4-digit ID: `0001`
- Filename substring: `postgresql`
- Title substring: `use go`

## Config

`.adr.toml` is placed at the project root:

```toml
[adr]
dir = "docs/decisions"
graph_file = "docs/decisions/adr-graph.json"
```

Created automatically by `adr init`. Safe to commit.

## Graph index

`adr-graph.json` is written to the ADR directory. It captures nodes (one per ADR file) and typed directed edges:

| Relation | Source |
|---|---|
| `supersedes` / `superseded_by` | `status:` front matter field |
| `relates_to` | `relates-to:` front matter field |
| `requires` | `requires:` front matter field |
| `constrains` | `constrains:` front matter field |
| `links_to` | Markdown body links to `NNNN-*.md` files |

## Development

```bash
go test ./...
go build -o adr ./cmd/adr
```

Cross-compile:

```bash
GOOS=linux   GOARCH=amd64 go build -o adr-linux-amd64 ./cmd/adr
GOOS=darwin  GOARCH=arm64 go build -o adr-darwin-arm64 ./cmd/adr
GOOS=windows GOARCH=amd64 go build -o adr.exe ./cmd/adr
```

## Module path

`github.com/chrismoyer/adr-tool`
