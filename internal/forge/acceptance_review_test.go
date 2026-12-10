package forge

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func parseForGate(t *testing.T, raw string) Plan {
	t.Helper()
	d, e := ParseDocument([]byte(raw), "review-fixture.json")
	if e != nil {
		t.Fatal(e)
	}
	return CreatePlan(d, PlanOptions{})
}

func TestAcceptanceA05Postman3ExplicitRefusal(t *testing.T) {
	doc := `{"info":{"schema":"https://schema.getpostman.com/json/collection/v3.0.0/collection.json"},"item":[{"name":"x","request":{"method":"GET","url":"/x"}}]}`
	_, e := ParseDocument([]byte(doc), "postman-v3.json")
	if e == nil || !strings.Contains(e.Error(), "UNSUPPORTED_VERSION") {
		t.Fatal("Postman3 must be explicitly rejected", e)
	}
}

func TestAcceptanceA08RecursiveSchemaRef(t *testing.T) {
	doc := `{"openapi":"3.1.0","components":{"schemas":{"Node":{"$ref":"#/components/schemas/Node"}}},"paths":{"/tree":{"get":{"operationId":"tree","responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"$ref":"#/components/schemas/Node"}}}}}}}}}`
	p := parseForGate(t, doc)
	if p.Counts[Unsupported] != 1 {
		t.Fatalf("recursive ref should be UNSUPPORTED not READY: %v", p.Counts)
	}
}

func TestAcceptanceA10Response204And201(t *testing.T) {
	doc := `{"openapi":"3.0.3","paths":{"/remove":{"post":{"operationId":"create","responses":{"201":{"description":"created"}}}},"/empty":{"get":{"operationId":"empty","responses":{"204":{"description":"none"}}}}}}`
	p := parseForGate(t, doc)
	if p.Counts[Unsafe] != 1 || p.Counts[Ready] != 1 {
		t.Fatal(p.Counts)
	}
	files, _, e := GenerateArtifacts(p, GenerationOptions{})
	if e != nil {
		t.Fatal(e)
	}
	src := string(files["src/test/java/engineering/qa/generated/GeneratedApiContractTest.java"])
	if !strings.Contains(src, "statusCode(204)") || strings.Contains(src, "contentType(") || strings.Contains(src, `getMap("$")`) || strings.Contains(src, `/remove`) {
		t.Fatal("204/201 response misrepresented", src)
	}
}

func TestAcceptanceA11UnknownNegativeOracleNotReady(t *testing.T) {
	doc := `{"openapi":"3.1.0","paths":{"/missing":{"get":{"operationId":"getMissing","responses":{"404":{"description":"not found"}}}}}}`
	p := parseForGate(t, doc)
	if p.Counts[NeedOracle] != 1 || p.Counts[Ready] != 0 {
		t.Fatal(p.Counts)
	}
}

func TestAcceptanceA14DuplicateOperationIDBlocked(t *testing.T) {
	TestAuditDuplicateOperationIDNotSilentlyReady(t)
}

func TestAcceptanceA16CredentialHeaderNeverEmitted(t *testing.T) {
	TestAuditBlocksCredentialHeaderEmission(t)
}

func TestAcceptanceA22SafeApplyTamperRollback(t *testing.T) {
	TestManifestTamperDetection(t)
	TestSafeApplyAndManualEdits(t)
}

func TestAcceptanceA26StaleJUnitResultsNotCounted(t *testing.T) {
	TestAuditRejectStaleSurefireReports(t)
}

func TestAcceptanceA27UnsupportedCompositionDiagnosed(t *testing.T) {
	doc := `{"openapi":"3.1.0","paths":{"/x":{"get":{"responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"oneOf":[{"type":"object"},{"type":"array"}]}}}}}}}}}`
	p := parseForGate(t, doc)
	if p.Counts[Unsupported] != 1 {
		t.Fatalf("oneOf represented as ready instead of unsupported: %v", p.Counts)
	}
}

func TestAcceptanceJSONInputLimit(t *testing.T) {
	b := make([]byte, 4<<20+1)
	_, err := ParseDocument(b, "too-large.json")
	if err == nil {
		t.Fatal("4 MiB limit not enforced")
	}
}

func TestAcceptanceReproducibleIdsOnDifferentKeyOrder(t *testing.T) {
	a := `{"openapi":"3.1.0","paths":{"/b":{"get":{"responses":{"200":{"description":"ok"}}}},"/a":{"get":{"responses":{"200":{"description":"ok"}}}}}}`
	b := `{"paths":{"/a":{"get":{"responses":{"200":{"description":"ok"}}}},"/b":{"get":{"responses":{"200":{"description":"ok"}}}}},"openapi":"3.1.0"}`
	pa := parseForGate(t, a)
	pb := parseForGate(t, b)
	if len(pa.Cases) != len(pb.Cases) {
		t.Fatal("different operation count")
	}
	for i := range pa.Cases {
		if pa.Cases[i].ID != pb.Cases[i].ID {
			t.Fatal("operation ID order unstable")
		}
	}
}

func FuzzParseNeverPanics(f *testing.F) {
	f.Add([]byte(`{"openapi":"3.1.0","paths":{"/x":{"get":{"responses":{"200":{"description":"ok"}}}}}}`))
	f.Add([]byte("openapi: 3.1.0\npaths:\n  /foo:\n    get:\n      responses:\n        '200':\n          description: ok\n"))
	f.Add([]byte(`{"info":{"schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},"item":[]}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 100000 {
			return
		}
		d, err := ParseDocument(b, "fuzzed.json")
		if err != nil {
			return
		}
		p := CreatePlan(d, PlanOptions{})
		if err = p.Check(); err != nil {
			t.Fatalf("parsed-and-planned document should be internally consistent: %v", err)
		}
		for _, fw := range []string{"junit5", "testng"} {
			_, _, _ = GenerateArtifacts(p, GenerationOptions{Framework: fw})
		}
		if p.Counts == nil || len(p.Cases) == 0 {
			t.Fatal(fmt.Sprintf("invalid returned document: %+v", d))
		}
		_, _ = json.Marshal(p)
	})
}

func TestAcceptanceDuplicateJSONKeysBlocked(t *testing.T) {
	for _, raw := range []string{
		`{"openapi":"3.2.1","openapi":"3.1.0","paths":{"/x":{"get":{"responses":{"200":{"description":"ok"}}}}}}`,
		`{"openapi":"3.1.0","paths":{"/x":{"get":{"responses":{"200":{"description":"ok"},"200":{"description":"misleading"}}}}}}`,
		"openapi: 3.1.0\npaths:\n  /x:\n    get:\n      responses: {\"200\": {\"description\": \"ok\"}, \"200\": {\"description\": \"not ok\"}}\n",
	} {
		if _, err := ParseDocument([]byte(raw), "ambiguous.input"); err == nil {
			t.Errorf("duplicate key accepted in %s", raw)
		}
	}
}
