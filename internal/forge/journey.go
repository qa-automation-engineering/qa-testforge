package forge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// Journey is an explicitly approved test recipe. It is intentionally separate
// from imported OpenAPI/Postman: neither format by itself proves business rules.
// A Journey may execute mutations ONLY after an explicit CLI/runtime opt-in.
type Journey struct {
	SchemaVersion string        `json:"schema_version"`
	Name          string        `json:"name"`
	ApprovedBy    string        `json:"approved_by"`
	Rationale     string        `json:"rationale"`
	Steps         []JourneyStep `json:"steps"`
	Cleanup       []JourneyStep `json:"cleanup,omitempty"`
	SourceSHA256  string        `json:"source_sha256,omitempty"`
}

type JourneyStep struct {
	ID             string             `json:"id"`
	Kind           string             `json:"kind"` // http, sql_read, sql_seed, sql_cleanup
	Method         string             `json:"method,omitempty"`
	Path           string             `json:"path,omitempty"`
	Query          map[string]string  `json:"query,omitempty"`
	Headers        map[string]string  `json:"headers,omitempty"`
	Body           any                `json:"body,omitempty"`
	AuthEnv        string             `json:"auth_env,omitempty"` // names only; secrets never serialized
	ExpectedStatus int                `json:"expected_status,omitempty"`
	Capture        map[string]string  `json:"capture,omitempty"` // variable -> restricted JSON field path
	Assert         []JourneyAssertion `json:"assert,omitempty"`
	SQL            string             `json:"sql,omitempty"`
	Args           []string           `json:"args,omitempty"`
	ExpectedScalar *string            `json:"expected_scalar,omitempty"` // for sql_read
	ExpectedRows   *int               `json:"expected_rows,omitempty"`   // for SQL mutations
}

type JourneyAssertion struct {
	Path   string `json:"path"`
	Equals any    `json:"equals,omitempty"`
	Exists *bool  `json:"exists,omitempty"`
}

var journeyVar = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,40}$`)
var journeyPath = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*){0,6}$`)
var placeholder = regexp.MustCompile(`\{\{([A-Za-z][A-Za-z0-9_]{0,40})\}\}`)
var strictEnvName = regexp.MustCompile(`^TESTFORGE_[A-Z][A-Z0-9_]{0,79}$`)
var sqlReadStart = regexp.MustCompile(`(?i)^SELECT\s`)
var sqlSeedStart = regexp.MustCompile(`(?i)^INSERT\s+INTO\s`)
var sqlDeleteStart = regexp.MustCompile(`(?i)^DELETE\s+FROM\s`)
var forbiddenSQL = regexp.MustCompile(`(?i)(;|--|/\*|\*/|\b(UPDATE|CREATE|ALTER|DROP|TRUNCATE|CALL|EXEC|COPY|GRANT|REVOKE|DO|SET|RETURNING|UNION|WITH|FOR\s+UPDATE|PG_READ_FILE|DBLINK)\b)`)

