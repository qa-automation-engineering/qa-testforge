// Package forge implements the deterministic, local-only QA TestForge core.
package forge

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
)

const SchemaVersion = "0.2"

const (
	Ready       = "READY_TO_GENERATE"
	NeedData    = "NEEDS_DATA"
	NeedOracle  = "NEEDS_ORACLE"
	Unsupported = "UNSUPPORTED"
	Unsafe      = "UNSAFE_TO_RUN"
)

type Diagnostic struct {
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Location string `json:"location,omitempty"`
	Message  string `json:"message"`
}

type Parameter struct {
	Name      string   `json:"name"`
	In        string   `json:"in"`
	Required  bool     `json:"required"`
	Type      string   `json:"type"`
	Example   any      `json:"example,omitempty"`
	Style     string   `json:"style,omitempty"`
	Explode   *bool    `json:"explode,omitempty"`
	Enum      []string `json:"enum,omitempty"`
	Minimum   *float64 `json:"minimum,omitempty"`
	Maximum   *float64 `json:"maximum,omitempty"`
	MinLength *int     `json:"min_length,omitempty"`
	MaxLength *int     `json:"max_length,omitempty"`
	Pattern   string   `json:"pattern,omitempty"`
}

type ResponseContract struct {
	JSON     bool     `json:"json"`
	RootType string   `json:"root_type,omitempty"`
	Required []string `json:"required,omitempty"`
}

type Operation struct {
	ID                  string                   `json:"id"`
	Method              string                   `json:"method"`
	Path                string                   `json:"path"`
	Summary             string                   `json:"summary,omitempty"`
	Parameters          []Parameter              `json:"parameters,omitempty"`
	ExpectedStatuses    []int                    `json:"expected_statuses,omitempty"`
	ResponseRequired    []string                 `json:"response_required,omitempty"`
	ResponseContracts   map[int]ResponseContract `json:"response_contracts,omitempty"`
	ResponseJSON        bool                     `json:"response_json,omitempty"`
	BodyExample         any                      `json:"body_example,omitempty"`
	BodyRequired        bool                     `json:"body_required,omitempty"`
	BodyPresent         bool                     `json:"body_present,omitempty"`
	NeedsAuth           bool                     `json:"needs_auth,omitempty"`
	UnsupportedFeatures []string                 `json:"unsupported_features,omitempty"`
	Scripts             bool                     `json:"scripts,omitempty"`
	OracleSource        string                   `json:"oracle_source,omitempty"`
}

