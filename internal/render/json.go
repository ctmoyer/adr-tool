package render

import (
	"encoding/json"

	"github.com/chrismoyer/adr-tool/internal/graph"
)

type JSONRenderer struct{}

func (r *JSONRenderer) Render(sub *graph.Subgraph) (string, error) {
	data, err := json.MarshalIndent(sub, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
