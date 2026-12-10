package forge

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// ParseYAMLProfile deliberately supports a small, auditable, safe YAML subset.
// Unsupported directives, tags, anchors, aliases and flow sequences with complex
// non-JSON values cause errors rather than silent data corruption.
type yamlLine struct {
	indent int
	text   string
	number int
}

type yamlReader struct {
	lines []yamlLine
	i     int
}

func ParseYAMLProfile(data []byte) (any, error) {
	if len(data) > 4<<20 {
		return nil, fmt.Errorf("YAML input exceeds 4 MiB limit")
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if len(lines) > 70000 {
		return nil, fmt.Errorf("YAML line limit exceeded")
	}
	r := &yamlReader{}
	for i, line := range lines {
		if len(line) > 50000 {
			return nil, fmt.Errorf("YAML line %d exceeds length limit", i+1)
		}
		if strings.ContainsRune(line, '\t') {
			return nil, fmt.Errorf("tabs not supported at YAML line %d", i+1)
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "---") || trimmed == "..." || strings.HasPrefix(trimmed, "%") {
			return nil, fmt.Errorf("YAML streams/directives not supported at line %d", i+1)
		}
		n := len(line) - len(strings.TrimLeft(line, " "))
		r.lines = append(r.lines, yamlLine{n, strings.TrimSpace(line), i + 1})
	}
	if len(r.lines) == 0 {
		return nil, fmt.Errorf("empty YAML document")
	}
	res, err := r.block(r.lines[0].indent, 0)
	if err != nil {
		return nil, err
	}
	if r.i != len(r.lines) {
		return nil, fmt.Errorf("unexpected YAML content at line %d", r.lines[r.i].number)
	}
	return res, nil
}
func (r *yamlReader) block(indent, depth int) (any, error) {
	if depth > 64 {
		return nil, fmt.Errorf("YAML nesting depth exceeds 64")
	}
	if r.i >= len(r.lines) {
		return nil, fmt.Errorf("unexpected YAML EOF")
	}
	if strings.HasPrefix(r.lines[r.i].text, "- ") {
		out := []any{}
		for r.i < len(r.lines) && r.lines[r.i].indent == indent && strings.HasPrefix(r.lines[r.i].text, "- ") {
			ln := r.lines[r.i]
			tail := strings.TrimSpace(strings.TrimPrefix(ln.text, "- "))
			r.i++
			if tail == "" {
				if r.i < len(r.lines) && r.lines[r.i].indent > indent {
					v, e := r.block(r.lines[r.i].indent, depth+1)
					if e != nil {
						return nil, e
					}
					out = append(out, v)
				} else {
					out = append(out, nil)
				}
				continue
			}
			if key, raw, ok := splitYAMLKey(tail); ok {
				obj := map[string]any{}
				var v any
				var err error
				if strings.TrimSpace(raw) == "" && r.i < len(r.lines) && r.lines[r.i].indent > indent+1 {
					v, err = r.block(r.lines[r.i].indent, depth+1)
				} else {
					v, err = parseYAMLScalar(raw)
				}
				if err != nil {
					return nil, fmt.Errorf("YAML line %d: %w", ln.number, err)
				}
				obj[key] = v
				if r.i < len(r.lines) && r.lines[r.i].indent > indent {
					more, e := r.mapBlock(r.lines[r.i].indent, depth+1)
					if e != nil {
						return nil, e
					}
					for k, v := range more {
						if _, exists := obj[k]; exists {
							return nil, fmt.Errorf("duplicate YAML key %q", k)
						}
						obj[k] = v
					}
				}
				out = append(out, obj)
			} else {
				v, e := parseYAMLScalar(tail)
				if e != nil {
					return nil, fmt.Errorf("YAML line %d: %w", ln.number, e)
				}
				if r.i < len(r.lines) && r.lines[r.i].indent > indent {
					return nil, fmt.Errorf("unexpected nested YAML value line %d", r.lines[r.i].number)
				}
				out = append(out, v)
			}
		}
		return out, nil
	}
	return r.mapBlock(indent, depth)
}
func (r *yamlReader) mapBlock(indent, depth int) (map[string]any, error) {
	obj := map[string]any{}
	for r.i < len(r.lines) && r.lines[r.i].indent == indent {
		ln := r.lines[r.i]
		if strings.HasPrefix(ln.text, "- ") {
			return nil, fmt.Errorf("unexpected list at YAML line %d", ln.number)
		}
		key, raw, ok := splitYAMLKey(ln.text)
		if !ok {
			return nil, fmt.Errorf("invalid YAML mapping at line %d", ln.number)
		}
		if _, exists := obj[key]; exists {
			return nil, fmt.Errorf("duplicate YAML key %q at line %d", key, ln.number)
		}
		r.i++
		var val any
		var err error
		if raw == "" {
			if r.i < len(r.lines) && r.lines[r.i].indent > indent {
				val, err = r.block(r.lines[r.i].indent, depth+1)
			} else {
				val = nil
			}
		} else if raw == "|" || raw == ">" {
			text := []string{}
			for r.i < len(r.lines) && r.lines[r.i].indent > indent {
				text = append(text, r.lines[r.i].text)
				r.i++
			}
			val = strings.Join(text, "\n")
		} else {
			val, err = parseYAMLScalar(raw)
		}
		if err != nil {
			return nil, fmt.Errorf("YAML line %d: %w", ln.number, err)
		}
		obj[key] = val
	}
	return obj, nil
}
func splitYAMLKey(s string) (string, string, bool) {
	quoted := byte(0)
	nest := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quoted != 0 {
			if c == quoted && (i == 0 || s[i-1] != '\\') {
				quoted = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quoted = c
			continue
		}
		if c == '{' || c == '[' {
			nest++
		}
		if c == '}' || c == ']' {
			nest--
		}
		if c == ':' && nest == 0 && (i+1 == len(s) || s[i+1] == ' ') {
			key := strings.TrimSpace(s[:i])
			if key == "" {
				return "", "", false
			}
			if strings.HasPrefix(key, "\"") || strings.HasPrefix(key, "'") {
				v, e := parseYAMLScalar(key)
				if e != nil {
					return "", "", false
				}
				str, ok := v.(string)
				if !ok {
					return "", "", false
				}
				key = str
			}
			return key, strings.TrimSpace(s[i+1:]), true
		}
	}
	return "", "", false
}
func parseYAMLScalar(raw string) (any, error) {
	s := strings.TrimSpace(raw)
	if s == "" || s == "~" || strings.EqualFold(s, "null") {
		return nil, nil
	}
	if strings.HasPrefix(s, "!") || strings.HasPrefix(s, "&") || strings.HasPrefix(s, "*") {
		return nil, fmt.Errorf("YAML tags, anchors and aliases are not supported")
	}
	if s[0] == '"' {
		var v string
		if err := json.Unmarshal([]byte(s), &v); err != nil {
			return nil, fmt.Errorf("invalid quoted string: %w", err)
		}
		return v, nil
	}
	if s[0] == '\'' {
		if len(s) < 2 || s[len(s)-1] != '\'' {
			return nil, fmt.Errorf("unterminated quoted scalar")
		}
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'"), nil
	}
	if s[0] == '[' || s[0] == '{' {
		if err := rejectDuplicateJSONKeys([]byte(s)); err == nil {
			var x any
			if err := json.Unmarshal([]byte(s), &x); err == nil {
				return x, nil
			}
		} else if strings.Contains(err.Error(), "duplicate JSON key") {
			return nil, err
		}
		// Support plain scalar flow sequences like [string, integer, null].
		if s[0] == '[' && strings.HasSuffix(s, "]") {
			parts := strings.Split(s[1:len(s)-1], ",")
			a := []any{}
			for _, part := range parts {
				if strings.TrimSpace(part) == "" {
					continue
				}
				v, e := parseYAMLScalar(part)
				if e != nil {
					return nil, e
				}
				a = append(a, v)
			}
			return a, nil
		}
		if s[0] == '{' && strings.HasSuffix(s, "}") {
			parts := strings.Split(s[1:len(s)-1], ",")
			m := map[string]any{}
			for _, part := range parts {
				key, raw, ok := splitYAMLKey(strings.TrimSpace(part))
				if !ok {
					return nil, fmt.Errorf("unsupported YAML flow map: %q", s)
				}
				v, e := parseYAMLScalar(raw)
				if e != nil {
					return nil, e
				}
				if _, exists := m[key]; exists {
					return nil, fmt.Errorf("duplicate YAML flow key %q", key)
				}
				m[key] = v
			}
			return m, nil
		}
		return nil, fmt.Errorf("unsupported YAML flow value: %q", s)
	}
	if s == "true" {
		return true, nil
	}
	if s == "false" {
		return false, nil
	}
	if n, e := strconv.ParseFloat(s, 64); e == nil && !strings.ContainsAny(s, "_: ") {
		return n, nil
	}
	// Preserve '#' inside URL; remove comment only when preceded by whitespace.
	if i := strings.Index(s, " #"); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	if strings.Contains(s, " !!") || strings.Contains(s, " &") || strings.Contains(s, " *") {
		return nil, fmt.Errorf("YAML advanced node operators not supported")
	}
	return s, nil
}
