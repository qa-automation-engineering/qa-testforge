package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/qa-automation-engineering/qa-testforge/internal/forge"
)

func testApprovedProject(t *testing.T, name string) string {
	t.Helper()
	j, e := forge.ReadJourney(filepath.Join("..", "..", "fixtures", "journeys", name))
	if e != nil {
		t.Fatal(e)
	}
	files, _, e := forge.GenerateJourneyArtifacts(j, forge.GenerationOptions{Framework: "junit5"})
	if e != nil {
		t.Fatal(e)
	}
	root := filepath.Join(t.TempDir(), "project")
	if e := forge.StageFiles(root, files); e != nil {
		t.Fatal(e)
	}
	return root
}

func TestJourneyRequiresExplicitMutationConsentBeforeMaven(t *testing.T) {
	project := testApprovedProject(t, "banking-transfer-approved.json")
	if got := run([]string{"run", "--project", project, "--target", "http://127.0.0.1:49123", "--confirm"}); got != 3 {
		t.Fatalf("mutating journey must be blocked before spawning Maven; code=%d", got)
	}
	if _, err := os.Stat(filepath.Join(project, "target")); !os.IsNotExist(err) {
		t.Fatalf("Maven ran despite missing approval: %v", err)
	}
}

func TestJourneyRequiresDistinctDBWriteConsentBeforeMaven(t *testing.T) {
	project := testApprovedProject(t, "postgres-seed-reconcile-approved.json")
	if got := run([]string{"run", "--project", project, "--target", "http://127.0.0.1:49123", "--confirm", "--approve-mutations"}); got != 3 {
		t.Fatalf("DB-write journey must require independent consent; code=%d", got)
	}
	if _, err := os.Stat(filepath.Join(project, "target")); !os.IsNotExist(err) {
		t.Fatalf("Maven ran despite absent DB consent: %v", err)
	}
}

func TestJourneyRequiresExplicitGeneralRunConsent(t *testing.T) {
	project := testApprovedProject(t, "banking-transfer-approved.json")
	if got := run([]string{"run", "--project", project, "--target", "http://127.0.0.1:49123"}); got != 3 {
		t.Fatalf("run must require --confirm; code=%d", got)
	}
}
