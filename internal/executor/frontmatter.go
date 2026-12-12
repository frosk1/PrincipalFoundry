package executor

import (
	"fmt"
	"regexp"
	"strings"
)

var controlKey = regexp.MustCompile("^[a-zA-Z_][a-zA-Z0-9_-]*$")

// parseFrontmatter reads restricted top-level scalar control metadata.
// Nested metadata is not authority. This is not a general YAML parser.
func parseFrontmatter(content string) (map[string]string, error) {
	fields := map[string]string{}
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return fields, nil
	}
	for i, raw := range lines[1:] {
		line := strings.TrimSuffix(raw, "\r")
		if line == "---" {
			return fields, nil
		}
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if strings.HasPrefix(line, " ") {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok || !controlKey.MatchString(key) {
			return nil, fmt.Errorf("invalid control field on line %d", i+2)
		}
		if _, exists := fields[key]; exists {
			return nil, fmt.Errorf("duplicate control field %q", key)
		}
		value = strings.TrimSpace(value)
		if len(value) > 0 && (value[0] == '"' || value[0] == '\'') {
			if len(value) < 2 || value[len(value)-1] != value[0] {
				return nil, fmt.Errorf("unsupported quoted control value for %q", key)
			}
			value = value[1:len(value)-1]
		}
		fields[key] = value
	}
	return nil, fmt.Errorf("unterminated control frontmatter")
}
