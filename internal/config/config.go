package config

import (
	"fmt"
	"os"
	"strings"
)

const DefaultDir = "docs/decisions"
const DefaultGraphFile = "docs/decisions/adr-graph.json"
const ConfigFilename = ".adr.toml"

type Config struct {
	Dir       string
	GraphFile string
}

// Load reads .adr.toml from the current working directory.
// If the file does not exist, returns defaults without error.
func Load() (*Config, error) {
	cfg := &Config{Dir: DefaultDir, GraphFile: DefaultGraphFile}
	data, err := os.ReadFile(ConfigFilename)
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "dir") {
			cfg.Dir = extractTOMLValue(line)
		}
		if strings.HasPrefix(line, "graph_file") {
			cfg.GraphFile = extractTOMLValue(line)
		}
	}
	return cfg, nil
}

// Save writes .adr.toml to the current working directory.
func Save(cfg *Config) error {
	content := fmt.Sprintf("[adr]\ndir = %q\ngraph_file = %q\n", cfg.Dir, cfg.GraphFile)
	return os.WriteFile(ConfigFilename, []byte(content), 0644)
}

// extractTOMLValue parses the value from a line like: key = "value"
func extractTOMLValue(line string) string {
	parts := strings.SplitN(line, "=", 2)
	if len(parts) != 2 {
		return ""
	}
	v := strings.TrimSpace(parts[1])
	v = strings.Trim(v, `"`)
	return v
}
