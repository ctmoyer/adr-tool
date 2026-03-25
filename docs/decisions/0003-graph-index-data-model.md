---
status: accepted
date: 2026-03-24
decision-makers: Chris Moyer
consulted:
informed:
requires: 0002
relates-to: 0001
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
