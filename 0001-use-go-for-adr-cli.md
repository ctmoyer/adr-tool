---
status: accepted
date: 2026-03-24
decision-makers: Chris Moyer
consulted:
informed:
---

# Use Go to Implement the ADR CLI Tool

## Context and Problem Statement

A CLI tool is needed to parse MADR decision files, build a persistent graph index of relationships between decisions, and render subgraphs in multiple formats (Mermaid, Graphviz DOT, hierarchical text, JSON). The tool must be usable across multiple projects without a language runtime installed, and should be maintainable with minimal ongoing intervention. It will be implemented by an agent from a spec document rather than developed iteratively by hand.

Which implementation language best satisfies portability, performance, and low maintenance burden for a single-binary CLI?

## Decision Drivers

* Must produce a single self-contained binary with no runtime dependency (no Python/Node/JVM required in target environments)
* Must be fast enough to index hundreds of ADR files without noticeable delay
* Standard library should cover the majority of needs to minimize dependency surface
* Must be straightforward for a code-generation agent to implement correctly from a spec
* Distribution via `go install` or copying a binary should be sufficient

## Considered Options

* Go
* Python
* Rust

## Decision Outcome

Chosen option: "Go", because it produces a single statically-linked binary with no runtime, has a rich standard library (file I/O, JSON, regex, flag parsing all in stdlib), compiles fast, and is well within the capabilities of a code-generation agent working from a spec. The resulting tool is portable across macOS, Linux, and Windows without any install prerequisites beyond the binary itself.

### Consequences

* Good, because `go build` produces a single binary that can be copied to any machine.
* Good, because `go install github.com/chrismoyer/adr-tool/cmd/adr@latest` is a one-line install for anyone with Go.
* Good, because the standard library covers flag parsing, JSON, regex, filepath walking, and file I/O — only one external dependency is needed (`gopkg.in/yaml.v3` for YAML front matter).
* Good, because Go's explicit error handling and type system make the generated code straightforward to audit.
* Neutral, because the implementer (an agent) needs Go 1.22+ installed to build, but end-users do not.
* Bad, because the binary is larger than a comparable Rust binary, though still small (typically 5–10 MB).

### Confirmation

The presence of `go.mod` declaring `module github.com/chrismoyer/adr-tool` and a successful `go build -o adr ./cmd/adr` producing a working binary confirms adherence to this decision.

## Pros and Cons of the Options

### Go

* Good, because single static binary — no runtime required on target machine.
* Good, because stdlib covers almost all needs; one external dep (`gopkg.in/yaml.v3`).
* Good, because fast compilation and straightforward code generation from a spec.
* Good, because cross-compilation to other platforms is trivial (`GOOS=linux go build`).
* Neutral, because slightly verbose compared to Python for text manipulation, but within acceptable bounds for a spec-driven implementation.

### Python

* Good, because already used in this repository; no new language to install.
* Good, because very concise for text/regex/YAML manipulation.
* Bad, because requires a Python runtime on every machine that runs the tool.
* Bad, because distribution as a portable single binary requires extra tooling (PyInstaller, etc.) and produces large artifacts.
* Bad, because this tool is intended to be reused across projects that may not be Python projects.

### Rust

* Good, because produces the smallest and fastest binary.
* Good, because memory safety guarantees.
* Bad, because significantly more complex to implement correctly from a spec — error handling and lifetime annotations add cognitive load for a code-generation agent.
* Bad, because compile times are substantially longer, slowing the build-test cycle during implementation.
* Neutral, because the performance difference over Go is immaterial for a tool that reads tens or hundreds of small text files.

## More Information

The full implementation specification is in `adr-tool-spec.md` in this same directory.
Go module path: `github.com/chrismoyer/adr-tool`
Entrypoint binary: `adr`
