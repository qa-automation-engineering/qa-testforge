package forge

import (
	"strings"
	"testing"
)

func TestPostmanCollectionInheritedAuthorizationBlocksReady(t *testing.T) {
	raw := `{"info":{"schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},"auth":{"type":"bearer","bearer":[{"key":"token","value":"SENSITIVE_TEST_TOKEN"}]},"item":[{"name":"list","request":{"method":"GET","url":"/accounts"}}]}`
	d, e := ParseDocument([]byte(raw), "inherited-postman.json")
	if e != nil {
		t.Fatal(e)
	}
	c := CreatePlan(d, PlanOptions{Approvals: map[string]Approval{ShortID("GET /accounts list"): {Status: 200, ApprovedBy: "QA", Explanation: "test status"}}})
	if c.Counts[Ready] != 0 {
		t.Fatalf("root bearer auth was silently ignored: %v", c.Counts)
	}
	for _, op := range d.Operations {
		if !op.NeedsAuth {
			t.Fatal("inherited auth not tracked")
		}
	}
}

func TestPostmanFolderInheritedScriptsBlocksReady(t *testing.T) {
	raw := `{"info":{"schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},"item":[{"name":"team","event":[{"listen":"prerequest","script":{"exec":["pm.environment.set('foo','bar')"]}}],"item":[{"name":"accounts","request":{"method":"GET","url":"/accounts"}}]}]}`
	d, e := ParseDocument([]byte(raw), "folder-scripts.json")
	if e != nil {
		t.Fatal(e)
	}
	p := CreatePlan(d, PlanOptions{Approvals: map[string]Approval{ShortID("GET /accounts team/accounts"): {Status: 200, ApprovedBy: "QA", Explanation: "expected"}}})
	if p.Counts[Ready] != 0 {
		t.Fatalf("inherited scripts ignored: %+v", p.Counts)
	}
	if !d.Operations[0].Scripts {
		t.Fatalf("folder scripts not inherited: %+v", d.Operations[0])
	}
}

func TestPostmanExplicitNoAuthOverridesInherited(t *testing.T) {
	raw := `{"info":{"schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},"auth":{"type":"bearer","bearer":[{"key":"token","value":"SENSITIVE_TEST_TOKEN"}]},"item":[{"name":"health","request":{"method":"GET","url":"/health","auth":{"type":"noauth"}}}]}`
	d, e := ParseDocument([]byte(raw), "noauth-postman.json")
	if e != nil {
		t.Fatal(e)
	}
	if d.Operations[0].NeedsAuth {
		t.Fatal("noauth override not honored")
	}
	p := CreatePlan(d, PlanOptions{Approvals: map[string]Approval{ShortID("GET /health health"): {Status: 200, ApprovedBy: "QA", Explanation: "expected"}}})
	if p.Counts[Ready] != 1 {
		t.Fatalf("noauth override not ready %v", p.Counts)
	}
}

func TestPostmanCollectionScriptBlocksReady(t *testing.T) {
	raw := `{"info":{"schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},"event":[{"listen":"test","script":{"exec":["pm.test('x', function(){})"]}}],"item":[{"name":"health","request":{"method":"GET","url":"/health"}}]}`
	d, e := ParseDocument([]byte(raw), "collection-script.json")
	if e != nil {
		t.Fatal(e)
	}
	if !d.Operations[0].Scripts || !strings.Contains(strings.Join(d.Operations[0].UnsupportedFeatures, " "), "scripts") {
		t.Fatalf("collection script not diagnosed: %+v", d.Operations[0])
	}
}

func TestPostmanBodyDuplicateJSONKeysNotSilentlyAccepted(t *testing.T) {
	raw := `{"info":{"schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},"item":[{"name":"body","request":{"method":"POST","url":"/transfer","body":{"mode":"raw","raw":"{\"amount\":1,\"amount\":2}"}}}]}`
	d, e := ParseDocument([]byte(raw), "postman-raw.json")
	if e != nil {
		t.Fatal(e)
	}
	if len(d.Operations) != 1 || len(d.Operations[0].UnsupportedFeatures) == 0 {
		t.Fatal("ambiguous raw body accepted without diagnostic")
	}
	if d.Operations[0].BodyExample != nil {
		t.Fatal("ambiguous duplicate-key JSON body became a ready example")
	}
}
