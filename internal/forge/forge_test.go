package forge

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join("..", "..", "fixtures", name))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func testPlan(t *testing.T) Plan {
	t.Helper()
	d, e := ParseDocument(fixture(t, "openapi-3.1.yaml"), "fixture.yaml")
	if e != nil {
		t.Fatal(e)
	}
	return CreatePlan(d, PlanOptions{Values: map[string]string{"path.accountId": "test-001"}})
}
func TestOpenAPI31Plan(t *testing.T) {
	p := testPlan(t)
	if len(p.Cases) != 4 {
		t.Fatalf("want four cases, got %d", len(p.Cases))
	}
	if p.Counts[Ready] != 2 || p.Counts[Unsupported] != 1 || p.Counts[Unsafe] != 1 {
		t.Errorf("wrong statuses: %+v", p.Counts)
	}
	for _, c := range p.Cases {
		if c.Method == "POST" && c.Status == Ready {
			t.Fatal("mutating operation silently ready")
		}
		if c.Method == "GET" && c.Path == "/accounts/{accountId}" {
			if c.Values["path.accountId"] != "test-001" || len(c.ResponseRequired) != 2 {
				t.Errorf("lost parameter or schema: %+v", c)
			}
		}
	}
}
func TestOpenAPI31ExampleDoesNotProveFixture(t *testing.T) {
	d, e := ParseDocument(fixture(t, "openapi-3.1.yaml"), "fixture.yaml")
	if e != nil {
		t.Fatal(e)
	}
	p := CreatePlan(d, PlanOptions{})
	if p.Counts[NeedData] != 1 || p.Counts[Ready] != 1 {
		t.Fatalf("an OpenAPI path example must not be used as approved fixture: %+v", p.Counts)
	}
	for _, c := range p.Cases {
		if c.Path == "/accounts/{accountId}" && c.Status != NeedData {
			t.Fatal("path example was implicitly approved", c)
		}
	}
}
func TestOpenAPI30MissingData(t *testing.T) {
	d, e := ParseDocument(fixture(t, "openapi-3.0.json"), "test.json")
	if e != nil {
		t.Fatal(e)
	}
	p := CreatePlan(d, PlanOptions{})
	if p.Counts[NeedData] != 1 || p.Counts[Ready] != 1 {
		t.Fatal(p.Counts)
	}
	p = CreatePlan(d, PlanOptions{Values: map[string]string{"path.accountId": "test-001"}})
	if p.Counts[Ready] != 2 {
		t.Fatalf("supplied parameter not used: %v", p.Counts)
	}
}
func TestUnknownOracleNotReady(t *testing.T) {
	d, e := ParseDocument(fixture(t, "postman-2.1.json"), "postman.json")
	if e != nil {
		t.Fatal(e)
	}
	p := CreatePlan(d, PlanOptions{})
	if p.Counts[NeedOracle] != 1 || p.Counts[Unsupported] != 1 {
		t.Fatal(p.Counts)
	}
	c := p.Cases[0]
	p = CreatePlan(d, PlanOptions{Approvals: map[string]Approval{c.ID: {Status: 200, ApprovedBy: "QA lead", Explanation: "approved requirement"}}})
	if p.Counts[Ready] != 1 {
		t.Fatalf("approved oracle not ready: %v", p.Counts)
	}
	if p.Cases[0].OracleSource != "USER_APPROVED" {
		t.Fatal("missing provenance")
	}
	p = CreatePlan(d, PlanOptions{Approvals: map[string]Approval{c.ID: {Status: 200, ApprovedBy: "", Explanation: ""}}})
	if p.Counts[Ready] != 0 {
		t.Fatal("unapproved oracle treated as approved")
	}
}
func TestVersionAndRefBlocked(t *testing.T) {
	_, e := ParseDocument(fixture(t, "openapi-3.2.json"), "bad.json")
	if e == nil || !strings.Contains(e.Error(), "UNSUPPORTED_VERSION") {
		t.Fatal(e)
	}
	_, e = ParseDocument(fixture(t, "negative-yaml-anchor.yaml"), "bad.yaml")
	if e == nil {
		t.Fatal("anchor accepted")
	}
	d, e := ParseDocument(fixture(t, "negative-external-ref.json"), "ref.json")
	if e != nil {
		t.Fatal(e)
	}
	if len(d.Diagnostics) == 0 || d.Operations[0].UnsupportedFeatures == nil {
		t.Fatal("external reference not diagnosed")
	}
	p := CreatePlan(d, PlanOptions{})
	if p.Counts[Unsupported] != 1 {
		t.Fatal(p.Counts)
	}
}
func TestMalformedAndDuplicateYAML(t *testing.T) {
	cases := []string{"openapi: 3.1.0\nopenapi: 3.1.0\n", "openapi: 3.1.0\nfoo: *alias\n", "openapi: 3.1.0\nfoo:\n\tbar: unsafe\n"}
	for _, c := range cases {
		_, e := ParseDocument([]byte(c), "bad.yaml")
		if e == nil {
			t.Errorf("invalid YAML accepted: %s", c)
		}
	}
}
func TestGenerateReproducible(t *testing.T) {
	p := testPlan(t)
	for _, fw := range []string{"junit5", "testng"} {
		a, m, e := GenerateArtifacts(p, GenerationOptions{Framework: fw})
		if e != nil {
			t.Fatal(e)
		}
		b, _, e := GenerateArtifacts(p, GenerationOptions{Framework: fw})
		if e != nil {
			t.Fatal(e)
		}
		if len(m.GeneratedCases) != 2 {
			t.Fatalf("generated unready case: %+v", m.GeneratedCases)
		}
		if len(a) != len(b) {
			t.Fatal("generation not reproducible")
		}
		for path, contents := range a {
			if !bytes.Equal(contents, b[path]) {
				t.Errorf("non-deterministic %s", path)
			}
		}
		if strings.Contains(string(a["src/test/java/engineering/qa/generated/GeneratedApiContractTest.java"]), "/transfers") {
			t.Fatal("unsafe POST generated")
		}
		dir := filepath.Join(t.TempDir(), "out")
		if e = StageFiles(dir, a); e != nil {
			t.Fatal(e)
		}
		if _, e = VerifyManifest(dir); e != nil {
			t.Fatal(e)
		}
		if e = StageFiles(dir, a); e == nil {
			t.Fatal("existing output silently overwritten")
		}
		a["pom.xml"] = []byte("tampered")
		if _, e = VerifyManifest(dir); e != nil {
			t.Fatalf("stage modified after original generation: %v", e)
		}
	}
}
func TestManifestTamperDetection(t *testing.T) {
	p := testPlan(t)
	files, _, e := GenerateArtifacts(p, GenerationOptions{})
	if e != nil {
		t.Fatal(e)
	}
	stage := filepath.Join(t.TempDir(), "stage")
	if e = StageFiles(stage, files); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(stage, "pom.xml"), []byte("not trusted"), 0644); e != nil {
		t.Fatal(e)
	}
	if _, e = VerifyManifest(stage); e == nil {
		t.Fatal("tampering went unnoticed")
	}
}
func TestSafeApplyAndManualEdits(t *testing.T) {
	p := testPlan(t)
	files, _, e := GenerateArtifacts(p, GenerationOptions{ExistingProject: true})
	if e != nil {
		t.Fatal(e)
	}
	stage := filepath.Join(t.TempDir(), "stage")
	if e = StageFiles(stage, files); e != nil {
		t.Fatal(e)
	}
	target := t.TempDir()
	if e = os.WriteFile(filepath.Join(target, "pom.xml"), []byte("<project>user-owned</project>"), 0644); e != nil {
		t.Fatal(e)
	}
	changes, e := Diff(stage, target)
	if e != nil {
		t.Fatal(e)
	}
	if len(changes) != 1 || changes[0].Status != "NEW" {
		t.Fatal(changes)
	}
	_, e = Apply(stage, target)
	if e != nil {
		t.Fatal(e)
	}
	changes, e = Diff(stage, target)
	if e != nil {
		t.Fatal(e)
	}
	if changes[0].Status != "UNCHANGED" {
		t.Fatal(changes)
	}
	path := filepath.Join(target, filepath.FromSlash(changes[0].Path))
	if e = os.WriteFile(path, []byte("// hand edited"), 0644); e != nil {
		t.Fatal(e)
	}
	changes, e = Diff(stage, target)
	if e != nil {
		t.Fatal(e)
	}
	if changes[0].Status != "CONFLICT" {
		t.Fatal(changes)
	}
	_, e = Apply(stage, target)
	if e == nil {
		t.Fatal("hand-written content replaced")
	}
	b, _ := os.ReadFile(path)
	if string(b) != "// hand edited" {
		t.Fatal("edited file modified")
	}
	pom, _ := os.ReadFile(filepath.Join(target, "pom.xml"))
	if string(pom) != "<project>user-owned</project>" {
		t.Fatal("POM modified")
	}
}
func TestZipAndReport(t *testing.T) {
	p := testPlan(t)
	f, _, e := GenerateArtifacts(p, GenerationOptions{})
	if e != nil {
		t.Fatal(e)
	}
	b, e := ZipFiles(f)
	if e != nil {
		t.Fatal(e)
	}
	r, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil {
		t.Fatal(e)
	}
	if len(r.File) != len(f) {
		t.Fatal("lost files in zip")
	}
	var manifest Manifest
	if e = json.Unmarshal(f["manifest.json"], &manifest); e != nil || len(manifest.Files) != len(f)-1 {
		t.Fatal("bad manifest", e)
	}
	for _, key := range []string{"COMPILED", "EXECUTED_PASS"} {
		if strings.Contains(string(f["report.html"]), "Phase: <strong>"+key) {
			t.Fatal("fake build/run result")
		}
	}
}
func TestUnsafeTargetBlocked(t *testing.T) {
	for _, target := range []string{"http://8.8.8.8", "http://example.com", "file:///etc/passwd", "http://127.0.0.1:8000@evil.com", "http://127.0.0.1:7777/transfer", "http://127.0.0.1:1234?token=hello"} {
		if e := ApproveTarget(target, nil); e == nil {
			t.Errorf("unsafe target approved: %s", target)
		}
	}
	for _, target := range []string{"http://127.0.0.1:18080", "http://localhost:9000", "http://[::1]:8080"} {
		if e := ApproveTarget(target, nil); e != nil {
			t.Error(e)
		}
	}
}
func TestPackageNames(t *testing.T) {
	for _, s := range []string{"../tmp", "a/b", "a..b", "-a", "a;b"} {
		if _, e := NormalizePackage(s); e == nil {
			t.Error("invalid package accepted", s)
		}
	}
}
func TestReportEscapesUntrustedText(t *testing.T) {
	p := testPlan(t)
	p.Document.SourceName = "<script>alert(1)</script>"
	h := ReportHTML(p, Manifest{Phase: "PLANNED"})
	if strings.Contains(h, "<script>alert(1)</script>") {
		t.Fatal("XSS in report")
	}
}
func TestJavaSourceNoExternalSecrets(t *testing.T) {
	p := testPlan(t)
	files, _, e := GenerateArtifacts(p, GenerationOptions{Framework: "junit5"})
	if e != nil {
		t.Fatal(e)
	}
	s := string(files["src/test/java/engineering/qa/generated/GeneratedApiContractTest.java"])
	if !strings.Contains(s, "TESTFORGE_BASE_URL") || strings.Contains(s, "https://example.org") {
		t.Fatal("unsafe origin")
	}
	if !strings.Contains(s, "getMap(\"$\")") {
		t.Fatal("required schema not checked")
	}
}
