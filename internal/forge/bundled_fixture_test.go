package forge

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// A portable distribution must not ship a stale plan that the current core rejects.
// This also catches accidental changes to heuristic-review suggestions in saved fixtures.
func TestBundledDemoPlansMatchCurrentSchema(t *testing.T) {
	root := filepath.Join("..", "..", "fixtures")
	first, err := os.ReadFile(filepath.Join(root, "demo-plan.json"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(filepath.Join(root, "demo-plan2.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("duplicated demo plans are inconsistent")
	}
	var plan Plan
	if err := json.Unmarshal(first, &plan); err != nil {
		t.Fatal(err)
	}
	if err := plan.Check(); err != nil {
		t.Fatalf("bundled plan is not usable: %v", err)
	}
	if len(plan.Suggestions) == 0 {
		t.Fatal("bundled plan omits review-only suggestions")
	}
	files, manifest, err := GenerateArtifacts(plan, GenerationOptions{Framework: "junit5"})
	if err != nil {
		t.Fatalf("bundled plan fails Java export: %v", err)
	}
	if len(manifest.GeneratedCases) != 2 || len(files["src/test/java/engineering/qa/generated/GeneratedApiContractTest.java"]) == 0 {
		t.Fatalf("unexpected compiled fixture case count or missing Java output: %d", len(manifest.GeneratedCases))
	}
}
