package executor

import (
 "strings"
 "fmt"
)

// parseFrontmatter extracts simple "key: value" pairs from a leading YAML-style
// frontmatter block. It is intentionally minimal: it understands the flat
// scalar fields used by the factory control files and ignores lists, comments,
// and nested structures. Values are returned with surrounding quotes removed.
func parseFrontmatter(content string) map[string]string {
	fields := map[string]string{}

	lines := strings.Split(content, "\n")
	if len(lines) == 0 || strings.TrimSpace(strings.TrimSuffix(lines[0], "\r")) != "---" {
		return fields
	}

	for _, raw := range lines[1:] {
		line := strings.TrimSuffix(raw, "\r")
		if strings.TrimSpace(line) == "---" {
			break
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "-") {
			continue
		}
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if key == "" {
			continue
		}
		fields[key] = value
	}

	return fields
}

// parseStrictFrontmatter rejects ambiguous scalar control metadata while retaining
// legacy support for unrelated nested metadata and lists.
func parseStrictFrontmatter(content string) (map[string]string, error) {
 lines := strings.Split(content, "\n")
 if len(lines)==0 || strings.TrimSpace(lines[0])!="---" { return parseFrontmatter(content), nil }
 seen := map[string]bool{}
 for _, raw := range lines[1:] {
  line := strings.TrimSpace(raw)
  if line=="---" { return parseFrontmatter(content), nil }
  if line=="" || strings.HasPrefix(line,"#") || strings.HasPrefix(line,"-") { continue }
  key, _, ok := strings.Cut(line, ":")
  if !ok { continue }
  key = strings.TrimSpace(key)
  switch key {
  case "phase","architect","executor","task_id","revision","status","result_commit":
   if seen[key] { return nil, fmt.Errorf("duplicate control field %q",key) }
   seen[key]=true
  }
 }
 return nil, fmt.Errorf("unterminated control frontmatter")
}
