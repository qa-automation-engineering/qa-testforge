package forge

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var allowedMethods = map[string]bool{"get": true, "post": true, "put": true, "patch": true, "delete": true, "head": true, "options": true}
var exactCode = regexp.MustCompile(`^[1-5][0-9][0-9]$`)

func LoadDocument(path string) (Document, error) {
	st, err := os.Stat(path)
	if err != nil {
		return Document{}, err
	}
	if st.IsDir() {
		return Document{}, fmt.Errorf("directory import not supported: %s", path)
	}
	if st.Size() > 4<<20 {
		return Document{}, fmt.Errorf("input exceeds 4 MiB limit")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Document{}, err
	}
	return ParseDocument(b, filepath.Base(path))
}

func ParseDocument(b []byte, name string) (Document, error) {
	if len(b) > 4<<20 {
		return Document{}, fmt.Errorf("input exceeds 4 MiB limit")
	}
	var tree any
	trimmed := strings.TrimSpace(string(b))
	if strings.HasPrefix(trimmed, "{") {
		if err := rejectDuplicateJSONKeys(b); err != nil {
			return Document{}, fmt.Errorf("invalid JSON: %w", err)
		}
		if err := json.Unmarshal(b, &tree); err != nil {
			return Document{}, fmt.Errorf("invalid JSON: %w", err)
		}
	} else {
		var err error
		tree, err = ParseYAMLProfile(b)
		if err != nil {
			return Document{}, fmt.Errorf("invalid/supported-subset YAML: %w", err)
		}
	}
	root := Map(tree)
	if root == nil {
		return Document{}, fmt.Errorf("expected object document root")
	}
	d := Document{Version: SchemaVersion, SourceName: name, SourceHash: Hash(b), Operations: []Operation{}, Diagnostics: []Diagnostic{}}
	if oas := String(root, "openapi"); oas != "" {
		d.Format = "openapi"
		d.SpecVersion = oas
		if strings.HasPrefix(oas, "3.2") {
			return d, fmt.Errorf("UNSUPPORTED_VERSION: OpenAPI %s is not yet supported; no silent downgrade", oas)
		}
		if !strings.HasPrefix(oas, "3.0.") && !strings.HasPrefix(oas, "3.1.") {
			return d, fmt.Errorf("UNSUPPORTED_VERSION: OpenAPI %s; only 3.0.x and 3.1.x supported", oas)
		}
		if err := parseOpenAPI(root, &d); err != nil {
			return d, err
		}
	} else if info := Map(root["info"]); info != nil && String(info, "schema") != "" {
		ver := String(info, "schema")
		d.Format = "postman"
		d.SpecVersion = ver
		if !strings.Contains(ver, "v2.1.0") {
			return d, fmt.Errorf("UNSUPPORTED_VERSION: expected Postman Collection v2.1; got %q", ver)
		}
		parsePostman(root, &d)
	} else {
		return d, fmt.Errorf("unsupported input: expected OpenAPI 3.0/3.1 or Postman Collection 2.1")
	}
	if len(d.Operations) == 0 {
		return d, fmt.Errorf("source contains no recognized operations")
	}
	sort.Slice(d.Operations, func(i, j int) bool {
		if d.Operations[i].Path == d.Operations[j].Path {
			return d.Operations[i].Method < d.Operations[j].Method
		}
		return d.Operations[i].Path < d.Operations[j].Path
	})
	return d, nil
}

func diag(d *Document, code, location, msg string) {
	d.Diagnostics = append(d.Diagnostics, Diagnostic{Severity: "warning", Code: code, Location: location, Message: msg})
}

func resolve(root map[string]any, v any, seen map[string]bool, depth int) (map[string]any, error) {
	if depth > 20 {
		return nil, fmt.Errorf("$ref depth limit exceeded")
	}
	m := Map(v)
	if m == nil {
		return nil, fmt.Errorf("expected object")
	}
	if ref := String(m, "$ref"); ref != "" {
		if !strings.HasPrefix(ref, "#/") {
			return nil, fmt.Errorf("external or file $ref is blocked: %q", ref)
		}
		if seen[ref] {
			return nil, fmt.Errorf("recursive $ref: %s", ref)
		}
		seen[ref] = true
		defer delete(seen, ref)
		var cur any = root
		for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
			part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
			parent := Map(cur)
			if parent == nil {
				return nil, fmt.Errorf("$ref traverses non-object: %s", ref)
			}
			next, ok := parent[part]
			if !ok {
				return nil, fmt.Errorf("$ref not found: %s", ref)
			}
			cur = next
		}
		return resolve(root, cur, seen, depth+1)
	}
	return m, nil
}

