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