// ParseJourneyBytes is shared by CLI and the local GUI. Parsing never performs
// HTTP requests or executes imported JSON/JavaScript.
func ParseJourneyBytes(b []byte) (Journey, error) {
	var j Journey
	if len(b) == 0 || len(b) > 1<<20 {
		return j, fmt.Errorf("journey requires 1..1048576 bytes")
	}
	if err := rejectDuplicateJSONKeys(b); err != nil {
		return j, fmt.Errorf("ambiguous journey JSON: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&j); err != nil {
		return j, fmt.Errorf("invalid journey: %w", err)
	}
	var remainder any
	if err := decoder.Decode(&remainder); err == nil {
		return j, fmt.Errorf("trailing JSON values not allowed")
	} else if err.Error() != "EOF" {
		return j, fmt.Errorf("trailing invalid JSON: %w", err)
	}
	// The source SHA-256 is provenance, NOT a signature or authorization.
	j.SourceSHA256 = Hash(b)
	return j, j.Validate()
}
func ReadJourney(path string) (Journey, error) {
	st, e := os.Stat(path)
	if e != nil {
		return Journey{}, e
	}
	if !st.Mode().IsRegular() || st.Size() > 1<<20 {
		return Journey{}, fmt.Errorf("journey must be a regular file <=1 MiB")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Journey{}, err
	}
	return ParseJourneyBytes(b)
}

func (j Journey) HasMutations() bool {
	for _, s := range j.Steps {
		if s.Kind == "sql_seed" || s.Kind == "sql_cleanup" || s.Kind == "http" && !SafeMethod(s.Method) {
			return true
		}
	}
	for _, s := range j.Cleanup {
		if s.Kind == "sql_seed" || s.Kind == "sql_cleanup" || s.Kind == "http" && !SafeMethod(s.Method) {
			return true
		}
	}
	return false
}
func (j Journey) HasDBWrites() bool {
	for _, s := range append(append([]JourneyStep{}, j.Steps...), j.Cleanup...) {
		if s.Kind == "sql_seed" || s.Kind == "sql_cleanup" {
			return true
		}
	}
	return false
}
func (j Journey) HasSQL() bool {
	for _, s := range append(append([]JourneyStep{}, j.Steps...), j.Cleanup...) {
		if strings.HasPrefix(s.Kind, "sql_") {
			return true
		}
	}
	return false
}
func (j Journey) Validate() error {
	if j.SchemaVersion != "1" {
		return fmt.Errorf("unsupported journey schema version (expected 1)")
	}
	if len(j.Name) < 3 || len(j.Name) > 120 || strings.TrimSpace(j.ApprovedBy) == "" || len(j.ApprovedBy) > 100 || strings.TrimSpace(j.Rationale) == "" || len(j.Rationale) > 600 {
		return fmt.Errorf("journey requires name, approved_by and rationale")
	}
	if len(j.Steps) == 0 || len(j.Steps) > 30 || len(j.Cleanup) > 20 {
		return fmt.Errorf("journey must have 1..30 steps and at most 20 cleanup steps")
	}
	defined := map[string]bool{}
	usedIDs := map[string]bool{}
	for _, section := range []struct {
		name  string
		steps []JourneyStep
	}{{"steps", j.Steps}, {"cleanup", j.Cleanup}} {
		for i, s := range section.steps {
			if !journeyVar.MatchString(s.ID) || usedIDs[s.ID] {
				return fmt.Errorf("invalid/duplicate step id %q", s.ID)
			}
			usedIDs[s.ID] = true
			if section.name == "cleanup" && s.Kind != "http" && s.Kind != "sql_cleanup" {
				return fmt.Errorf("cleanup step %s must be http or sql_cleanup", s.ID)
			}
			if s.Kind == "http" {
				if !(s.Method == "GET" || s.Method == "POST" || s.Method == "PUT" || s.Method == "PATCH" || s.Method == "DELETE" || s.Method == "HEAD") || !ValidAPIPath(s.Path) {
					return fmt.Errorf("step %s: invalid HTTP method/path", s.ID)
				}
				if s.ExpectedStatus < 100 || s.ExpectedStatus > 599 {
					return fmt.Errorf("step %s: explicit expected_status 100..599 required", s.ID)
				}
				if s.SQL != "" || len(s.Args) > 0 || s.ExpectedScalar != nil || s.ExpectedRows != nil {
					return fmt.Errorf("step %s: SQL fields not allowed on HTTP", s.ID)
				}
				if s.AuthEnv != "" && !strictEnvName.MatchString(s.AuthEnv) {
					return fmt.Errorf("step %s: auth_env must be TESTFORGE_* name", s.ID)
				}
				for key, value := range s.Headers {
					if SensitiveHeader(key) || unsafeTransportHeader(key) || strings.ContainsAny(key, "\r\n:") || len(key) == 0 || len(key) > 80 || strings.ContainsAny(value, "\r\n") || len(value) > 500 {
						return fmt.Errorf("step %s: unsafe HTTP header %q", s.ID, key)
					}
				}
				for k, v := range s.Query {
					if k == "" || len(k) > 100 || strings.ContainsAny(k, "\r\n") || len(v) > 500 {
						return fmt.Errorf("step %s: invalid query", s.ID)
					}
				}
				if section.name == "cleanup" && len(s.Capture) > 0 {
					return fmt.Errorf("cleanup cannot capture values")
				}
			} else if s.Kind == "sql_read" || s.Kind == "sql_seed" || s.Kind == "sql_cleanup" {
				if s.Method != "" || s.Path != "" || s.Body != nil || len(s.Headers) > 0 || len(s.Query) > 0 || s.AuthEnv != "" || s.ExpectedStatus != 0 || len(s.Capture) > 0 || len(s.Assert) > 0 {
					return fmt.Errorf("step %s: HTTP fields not allowed on SQL", s.ID)
				}
				stmt := strings.TrimSpace(s.SQL)
				if len(stmt) == 0 || len(stmt) > 4096 || forbiddenSQL.MatchString(stmt) {
					return fmt.Errorf("step %s: unsafe SQL statement", s.ID)
				}
				switch s.Kind {
				case "sql_read":
					if !sqlReadStart.MatchString(stmt) || s.ExpectedScalar == nil || s.ExpectedRows != nil {
						return fmt.Errorf("step %s: read-only SELECT and expected_scalar required", s.ID)
					}
				case "sql_seed":
					if section.name == "cleanup" || !sqlSeedStart.MatchString(stmt) || s.ExpectedRows == nil {
						return fmt.Errorf("step %s: INSERT and expected_rows required", s.ID)
					}
				case "sql_cleanup":
					if !sqlDeleteStart.MatchString(stmt) || s.ExpectedRows == nil || !strings.Contains(strings.ToUpper(stmt), " WHERE ") {
						return fmt.Errorf("step %s: scoped DELETE WHERE and expected_rows required", s.ID)
					}
				}
				if strings.Count(stmt, "?") != len(s.Args) {
					return fmt.Errorf("step %s: SQL placeholders/args mismatch", s.ID)
				}
				if s.ExpectedRows != nil && (*s.ExpectedRows < 0 || *s.ExpectedRows > 10000) {
					return fmt.Errorf("step %s: expected_rows out of bounds", s.ID)
				}
			} else {
				return fmt.Errorf("step %s: unsupported kind %q", s.ID, s.Kind)
			}
			if s.Body != nil {
				b, err := json.Marshal(s.Body)
				if err != nil || len(b) > 16<<10 {
					return fmt.Errorf("step %s: body invalid/too large", s.ID)
				}
				if section.name == "cleanup" && s.Body != nil {
					return fmt.Errorf("step %s: cleanup body prohibited", s.ID)
				}
			}
			// Every placeholder must have been captured by an earlier *main* step.
			refs := strings.Join([]string{s.Path, s.SQL, s.AuthEnv}, " ")
			for _, v := range s.Args {
				refs += " " + v
			}
			for _, v := range s.Query {
				refs += " " + v
			}
			for _, v := range s.Headers {
				refs += " " + v
			}
			if s.ExpectedScalar != nil {
				refs += " " + *s.ExpectedScalar
			}
			if strings.Contains(s.SQL, "{{") {
				return fmt.Errorf("step %s: use ? bind parameters instead of SQL text interpolation", s.ID)
			}
			if s.Body != nil {
				b, _ := json.Marshal(s.Body)
				refs += " " + string(b)
			}
			for _, m := range placeholder.FindAllStringSubmatch(refs, -1) {
				if !defined[m[1]] {
					return fmt.Errorf("step %s: missing earlier capture %s", s.ID, m[1])
				}
			}
			if strings.Contains(refs, "{{") && len(placeholder.FindAllString(refs, -1)) != strings.Count(refs, "{{") {
				return fmt.Errorf("step %s: invalid variable placeholder", s.ID)
			}
			if s.Kind == "http" {
				if (s.Method == "HEAD" || s.ExpectedStatus == 204) && (len(s.Assert) > 0 || len(s.Capture) > 0) {
					return fmt.Errorf("step %s: no JSON assertions allowed for bodyless response", s.ID)
				}
				for _, a := range s.Assert {
					if !journeyPath.MatchString(a.Path) {
						return fmt.Errorf("step %s: unsafe JSON assertion path", s.ID)
					}
					if a.Exists == nil && a.Equals == nil {
						return fmt.Errorf("step %s: assertion requires equals or exists", s.ID)
					}
				}
				for k, v := range s.Capture {
					if !journeyVar.MatchString(k) || !journeyPath.MatchString(v) || defined[k] {
						return fmt.Errorf("step %s: invalid or duplicate capture", s.ID)
					}
				}
				if section.name == "steps" {
					for k := range s.Capture {
						defined[k] = true
					}
				}
			}
			_ = i
		}
	}
	// No ad-hoc executor for a state-changing journey without explicit teardown.
	if j.HasMutations() && len(j.Cleanup) == 0 {
		return fmt.Errorf("mutating journey requires explicit cleanup steps")
	}
	return nil
}

func GenerateJourneyArtifacts(j Journey, opt GenerationOptions) (map[string][]byte, Manifest, error) {
	if err := j.Validate(); err != nil {
		return nil, Manifest{}, err
	}
	framework := strings.ToLower(opt.Framework)
	if framework == "" {
		framework = "junit5"
	}
	if framework != "junit5" && framework != "testng" {
		return nil, Manifest{}, fmt.Errorf("invalid framework")
	}
	pkg, err := NormalizePackage(opt.Package)
	if err != nil {
		return nil, Manifest{}, err
	}
	filePath := "src/test/java/" + strings.ReplaceAll(pkg, ".", "/") + "/GeneratedBusinessJourneyTest.java"
	files := map[string][]byte{filePath: []byte(generateJourneyJava(j, pkg, framework)), "JOURNEY_PLAN.json": JSON(j), "README_GENERATED.md": []byte(journeyReadme(j, framework, opt.ExistingProject))}
	if !opt.ExistingProject {
		files["pom.xml"] = []byte(generateJourneyPOM(framework, j.HasSQL()))
	}
	report := JourneyReportHTML(j, "GENERATED")
	files["report.html"] = []byte(report)
	man := Manifest{SchemaVersion: SchemaVersion, Product: "QA TestForge", SourceSHA256: j.SourceSHA256, Framework: framework, JavaPackage: pkg, GeneratedCases: []string{"journey:" + ShortID(j.Name)}, Phase: "GENERATED", Note: "User-approved business journey; generation only, not compilation/execution."}
	paths := make([]string, 0, len(files))
	for k := range files {
		paths = append(paths, k)
	}
	sort.Strings(paths)
	for _, name := range paths {
		man.Files = append(man.Files, ManagedFile{Path: name, SHA256: Hash(files[name]), Bytes: len(files[name])})
	}
	files["manifest.json"] = JSON(man)
	return files, man, nil
}
