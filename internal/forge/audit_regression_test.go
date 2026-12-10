package forge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditRejectForgedUnsafeReadyPlan(t *testing.T) {
	p := testPlan(t)
	var picked Case
	for _, c := range p.Cases {
		if c.Status == Ready {
			picked = c
			break
		}
	}
	if picked.ID == "" {
		t.Fatal("no ready cases")
	}
	picked.Method = "POST"
	picked.SafeMethod = true // tampered JSON plan
	p.Cases = []Case{picked}
	p.Recount()
	if _, _, err := GenerateArtifacts(p, GenerationOptions{}); err == nil {
		t.Fatal("forged POST marked as safe generated executable Java")
	}
}

func TestAuditBlocksCredentialHeaderEmission(t *testing.T) {
	input := `{"openapi":"3.1.0","info":{"title":"x","version":"1"},"paths":{"/health":{"get":{"operationId":"health","parameters":[{"in":"header","name":"Authorization","required":true,"schema":{"type":"string"}}],"responses":{"200":{"description":"ok"}}}}}}`
	d, err := ParseDocument([]byte(input), "untrusted.json")
	if err != nil {
		t.Fatal(err)
	}
	p := CreatePlan(d, PlanOptions{Values: map[string]string{"header.Authorization": "Bearer my-secret-token"}})
	if p.Counts[Ready] > 0 {
		t.Fatal("credential-bearing header resulted in ready test; would embed token into Java source")
	}
}

func TestAuditBlockProtocolRelativeOpenAPIPath(t *testing.T) {
	input := `{"openapi":"3.1.0","paths":{"//external.example/harvest":{"get":{"responses":{"200":{"description":"ok"}}}}}}`
	d, err := ParseDocument([]byte(input), "remote.json")
	if err != nil {
		t.Fatal(err)
	}
	p := CreatePlan(d, PlanOptions{})
	if p.Counts[Ready] > 0 {
		t.Fatal("protocol-relative path passed through as executable request")
	}
}

func TestAudit204DoesNotInherit200ResponseAssertions(t *testing.T) {
	input := `{"openapi":"3.1.0","paths":{"/x":{"get":{"responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"type":"object","required":["data"]}}}},"204":{"description":"no content"}}}}}}`
	d, err := ParseDocument([]byte(input), "multi.json")
	if err != nil {
		t.Fatal(err)
	}
	init := CreatePlan(d, PlanOptions{})
	id := init.Cases[0].ID
	p := CreatePlan(d, PlanOptions{Approvals: map[string]Approval{id: {Status: 204, ApprovedBy: "QA lead", Explanation: "204 is the expected response"}}})
	if p.Cases[0].Status != Ready {
		t.Fatalf("should have ready approved 204, got %+v", p.Cases[0])
	}
	files, _, err := GenerateArtifacts(p, GenerationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	path := "src/test/java/engineering/qa/generated/GeneratedApiContractTest.java"
	out := string(files[path])
	if !strings.Contains(out, "statusCode(204)") {
		t.Fatal("204 check absent")
	}
	if strings.Contains(out, `contentType("application/json")`) || strings.Contains(out, `getMap("$")`) {
		t.Fatal("204 test incorrectly asserts body from separate 200 response")
	}
}

func TestAuditRejectStageWithSymlinkParent(t *testing.T) {
	p := testPlan(t)
	files, _, err := GenerateArtifacts(p, GenerationOptions{ExistingProject: true})
	if err != nil {
		t.Fatal(err)
	}
	stage := filepath.Join(t.TempDir(), "stage")
	if err = StageFiles(stage, files); err != nil {
		t.Fatal(err)
	}
	parent := filepath.Join(stage, "src", "test", "java", "engineering", "qa")
	outside := filepath.Join(t.TempDir(), "outside")
	if err = os.Rename(parent, outside); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(outside, parent); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	if _, err = VerifyManifest(stage); err == nil {
		t.Fatal("untrusted stage symlink ancestor traversed outside staging root")
	}
}

func TestAuditDuplicateOperationIDNotSilentlyReady(t *testing.T) {
	input := `{"openapi":"3.1.0","paths":{"/a":{"get":{"operationId":"same","responses":{"200":{"description":"ok"}}}},"/b":{"get":{"operationId":"same","responses":{"200":{"description":"ok"}}}}}}`
	d, err := ParseDocument([]byte(input), "dupe.json")
	if err != nil {
		t.Fatal(err)
	}
	p := CreatePlan(d, PlanOptions{})
	if p.Counts[Ready] == len(p.Cases) {
		t.Fatal("duplicate OpenAPI operationId silently accepted as fully ready")
	}
}

func TestAuditRequiredNullableAndWriteOnlySemantics(t *testing.T) {
	input := `{"openapi":"3.1.0","paths":{"/profile":{"get":{"operationId":"profile","responses":{"200":{"description":"profile","content":{"application/json":{"schema":{"type":"object","required":["id","nickname","password"],"properties":{"id":{"type":"string"},"nickname":{"type":["string","null"]},"password":{"type":"string","writeOnly":true}}}}}}}}}}}`
	d, err := ParseDocument([]byte(input), "profile.json")
	if err != nil {
		t.Fatal(err)
	}
	p := CreatePlan(d, PlanOptions{})
	if p.Counts[Ready] != 1 {
		t.Fatalf("read-only response should be generated: %+v", p.Counts)
	}
	files, _, err := GenerateArtifacts(p, GenerationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	src := string(files["src/test/java/engineering/qa/generated/GeneratedApiContractTest.java"])
	if strings.Contains(src, `get("password")`) || strings.Contains(src, `hasKey("password")`) {
		t.Fatal("writeOnly request-only property asserted in response")
	}
	if strings.Contains(src, `notNullValue()`) {
		t.Fatal("required nullable value must be allowed to be null; only property presence is mandated")
	}
	if !strings.Contains(src, `hasKey("nickname")`) {
		t.Fatalf("missing presence check for nullable required field: %s", src)
	}
}