func parseOpenAPI(root map[string]any, d *Document) error {
	paths := Map(root["paths"])
	if paths == nil {
		return fmt.Errorf("OpenAPI paths object missing")
	}
	globalSecurity := Array(root["security"])
	used := map[string]int{}
	for _, path := range Keys(paths) {
		if !strings.HasPrefix(path, "/") {
			diag(d, "PATH_SKIPPED", path, "path must begin with /")
			continue
		}
		pathItem, e := resolve(root, paths[path], map[string]bool{}, 0)
		if e != nil {
			diag(d, "PATH_REF_UNSUPPORTED", path, e.Error())
			continue
		}
		inherited := Array(pathItem["parameters"])
		for _, method := range Keys(pathItem) {
			if !allowedMethods[method] {
				if method == "trace" {
					diag(d, "METHOD_UNSUPPORTED", path, "TRACE is not supported")
				}
				continue
			}
			node := Map(pathItem[method])
			if node == nil {
				diag(d, "INVALID_OPERATION", path+"#"+method, "expected object")
				continue
			}
			op := Operation{Method: strings.ToUpper(method), Path: path, Summary: String(node, "summary"), Parameters: []Parameter{}, UnsupportedFeatures: []string{}, OracleSource: "CONTRACT"}
			op.ID = String(node, "operationId")
			if op.ID == "" {
				op.ID = op.Method + "_" + path
			}
			if first, collision := used[op.ID]; collision {
				reason := "duplicate operationId: " + op.ID
				d.Operations[first].UnsupportedFeatures = DistinctStrings(append(d.Operations[first].UnsupportedFeatures, reason))
				diag(d, "OPERATION_ID_COLLISION", path+"#"+method, reason+"; both operations blocked")
				op.UnsupportedFeatures = append(op.UnsupportedFeatures, reason)
				op.ID += "_" + ShortID(method+path)
			} else {
				used[op.ID] = len(d.Operations)
			}
			if !ValidAPIPath(path) {
				op.UnsupportedFeatures = append(op.UnsupportedFeatures, "unsafe or ambiguous API path")
			}

			all := append(append([]any{}, inherited...), Array(node["parameters"])...)
			paramByKey := map[string]Parameter{}
			for _, raw := range all {
				p, e := resolve(root, raw, map[string]bool{}, 0)
				if e != nil {
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "parameter $ref: "+e.Error())
					continue
				}
				param := Parameter{Name: String(p, "name"), In: String(p, "in"), Required: p["required"] == true, Style: String(p, "style"), Type: String(Map(p["schema"]), "type")}
				if schema := Map(p["schema"]); schema != nil {
					for _, v := range Array(schema["enum"]) {
						param.Enum = append(param.Enum, fmt.Sprint(v))
					}
					if v, ok := schema["minimum"].(float64); ok {
						param.Minimum = &v
					}
					if v, ok := schema["maximum"].(float64); ok {
						param.Maximum = &v
					}
					if v, ok := schema["minLength"].(float64); ok && v >= 0 && v < 100000 {
						value := int(v)
						param.MinLength = &value
					}
					if v, ok := schema["maxLength"].(float64); ok && v >= 0 && v < 100000 {
						value := int(v)
						param.MaxLength = &value
					}
					param.Pattern = String(schema, "pattern")
				}
				if param.In == "path" {
					param.Required = true
				}
				if x, ok := p["example"]; ok {
					param.Example = x
				} else if m := Map(p["schema"]); m != nil {
					param.Example = m["example"]
				}
				if ex, ok := p["explode"].(bool); ok {
					param.Explode = &ex
				}
				if param.In == "header" && SensitiveHeader(param.Name) {
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "credential-bearing header "+param.Name+" requires runtime-only secret handling")
				}
				if param.Name == "" {
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "unnamed parameter")
					continue
				}
				if param.In != "path" && param.In != "query" && param.In != "header" {
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "parameter location "+param.In)
					continue
				}
				if param.Type != "" && param.Type != "string" && param.Type != "integer" && param.Type != "number" && param.Type != "boolean" {
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "complex parameter "+param.Name+" type "+param.Type)
					continue
				}
				if param.Style != "" && (param.In == "path" && param.Style != "simple" || param.In == "query" && param.Style != "form" || param.In == "header" && param.Style != "simple") {
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "unsupported parameter style "+param.Style)
					continue
				}
				paramByKey[param.In+":"+param.Name] = param
			}
			for _, key := range KeysParams(paramByKey) {
				op.Parameters = append(op.Parameters, paramByKey[key])
			}
			if _, ok := node["security"]; ok {
				op.NeedsAuth = len(Array(node["security"])) > 0
			} else {
				op.NeedsAuth = len(globalSecurity) > 0
			}
			if rb, ok := node["requestBody"]; ok {
				op.BodyPresent = true
				body, e := resolve(root, rb, map[string]bool{}, 0)
				if e != nil {
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "requestBody: "+e.Error())
				} else {
					op.BodyRequired = body["required"] == true
					content := Map(body["content"])
					if len(content) > 0 {
						mt := Map(content["application/json"])
						if mt == nil {
							op.UnsupportedFeatures = append(op.UnsupportedFeatures, "request body media type is not application/json")
						}
						if mt != nil {
							if v, ok := mt["example"]; ok {
								op.BodyExample = v
							} else if m := Map(mt["schema"]); m != nil {
								if v, ok := m["example"]; ok {
									op.BodyExample = v
								}
								if _, ok := m["oneOf"]; ok {
									op.UnsupportedFeatures = append(op.UnsupportedFeatures, "requestBody oneOf requires manual case selection")
								}
								if _, ok := m["anyOf"]; ok {
									op.UnsupportedFeatures = append(op.UnsupportedFeatures, "requestBody anyOf requires manual case selection")
								}
								if _, ok := m["allOf"]; ok {
									op.UnsupportedFeatures = append(op.UnsupportedFeatures, "requestBody allOf requires manual case selection")
								}
								if _, ok := m["$ref"]; ok && op.BodyExample == nil {
									op.UnsupportedFeatures = append(op.UnsupportedFeatures, "requestBody schema reference requires explicit example")
								}
							}
						}
					}
				}
			}
			op.ResponseContracts = map[int]ResponseContract{}
			responses := Map(node["responses"])
			if len(responses) == 0 {
				op.UnsupportedFeatures = append(op.UnsupportedFeatures, "no responses declared")
			}
			for _, code := range Keys(responses) {
				if !exactCode.MatchString(code) {
					if strings.HasPrefix(strings.ToUpper(code), "2") || code == "default" {
						op.UnsupportedFeatures = append(op.UnsupportedFeatures, "non-exact success response "+code)
					}
					continue
				}
				status, _ := strconv.Atoi(code)
				if status < 200 || status > 299 {
					continue
				}
				op.ExpectedStatuses = append(op.ExpectedStatuses, status)
				contract := ResponseContract{}
				if status == 204 || op.Method == "HEAD" {
					op.ResponseContracts[status] = contract
					continue
				}
				res, e := resolve(root, responses[code], map[string]bool{}, 0)
				if e != nil {
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "response "+code+": "+e.Error())
					continue
				}
				if c := Map(res["content"]); c != nil {
					if mt := Map(c["application/json"]); mt != nil {
						contract.JSON = true
						schema := Map(mt["schema"])
						if schema != nil {
							schema, e = resolve(root, schema, map[string]bool{}, 0)
							if e != nil {
								op.UnsupportedFeatures = append(op.UnsupportedFeatures, "response schema: "+e.Error())
								continue
							}
							// Only assert supported root shape; never claim an arbitrary schema was validated.
							switch typ := schema["type"].(type) {
							case string:
								if typ == "object" || typ == "array" {
									contract.RootType = typ
								} else if typ != "" {
									op.UnsupportedFeatures = append(op.UnsupportedFeatures, "JSON scalar response schema "+typ+" requires manual validation")
								}
							case []any:
								op.UnsupportedFeatures = append(op.UnsupportedFeatures, "JSON response type union requires manual validation")
							}
							if len(Array(schema["required"])) > 0 && schema["type"] != nil && contract.RootType != "object" {
								op.UnsupportedFeatures = append(op.UnsupportedFeatures, "required object properties with non-object root")
							}
							props := Map(schema["properties"])
							for _, required := range Array(schema["required"]) {
								if str, ok := required.(string); ok {
									// writeOnly required properties apply to requests, not responses.
									prop := Map(props[str])
									if prop != nil && prop["writeOnly"] == true {
										continue
									}
									contract.Required = append(contract.Required, str)
								}
							}
							for _, key := range []string{"oneOf", "anyOf", "allOf", "not"} {
								if _, ok := schema[key]; ok {
									op.UnsupportedFeatures = append(op.UnsupportedFeatures, "response "+key+" requires manual validation")
								}
							}
						}
					}
				}
				contract.Required = DistinctStrings(contract.Required)
				op.ResponseContracts[status] = contract
			}
			sort.Ints(op.ExpectedStatuses)
			op.ExpectedStatuses = uniqueInts(op.ExpectedStatuses)
			op.ResponseRequired = DistinctStrings(op.ResponseRequired)
			op.UnsupportedFeatures = DistinctStrings(op.UnsupportedFeatures)
			for _, reason := range op.UnsupportedFeatures {
				diag(d, "FEATURE_LIMITATION", path+"#"+method, reason)
			}
			d.Operations = append(d.Operations, op)
		}
	}
	return nil
}
func uniqueInts(in []int) []int {
	out := []int{}
	for _, v := range in {
		if len(out) == 0 || out[len(out)-1] != v {
			out = append(out, v)
		}
	}
	return out
}
func KeysParams(m map[string]Parameter) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Postman auth and events may be inherited from the collection or a folder.
// A request-level `noauth` overrides its parent. Inherited scripts cannot be
// replayed by TestForge and therefore make the operation unsupported.
func postmanNeedsAuth(raw any, inherited bool) bool {
	if raw == nil {
		return inherited
	}
	m := Map(raw)
	if m == nil {
		return true
	}
	if strings.EqualFold(String(m, "type"), "noauth") {
		return false
	}
	return true
}

