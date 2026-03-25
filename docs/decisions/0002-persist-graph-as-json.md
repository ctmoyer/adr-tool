---
status: accepted
date: 2026-03-24
decision-makers: Chris Moyer
consulted:
informed:
requires: 0001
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
