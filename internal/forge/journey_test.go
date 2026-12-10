package forge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func demoJourney() Journey {
	expected := "125"
	return Journey{SchemaVersion: "1", Name: "Synthetic banking transfer", ApprovedBy: "QA Engineer", Rationale: "Approved synthetic test environment", Steps: []JourneyStep{
		{ID: "create", Kind: "http", Method: "POST", Path: "/transfer", ExpectedStatus: 201, Body: map[string]any{"amount": 125, "description": "alpha"}, Capture: map[string]string{"id": "transferId"}, Assert: []JourneyAssertion{{Path: "status", Equals: "CONFIRMED"}}},
		{ID: "read", Kind: "http", Method: "GET", Path: "/transfer/{{id}}", ExpectedStatus: 200, Assert: []JourneyAssertion{{Path: "amount", Equals: 125}}},
		{ID: "checkDB", Kind: "sql_read", SQL: "SELECT amount FROM test_transfers WHERE id = ?", Args: []string{"{{id}}"}, ExpectedScalar: &expected},
	}, Cleanup: []JourneyStep{{ID: "cleanup", Kind: "http", Method: "DELETE", Path: "/transfer/{{id}}", ExpectedStatus: 204}}}
}
func TestJourneyValidatedGeneratedDeterministic(t *testing.T) {
	j := demoJourney()
	if e := j.Validate(); e != nil {
		t.Fatal(e)
	}
	a, m, e := GenerateJourneyArtifacts(j, GenerationOptions{Framework: "junit5"})
	if e != nil {
		t.Fatal(e)
	}
	b, _, e := GenerateJourneyArtifacts(j, GenerationOptions{Framework: "junit5"})
	if e != nil {
		t.Fatal(e)
	}
	for n, body := range a {
		if string(body) != string(b[n]) {
			t.Fatalf("nondeterministic %s", n)
		}
	}
	if len(m.GeneratedCases) != 1 || !strings.Contains(string(a["pom.xml"]), "postgresql") {
		t.Fatal("wrong manifest or JDBC")
	}
	path := "src/test/java/engineering/qa/generated/GeneratedBusinessJourneyTest.java"
	js := string(a[path])
	for _, needle := range []string{"try {", "finally {", "statusCode(201)", "statusCode(204)", "TESTFORGE_ALLOW_MUTATIONS", "openDB(false)", "TESTFORGE_APPROVED_JDBC_URL"} {
		if !strings.Contains(js, needle) {
			t.Errorf("missing Java contract %s", needle)
		}
	}
	dir := filepath.Join(t.TempDir(), "stage")
	if e := StageFiles(dir, a); e != nil {
		t.Fatal(e)
	}
	if _, e := VerifyManifest(dir); e != nil {
		t.Fatal(e)
	}
}
func TestJourneyRejectsUnsupportedUnsafeCases(t *testing.T) {
	table := []struct {
		name   string
		change func(*Journey)
	}{
		{"no cleanup", func(j *Journey) { j.Cleanup = nil }},
		{"not approved", func(j *Journey) { j.ApprovedBy = "" }},
		{"shell in path", func(j *Journey) { j.Steps[0].Path = "//evil.example/transfer" }},
		{"wrong oracle", func(j *Journey) { j.Steps[0].ExpectedStatus = 0 }},
		{"unknown capture", func(j *Journey) { j.Steps[1].Path = "/transfer/{{notyet}}" }},
		{"credential header", func(j *Journey) { j.Steps[0].Headers = map[string]string{"Authorization": "Bearer literal-secret"} }},
		{"SQL mutation masquerades as read", func(j *Journey) { j.Steps[2].SQL = "UPDATE accounts SET balance=0" }},
		{"SQL inline substitution", func(j *Journey) {
			j.Steps[2].SQL = "SELECT amount FROM test_transfers WHERE id='{{id}}'"
			j.Steps[2].Args = nil
		}},
		{"SQL multi statements", func(j *Journey) { j.Steps[2].SQL = "SELECT 1; DELETE FROM accounts" }},
		{"empty SQL expected", func(j *Journey) { j.Steps[2].ExpectedScalar = nil }},
		{"Postman-like script", func(j *Journey) { j.Steps[0].Kind = "javascript" }},
		{"missing env", func(j *Journey) { j.Steps[0].AuthEnv = "JAVA_HOME" }},
		{"bodyless assertions", func(j *Journey) { j.Steps[0].ExpectedStatus = 204 }},
	}
	for _, item := range table {
		t.Run(item.name, func(t *testing.T) {
			j := demoJourney()
			item.change(&j)
			if e := j.Validate(); e == nil {
				t.Fatal("dangerous journey accepted")
			}
		})
	}
}
func TestJourneyRejectsDuplicateUnknownJSONFields(t *testing.T) {
	j := demoJourney()
	path := filepath.Join(t.TempDir(), "journey.json")
	content := JSON(j)
	if e := os.WriteFile(path, content, 0644); e != nil {
		t.Fatal(e)
	}
	if _, e := ReadJourney(path); e != nil {
		t.Fatal(e)
	}
	content = append([]byte("{\"schema_version\":\"1\",\"schema_version\":\"1\",\"name\":\"x\"}"), '\n')
	if e := os.WriteFile(path, content, 0644); e != nil {
		t.Fatal(e)
	}
	if _, e := ReadJourney(path); e == nil {
		t.Fatal("duplicate JSON accepted")
	}
	content = append(JSON(j)[:len(JSON(j))-2], []byte(",\"unreviewed_script\":\"run\"}\n")...)
	if e := os.WriteFile(path, content, 0644); e != nil {
		t.Fatal(e)
	}
	if _, e := ReadJourney(path); e == nil {
		t.Fatal("unknown key accepted")
	}
}
func TestJourneySQLWriteGates(t *testing.T) {
	j := demoJourney()
	j.Steps[2] = JourneyStep{ID: "seed", Kind: "sql_seed", SQL: "INSERT INTO fixtures(id) VALUES (?)", Args: []string{"qa-1"}, ExpectedRows: intPtr(1)}
	j.Cleanup = append(j.Cleanup, JourneyStep{ID: "cleanDB", Kind: "sql_cleanup", SQL: "DELETE FROM fixtures WHERE id = ?", Args: []string{"qa-1"}, ExpectedRows: intPtr(1)})
	if e := j.Validate(); e != nil {
		t.Fatal(e)
	}
	if !j.HasDBWrites() || !j.HasMutations() {
		t.Fatal("mutation flags not set")
	}
	files, _, e := GenerateJourneyArtifacts(j, GenerationOptions{Framework: "testng"})
	if e != nil {
		t.Fatal(e)
	}
	src := string(files["src/test/java/engineering/qa/generated/GeneratedBusinessJourneyTest.java"])
	if !strings.Contains(src, "executeWrite") || !strings.Contains(src, "TESTFORGE_ALLOW_DB_WRITES") {
		t.Fatal("DB writes unguarded")
	}
}
func intPtr(n int) *int { return &n }