type Document struct {
	Version     string       `json:"schema_version"`
	Format      string       `json:"format"`
	SpecVersion string       `json:"spec_version"`
	SourceName  string       `json:"source_name"`
	SourceHash  string       `json:"source_sha256"`
	Operations  []Operation  `json:"operations"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

type Case struct {
	ID               string            `json:"id"`
	OperationID      string            `json:"operation_id"`
	Method           string            `json:"method"`
	Path             string            `json:"path"`
	Status           string            `json:"status"`
	ExpectedStatus   int               `json:"expected_status,omitempty"`
	OracleSource     string            `json:"oracle_source"`
	Explanation      string            `json:"explanation,omitempty"`
	RequiresReview   []string          `json:"requires_review,omitempty"`
	Values           map[string]string `json:"values,omitempty"`
	Parameters       []Parameter       `json:"parameters,omitempty"`
	Body             any               `json:"body,omitempty"`
	ResponseJSON     bool              `json:"response_json,omitempty"`
	ResponseRootType string            `json:"response_root_type,omitempty"`
	ResponseRequired []string          `json:"response_required,omitempty"`
	Headers          map[string]string `json:"headers,omitempty"`
	ApprovedBy       string            `json:"approved_by,omitempty"`
	SafeMethod       bool              `json:"safe_method"`
}

type CaseSuggestion struct {
	ID           string `json:"id"`
	OperationID  string `json:"operation_id"`
	Method       string `json:"method"`
	Path         string `json:"path"`
	Intent       string `json:"intent"`
	Rationale    string `json:"rationale"`
	Status       string `json:"status"`
	OracleSource string `json:"oracle_source"`
}
type Plan struct {
	Version     string           `json:"schema_version"`
	Document    Document         `json:"document"`
	Cases       []Case           `json:"cases"`
	Counts      map[string]int   `json:"counts"`
	Suggestions []CaseSuggestion `json:"suggestions,omitempty"`
}

type Approval struct {
	Status      int    `json:"status"`
	ApprovedBy  string `json:"approved_by"`
	Explanation string `json:"explanation"`
}

type PlanOptions struct {
	Values                  map[string]string   `json:"values,omitempty"`
	Parameters              []Parameter         `json:"parameters,omitempty"`
	Approvals               map[string]Approval `json:"approvals,omitempty"`
	AllowMutatingGeneration bool                `json:"allow_mutating_generation,omitempty"`
}

type GenerationOptions struct {
	Framework       string `json:"framework"`
	Package         string `json:"package"`
	ExistingProject bool   `json:"existing_project,omitempty"`
}

type ManagedFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  int    `json:"bytes"`
}

type Manifest struct {
	SchemaVersion  string        `json:"schema_version"`
	Product        string        `json:"product"`
	SourceSHA256   string        `json:"source_sha256"`
	Framework      string        `json:"framework"`
	JavaPackage    string        `json:"java_package"`
	GeneratedCases []string      `json:"generated_cases"`
	Files          []ManagedFile `json:"files"`
	Phase          string        `json:"phase"`
	Note           string        `json:"note"`
}

func Hash(data []byte) string { h := sha256.Sum256(data); return hex.EncodeToString(h[:]) }
func ShortID(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:4]) }
func String(m map[string]any, k string) string {
	if x, ok := m[k].(string); ok {
		return x
	}
	return ""
}
func Map(x any) map[string]any {
	if m, ok := x.(map[string]any); ok {
		return m
	}
	return nil
}
func Array(x any) []any {
	if a, ok := x.([]any); ok {
		return a
	}
	return nil
}
func Keys(m map[string]any) []string {
	a := make([]string, 0, len(m))
	for k := range m {
		a = append(a, k)
	}
	sort.Strings(a)
	return a
}
func JSON(x any) []byte { b, _ := json.MarshalIndent(x, "", "  "); return append(b, '\n') }
func ReadJSONFile(path string, v any) error {
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if st.Size() > 16<<20 {
		return fmt.Errorf("JSON artifact exceeds 16 MiB limit")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(b) > 16<<20 {
		return fmt.Errorf("JSON artifact exceeds 16 MiB limit")
	}
	if err := rejectDuplicateJSONKeys(b); err != nil {
		return fmt.Errorf("ambiguous JSON artifact: %w", err)
	}
	return json.Unmarshal(b, v)
}
func (p *Plan) Recount() {
	p.Counts = map[string]int{}
	for _, c := range p.Cases {
		p.Counts[c.Status]++
	}
}
func (p Plan) Check() error {
	if p.Version != SchemaVersion || p.Document.Version != SchemaVersion {
		return fmt.Errorf("unsupported plan schema version")
	}
	if p.Document.SourceHash == "" {
		return fmt.Errorf("missing provenance source hash")
	}
	// Persisted plan files are untrusted: recheck execution invariants against the imported document.
	opIndex := map[string]Operation{}
	for _, op := range p.Document.Operations {
		k := op.Method + "\x00" + op.Path + "\x00" + op.ID
		if _, ok := opIndex[k]; ok {
			return fmt.Errorf("duplicate document operation %q", op.ID)
		}
		opIndex[k] = op
	}
	ids := map[string]bool{}
	counts := map[string]int{}
	for _, c := range p.Cases {
		if ids[c.ID] {
			return fmt.Errorf("duplicate case id %q", c.ID)
		}
		ids[c.ID] = true
		if c.ID != ShortID(c.Method+" "+c.Path+" "+c.OperationID) {
			return fmt.Errorf("case id mismatch: %s", c.ID)
		}
		op, ok := opIndex[c.Method+"\x00"+c.Path+"\x00"+c.OperationID]
		if !ok {
			return fmt.Errorf("case %q does not match an imported operation", c.ID)
		}
		if !SafeMethod(c.Method) || c.SafeMethod != SafeMethod(c.Method) {
			if c.Status == Ready {
				return fmt.Errorf("unsafe method in ready case %s", c.ID)
			}
		}
		if c.Status == Ready && !ValidAPIPath(c.Path) {
			return fmt.Errorf("invalid API path in ready case %s", c.ID)
		}
		if !reflect.DeepEqual(c.Parameters, op.Parameters) || !reflect.DeepEqual(c.Body, op.BodyExample) {
			return fmt.Errorf("untrusted request parameters/body in case %s", c.ID)
		}
		if c.Status == Ready {
			if len(op.UnsupportedFeatures) > 0 || op.NeedsAuth || !SafeMethod(op.Method) {
				return fmt.Errorf("blocked operation marked ready: %s", c.ID)
			}
			if c.ExpectedStatus < 100 || c.ExpectedStatus > 599 {
				return fmt.Errorf("ready case missing expected status: %s", c.ID)
			}
			if c.OracleSource == "CONTRACT" {
				if len(op.ExpectedStatuses) != 1 || op.ExpectedStatuses[0] != c.ExpectedStatus {
					return fmt.Errorf("contract oracle mismatch for case %s", c.ID)
				}
			} else if c.OracleSource == "USER_APPROVED" {
				if strings.TrimSpace(c.ApprovedBy) == "" || strings.TrimSpace(c.Explanation) == "" {
					return fmt.Errorf("approval provenance missing for case %s", c.ID)
				}
			} else {
				return fmt.Errorf("untrusted oracle for case %s", c.ID)
			}
			if missingInputs(c) {
				return fmt.Errorf("ready case missing data: %s", c.ID)
			}
			for _, param := range op.Parameters {
				if param.Required && c.Values[param.In+"."+param.Name] == "" {
					return fmt.Errorf("required parameter missing for case %s", c.ID)
				}
			}
			if op.BodyPresent && op.BodyExample == nil {
				return fmt.Errorf("request body missing for case %s", c.ID)
			}
			expected := op.ResponseContracts[c.ExpectedStatus]
			if c.ResponseJSON != expected.JSON || c.ResponseRootType != expected.RootType || !reflect.DeepEqual(DistinctStrings(c.ResponseRequired), DistinctStrings(expected.Required)) {
				return fmt.Errorf("response assertions mismatch chosen status in case %s", c.ID)
			}
			for _, h := range op.Parameters {
				if h.In == "header" && SensitiveHeader(h.Name) {
					return fmt.Errorf("credential-bearing header cannot be in ready case %s", c.ID)
				}
			}
		}
		switch c.Status {
		case Ready, NeedData, NeedOracle, Unsupported, Unsafe:
		default:
			return fmt.Errorf("invalid case status %q", c.Status)
		}
		counts[c.Status]++
	}
	// Suggestions are advisory, never runnable cases. A tampered saved plan may
	// not introduce or recategorize proposals as if they were approved tests.
	expectedSuggestions := ProposeTestCases(p.Document)
	if len(p.Suggestions) != len(expectedSuggestions) {
		return fmt.Errorf("review suggestions do not match imported schema")
	}
	for i, suggestion := range p.Suggestions {
		if suggestion != expectedSuggestions[i] || (suggestion.Status != NeedOracle && suggestion.Status != Unsafe) {
			return fmt.Errorf("review suggestion mismatch at %d", i)
		}
	}
	for status, count := range counts {
		if p.Counts[status] != count {
			return fmt.Errorf("case counters do not match entries")
		}
	}
	for status, count := range p.Counts {
		if counts[status] != count {
			return fmt.Errorf("case counters contain misleading data")
		}
	}
	return nil
}

// ValidAPIPath rejects authority-like and ambiguous URL forms that could escape the approved origin.
func ValidAPIPath(s string) bool {
	return strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "//") && !strings.ContainsAny(s, "\\?#\r\n\x00") && !strings.Contains(strings.ToLower(s), "%2f%2f")
}

// SensitiveHeader is conservative: credentials must be injected through a dedicated runtime secret adapter.
func SensitiveHeader(name string) bool {
	n := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(name, "-", ""), "_", ""))
	for _, v := range []string{"authorization", "auth", "cookie", "apikey", "token", "secret", "password", "session", "credential", "proxyauthorization", "setcookie"} {
		if strings.Contains(n, v) {
			return true
		}
	}
	return false
}
func SafeMethod(method string) bool {
	return method == "GET" || method == "HEAD" || method == "OPTIONS"
}
func DistinctStrings(in []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}
func NormalizePackage(v string) (string, error) {
	if v == "" {
		return "engineering.qa.generated", nil
	}
	for _, part := range strings.Split(v, ".") {
		if part == "" {
			return "", fmt.Errorf("empty package component")
		}
		for i, ch := range part {
			if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || i > 0 && ch >= '0' && ch <= '9' || ch == '_') {
				return "", fmt.Errorf("invalid Java package component %q", part)
			}
		}
	}
	return v, nil
}

// HTTP transport/control headers are not application headers and must not be
// replayed as literal values in generated tests.
func unsafeTransportHeader(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	switch n {
	case "host", "content-length", "transfer-encoding", "connection", "upgrade", "proxy-connection", "forwarded", "x-forwarded-host", "x-forwarded-proto":
		return true
	}
	return false
}
