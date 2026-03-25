package parser

import (
	"os"
	"regexp"
	"strings"

	"github.com/ctmoyer/adr-tool/internal/graph"
	"gopkg.in/yaml.v3"
)

// filenameIDRe matches the 4-digit prefix of an ADR filename.
var filenameIDRe = regexp.MustCompile(`^(\d{4})-`)

// bodyLinkRe matches standard Markdown hyperlinks to other ADR files:
//   [text](0001-foo.md)
//   [text](../decisions/0001-foo.md)
//   [text](../../some/path/0001-foo.md)
var bodyLinkRe = regexp.MustCompile(`\[.*?\]\((?:[^)]*?/)?(\d{4}-[^)]+\.md)\)`)

// wikilinkRe matches wikilink-style references:
//   [[0001-foo-bar]]
//   [[0001-foo-bar|Display Text]]
//   [[0001]]
var wikilinkRe = regexp.MustCompile(`\[\[(\d{4}(?:-[^\]|]*)??)(?:\|[^\]]*)?\]\]`)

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
// Markdown hyperlinks or wikilinks in the body, excluding the node's own ID.
// Supported formats:
//   [text](0001-foo.md)             — standard hyperlink
//   [text](../path/0001-foo.md)     — relative path hyperlink
//   [[0001-foo-bar]]                — wikilink (filename slug)
//   [[0001-foo-bar|Display Text]]   — wikilink with display text
//   [[0001]]                        — wikilink (bare ID)
func extractBodyLinks(body string, selfID string) []string {
	seen := map[string]bool{}
	var result []string

	addID := func(id string) {
		if id == selfID || seen[id] {
			return
		}
		seen[id] = true
		result = append(result, id)
	}

	// Standard markdown hyperlinks: [text](path/to/0001-foo.md)
	for _, m := range bodyLinkRe.FindAllStringSubmatch(body, -1) {
		linkedFilename := m[1]
		if idm := filenameIDRe.FindStringSubmatch(linkedFilename); idm != nil {
			addID(idm[1])
		}
	}

	// Wikilinks: [[0001-foo]] or [[0001-foo|Display]] or [[0001]]
	for _, m := range wikilinkRe.FindAllStringSubmatch(body, -1) {
		target := m[1] // either "0001-foo-bar" or "0001"
		if idm := filenameIDRe.FindStringSubmatch(target); idm != nil {
			addID(idm[1])
		} else if len(target) == 4 {
			// bare 4-digit ID: [[0001]]
			addID(target)
		}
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