// Failures in a content assertion must not prevent capture of a cleanup ID.
func TestJourneyCapturesBeforeAssertionsForCleanup(t *testing.T) {
	j := demoJourney()
	files, _, e := GenerateJourneyArtifacts(j, GenerationOptions{Framework: "junit5"})
	if e != nil {
		t.Fatal(e)
	}
	src := string(files["src/test/java/engineering/qa/generated/GeneratedBusinessJourneyTest.java"])
	capture := strings.Index(src, `vars.put("id",String.valueOf(v))`)
	assertion := strings.Index(src, `"JSON field: "+"status"`)
	if capture < 0 || assertion < 0 || capture >= assertion {
		t.Fatalf("cleanup ID captured too late: capture=%d assertion=%d", capture, assertion)
	}
}

func TestJourneyCleanupIndependentlyAttemptsAllActions(t *testing.T) {
	j := demoJourney()
	j.Cleanup = append(j.Cleanup, JourneyStep{ID: "cleanupAfterFailure", Kind: "http", Method: "DELETE", Path: "/cleanup-audit/{{id}}", ExpectedStatus: 204})
	if err := j.Validate(); err != nil {
		t.Fatal(err)
	}
	files, _, err := GenerateJourneyArtifacts(j, GenerationOptions{Framework: "junit5"})
	if err != nil {
		t.Fatal(err)
	}
	java := string(files["src/test/java/engineering/qa/generated/GeneratedBusinessJourneyTest.java"])
	if count := strings.Count(java, "catch (Throwable cleanupFailure)"); count != 2 {
		t.Fatalf("want separate try/catch per cleanup step; got %d", count)
	}
	first := strings.Index(java, "// Step cleanup (http)")
	second := strings.Index(java, "// Step cleanupAfterFailure (http)")
	if first < 0 || second < first || strings.Index(java[first:second], "catch (Throwable cleanupFailure)") < 0 {
		t.Fatal("second cleanup is not independently attempted after the first")
	}
	if !strings.Contains(java, "failure.addSuppressed(cleanupFailure)") {
		t.Fatal("cleanup exceptions must not hide earlier assertions")
	}
}
