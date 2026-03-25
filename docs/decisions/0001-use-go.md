---
status: accepted
date: 2026-03-24
decision-makers: Chris Moyer
consulted:
informed:
requires: 0000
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