func parsePostman(root map[string]any, d *Document) {
	var walk func([]any, string, bool, bool)
	walk = func(items []any, parent string, inheritedAuth, inheritedScripts bool) {
		for _, raw := range items {
			item := Map(raw)
			if item == nil {
				continue
			}
			label := String(item, "name")
			prefix := strings.Trim(parent+"/"+label, "/")
			itemAuth := postmanNeedsAuth(item["auth"], inheritedAuth)
			itemScripts := inheritedScripts || len(Array(item["event"])) > 0
			if folder := Array(item["item"]); len(folder) > 0 {
				walk(folder, prefix, itemAuth, itemScripts)
				continue
			}
			req := Map(item["request"])
			if req == nil {
				continue
			}
			method := strings.ToUpper(String(req, "method"))
			if !allowedMethods[strings.ToLower(method)] {
				diag(d, "METHOD_UNSUPPORTED", prefix, "unsupported request method")
				continue
			}
			op := Operation{ID: prefix, Method: method, OracleSource: "EXAMPLE_ONLY", Parameters: []Parameter{}, ExpectedStatuses: []int{}, UnsupportedFeatures: []string{}, ResponseContracts: map[int]ResponseContract{}}
			var rawurl string
			switch v := req["url"].(type) {
			case string:
				rawurl = v
			case map[string]any:
				rawurl = String(v, "raw")
				if rawurl == "" {
					parts := []string{}
					for _, part := range Array(v["path"]) {
						parts = append(parts, fmt.Sprint(part))
					}
					rawurl = "/" + strings.Join(parts, "/")
				}
			}
			if rawurl == "" {
				op.UnsupportedFeatures = append(op.UnsupportedFeatures, "missing request URL")
			}
			op.Path = rawurl
			if strings.Contains(rawurl, "://") {
				i := strings.Index(rawurl, "://")
				rest := rawurl[i+3:]
				slash := strings.Index(rest, "/")
				if slash >= 0 {
					op.Path = rest[slash:]
				} else {
					op.Path = "/"
				}
			}
			if q := strings.Index(op.Path, "?"); q >= 0 {
				op.Path = op.Path[:q]
				op.UnsupportedFeatures = append(op.UnsupportedFeatures, "query in URL needs review")
			}
			if !strings.HasPrefix(op.Path, "/") {
				op.Path = "/" + op.Path
			}
			if !ValidAPIPath(op.Path) {
				op.UnsupportedFeatures = append(op.UnsupportedFeatures, "unsafe or ambiguous API path")
			}
			if strings.Contains(op.Path, "{{") {
				op.UnsupportedFeatures = append(op.UnsupportedFeatures, "Postman variables in path require explicit values")
			}
			for _, raw := range Array(req["header"]) {
				h := Map(raw)
				if h == nil || h["disabled"] == true {
					continue
				}
				name, value := String(h, "key"), String(h, "value")
				if name == "" {
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "Postman header has no name")
					continue
				}
				if SensitiveHeader(name) {
					op.NeedsAuth = true
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "credential-bearing Postman header "+name+" requires runtime-only secret handling")
					continue
				}
				if unsafeTransportHeader(name) {
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "unsafe HTTP transport header "+name)
					continue
				}
				if strings.Contains(value, "{{") || strings.Contains(value, "}}") {
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "unresolved Postman header variable "+name)
					continue
				}
				if strings.ContainsAny(name+value, "\r\n\x00") {
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "invalid Postman header "+name)
					continue
				}
				op.Parameters = append(op.Parameters, Parameter{In: "header", Name: name, Type: "string", Required: true, Example: value})
			}
			op.NeedsAuth = op.NeedsAuth || postmanNeedsAuth(req["auth"], itemAuth)
			if body := Map(req["body"]); body != nil {
				op.BodyPresent = true
				if String(body, "mode") == "raw" {
					raw := String(body, "raw")
					if raw != "" {
						if strings.Contains(raw, "{{") || strings.Contains(raw, "}}") {
							op.UnsupportedFeatures = append(op.UnsupportedFeatures, "Postman request body contains unresolved variables")
						}
						var v any
						if err := rejectDuplicateJSONKeys([]byte(raw)); err != nil {
							op.UnsupportedFeatures = append(op.UnsupportedFeatures, "invalid or ambiguous Postman JSON request body: "+err.Error())
						} else if json.Unmarshal([]byte(raw), &v) == nil {
							op.BodyExample = v
						} else {
							op.UnsupportedFeatures = append(op.UnsupportedFeatures, "non-JSON or variable Postman request body")
						}
					}
				} else {
					op.UnsupportedFeatures = append(op.UnsupportedFeatures, "Postman request body mode unsupported")
				}
			}
			for _, raw := range Array(item["response"]) {
				r := Map(raw)
				if r != nil {
					if code, ok := r["code"].(float64); ok && code >= 100 && code <= 599 {
						op.ExpectedStatuses = append(op.ExpectedStatuses, int(code))
					}
				}
			}
			sort.Ints(op.ExpectedStatuses)
			op.ExpectedStatuses = uniqueInts(op.ExpectedStatuses)
			if itemScripts || len(Array(req["event"])) > 0 {
				op.Scripts = true
				op.UnsupportedFeatures = append(op.UnsupportedFeatures, "Postman scripts are not executed or converted (including inherited scripts)")
			}
			for _, msg := range op.UnsupportedFeatures {
				diag(d, "POSTMAN_LIMITATION", prefix, msg)
			}
			d.Operations = append(d.Operations, op)
		}
	}
	walk(Array(root["item"]), "", postmanNeedsAuth(root["auth"], false), len(Array(root["event"])) > 0)
}
