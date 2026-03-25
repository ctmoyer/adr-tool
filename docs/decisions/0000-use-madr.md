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
