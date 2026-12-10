package forge

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestReviewOnlySuggestionsUseActualOASConstraints(t *testing.T) {
	const source = `{"openapi":"3.1.0","info":{"title":"Synthetic","version":"1"},"paths":{"/items/{itemId}":{"get":{"operationId":"getItem","parameters":[{"in":"path","name":"itemId","required":true,"schema":{"type":"string","minLength":2,"maxLength":20,"pattern":"^[a-z0-9]+$"}},{"in":"query","name":"kind","required":true,"schema":{"type":"string","enum":["a","b"]}},{"in":"query","name":"page","schema":{"type":"integer","minimum":1,"maximum":99}}],"responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"type":"object","required":["id"],"properties":{"id":{"type":"string"}}}}}}}}},"/items":{"post":{"operationId":"createItem","requestBody":{"required":true,"content":{"application/json":{"schema":{"type":"object"}}}},"responses":{"201":{"description":"created"}}}}}}`
	d, err := ParseDocument([]byte(source), "case.json")
	if err != nil {
		t.Fatal(err)
	}
	p := CreatePlan(d, PlanOptions{Values: map[string]string{"path.itemId": "a1", "query.kind": "a", "query.page": "1"}})
	if err := p.Check(); err != nil {
		t.Fatal(err)
	}
	if len(p.Suggestions) < 8 {
		t.Fatalf("expect several meaningful suggestions, got %d: %+v", len(p.Suggestions), p.Suggestions)
	}
	intents := map[string]bool{}
	for _, s := range p.Suggestions {
		intents[s.Intent] = true
		if s.OracleSource != "HEURISTIC_SUGGESTION" {
			t.Fatalf("assertion not clearly marked suggestion: %+v", s)
		}
		if s.Status != NeedOracle && s.Status != Unsafe {
			t.Fatalf("suggestion promoted to executable: %+v", s)
		}
	}
	for _, name := range []string{"required-missing", "boundary-minimum", "boundary-maximum", "boundary-minlength", "boundary-maxlength", "pattern-invalid", "enum-invalid", "body-missing", "workflow"} {
		if !intents[name] {
			t.Fatalf("missing %s: %v", name, intents)
		}
	}
	files, man, e := GenerateArtifacts(p, GenerationOptions{Framework: "junit5"})
	if e != nil {
		t.Fatal(e)
	}
	if len(man.GeneratedCases) != 1 {
		t.Fatalf("unexpected generated count: %+v", man.GeneratedCases)
	}
	java := string(files["src/test/java/engineering/qa/generated/GeneratedApiContractTest.java"])
	if strings.Contains(java, "createItem") || strings.Contains(java, ".post(") {
		t.Fatalf("suggested unsafe test became executable: %s", java)
	}
	report := string(files["report.html"])
	if !strings.Contains(report, "Review-only test ideas") || !strings.Contains(report, "boundary-minimum") || !strings.Contains(report, "never counted as passing tests") {
		t.Fatal("suggestions missing disclaimer in HTML report")
	}
	if strings.Contains(java, "statusCode(400)") {
		t.Fatal("negative oracle was invented")
	}
}

func TestSuggestionPlanTamperingCannotPromoteExecution(t *testing.T) {
	p := testPlan(t)
	if len(p.Suggestions) == 0 {
		t.Fatal("expected suggestions in basic test plan")
	}
	p.Suggestions[0].Status = Ready
	if err := p.Check(); err == nil {
		t.Fatal("tampered suggestion status accepted")
	}
	p = testPlan(t)
	p.Suggestions[0].Rationale = "Inferred and passed without review"
	if err := p.Check(); err == nil {
		t.Fatal("tampered rationale accepted")
	}
	p = testPlan(t)
	p.Suggestions = append(p.Suggestions, CaseSuggestion{ID: "bad", Status: Ready})
	if err := p.Check(); err == nil {
		t.Fatal("added unchecked suggestion accepted")
	}
}

func TestReviewSuggestionsAreStableAcrossSerialization(t *testing.T) {
	p := testPlan(t)
	raw := JSON(p)
	var copy Plan
	if err := json.Unmarshal(raw, &copy); err != nil {
		t.Fatal(err)
	}
	if err := copy.Check(); err != nil {
		t.Fatal(err)
	}
	if string(raw) != string(JSON(copy)) {
		t.Fatal("lossy serialization of review suggestions")
	}
}
