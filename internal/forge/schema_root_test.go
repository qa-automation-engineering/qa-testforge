package forge

import (
	"strings"
	"testing"
)

func TestAcceptanceA12AssertJSONRootShape(t *testing.T) {
	for _, tc := range []struct{ name, typ, want string }{
		{"objects", "object", "java.util.Map.class"},
		{"arrays", "array", "java.util.List.class"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := `{"openapi":"3.1.0","paths":{"/items":{"get":{"operationId":"items","responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"type":"` + tc.typ + `"}}}}}}}}}`
			d, e := ParseDocument([]byte(source), "shape.json")
			if e != nil {
				t.Fatal(e)
			}
			p := CreatePlan(d, PlanOptions{})
			if p.Counts[Ready] != 1 {
				t.Fatalf("should have one ready case: %v", p.Counts)
			}
			files, _, e := GenerateArtifacts(p, GenerationOptions{})
			if e != nil {
				t.Fatal(e)
			}
			java := string(files["src/test/java/engineering/qa/generated/GeneratedApiContractTest.java"])
			if !strings.Contains(java, "instanceOf("+tc.want+")") {
				t.Fatalf("missing root type assertion in %s", java)
			}
			p.Cases[0].ResponseRootType = "fake"
			if e = p.Check(); e == nil {
				t.Fatal("tampering response root type was accepted")
			}
		})
	}
}

func TestAcceptanceA13RefuseUnsupportedJSONRootUnionAndScalar(t *testing.T) {
	for _, tc := range []string{`"string"`, `["object","null"]`, `"integer"`} {
		source := `{"openapi":"3.1.0","paths":{"/items":{"get":{"responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"type":` + tc + `}}}}}}}}}`
		d, e := ParseDocument([]byte(source), "union.json")
		if e != nil {
			t.Fatal(e)
		}
		p := CreatePlan(d, PlanOptions{})
		if p.Counts[Unsupported] != 1 || p.Counts[Ready] != 0 {
			t.Fatalf("primitive/union without check should not be READY: %s %v", tc, p.Counts)
		}
	}
}
