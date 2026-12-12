package appinspect

import (
	"fmt"
	"maps"
	"os"
	"slices"

	"gopkg.in/yaml.v3"
)

// DefaultExpectFile lists, as top-level YAML keys, the checks allowed to fail.
const DefaultExpectFile = ".appinspect_api.expect.yaml"

// ReadExpected returns the sorted names of the checks the expect file allows
// to fail. An empty file allows none.
func ReadExpected(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var expected map[string]any
	if err := yaml.Unmarshal(data, &expected); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	return slices.Sorted(maps.Keys(expected)), nil
}
