package forge

import (
	"strings"
	"testing"
)

func TestPostmanSafeHeadersPreservedInApprovedTest(t *testing.T) {
	source := `{"info":{"schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},"item":[{"name":"list","request":{"method":"GET","url":"http://api.test/orders","header":[{"key":"X-Tenant-ID","value":"sandbox"},{"key":"Accept","value":"application/json"}]},"response":[{"code":200}]}]}`
	d, e := ParseDocument([]byte(source), "postman-headers.json")
	if e != nil {
		t.Fatal(e)
	}
	if len(d.Operations) != 1 || len(d.Operations[0].Parameters) != 2 {
		t.Fatalf("normal headers silently dropped: %+v", d.Operations)
	}
	p := CreatePlan(d, PlanOptions{Approvals: map[string]Approval{ShortID("GET /orders list"): {Status: 200, ApprovedBy: "qa", Explanation: "recorded HTTP 200 contract was manually reviewed"}}})
	if p.Counts[Ready] != 1 {
		t.Fatalf("approved test not ready: %+v", p)
	}
	files, _, e := GenerateArtifacts(p, GenerationOptions{})
	if e != nil {
		t.Fatal(e)
	}
	java := string(files["src/test/java/engineering/qa/generated/GeneratedApiContractTest.java"])
	if !strings.Contains(java, `spec.header("X-Tenant-ID", "sandbox")`) || !strings.Contains(java, `spec.header("Accept", "application/json")`) {
		t.Fatalf("safe headers not emitted: %s", java)
	}
}

func TestPostmanUnknownVariablesAndSecretHeadersCannotBecomeReady(t *testing.T) {
	for _, additional := range []string{
		`"header":[{"key":"X-Auth","value":"my-secret"}]`,
		`"header":[{"key":"Host","value":"bad.example"}]`,
		`"header":[{"key":"X-Tenant","value":"{{tenant}}"}]`,
		`"body":{"mode":"raw","raw":"{\"account\":\"{{account}}\"}"}`,
	} {
		source := `{"info":{"schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},"item":[{"name":"list","request":{"method":"GET","url":"/list",` + additional + `},"response":[{"code":200}]}]}`
		d, e := ParseDocument([]byte(source), "variables.json")
		if e != nil {
			t.Fatal(e)
		}
		p := CreatePlan(d, PlanOptions{Approvals: map[string]Approval{ShortID("GET /list list"): {Status: 200, ApprovedBy: "qa", Explanation: "approved"}}})
		if p.Counts[Ready] != 0 {
			t.Fatalf("unsafe or unresolved Postman value became READY: %s %+v", additional, p.Counts)
		}
	}
}
