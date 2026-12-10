package forge

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func twoFileStage(t *testing.T) (string, []string) {
	t.Helper()
	plan := testPlan(t)
	files, man, e := GenerateArtifacts(plan, GenerationOptions{ExistingProject: true})
	if e != nil {
		t.Fatal(e)
	}
	original := "src/test/java/engineering/qa/generated/GeneratedApiContractTest.java"
	second := "src/test/java/engineering/qa/generated/SecondContractTest.java"
	files[second] = []byte("package engineering.qa.generated; class SecondContractTest {}\n")
	man.Files = append(man.Files, ManagedFile{Path: second, SHA256: Hash(files[second]), Bytes: len(files[second])})
	files["manifest.json"] = JSON(man)
	stage := filepath.Join(t.TempDir(), "stage")
	if e = StageFiles(stage, files); e != nil {
		t.Fatal(e)
	}
	return stage, []string{original, second}
}

func isolatedMavenProject(t *testing.T) string {
	t.Helper()
	project := filepath.Join(t.TempDir(), "original project")
	if e := os.MkdirAll(project, 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(project, "pom.xml"), []byte("<project>keep me unchanged</project>\n"), 0644); e != nil {
		t.Fatal(e)
	}
	return project
}

func TestAcceptanceA22RollbackAfterFirstFileWritten(t *testing.T) {
	stage, names := twoFileStage(t)
	project := isolatedMavenProject(t)
	other := filepath.Join(project, "existing-file.txt")
	if e := os.WriteFile(other, []byte("original hand edit\n"), 0644); e != nil {
		t.Fatal(e)
	}
	calls := 0
	_, err := applyWithHook(stage, project, func(path string) error {
		calls++
		if calls == 1 {
			return errors.New("synthetic power loss after first write")
		}
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "synthetic power loss") {
		t.Fatalf("expected injected failure: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected single injected failure after write, got %d", calls)
	}
	for _, rel := range names {
		if _, e := os.Lstat(filepath.Join(project, filepath.FromSlash(rel))); !os.IsNotExist(e) {
			t.Fatalf("rolled back Java file still exists: %s (%v)", rel, e)
		}
	}
	if _, e := os.Lstat(filepath.Join(project, "src")); !os.IsNotExist(e) {
		t.Fatalf("created dirs not rolled back: %v", e)
	}
	if data, e := os.ReadFile(other); e != nil || string(data) != "original hand edit\n" {
		t.Fatalf("hand edit altered: %q, %v", data, e)
	}
	if data, e := os.ReadFile(filepath.Join(project, "pom.xml")); e != nil || string(data) != "<project>keep me unchanged</project>\n" {
		t.Fatalf("pom altered: %q, %v", data, e)
	}
	// Normal retry after a transient fault must work and be byte-exact.
	if _, err := Apply(stage, project); err != nil {
		t.Fatal(err)
	}
	if changes, err := Diff(stage, project); err != nil {
		t.Fatal(err)
	} else {
		for _, change := range changes {
			if change.Status != "UNCHANGED" {
				t.Fatal(change)
			}
		}
	}
}

func TestAcceptanceA22ConcurrentFileConflictDoesNotDestroyManualWork(t *testing.T) {
	stage, names := twoFileStage(t)
	project := isolatedMavenProject(t)
	createdSecond := filepath.Join(project, filepath.FromSlash(names[1]))
	_, err := applyWithHook(stage, project, func(_ string) error {
		if e := os.WriteFile(createdSecond, []byte("manual work created concurrently"), 0644); e != nil {
			t.Fatal(e)
		}
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "file exists") {
		t.Fatalf("expected exclusive-create conflict: %v", err)
	}
	if data, e := os.ReadFile(createdSecond); e != nil || string(data) != "manual work created concurrently" {
		t.Fatalf("concurrent manual file lost: %q %v", data, e)
	}
	if _, e := os.Lstat(filepath.Join(project, filepath.FromSlash(names[0]))); !os.IsNotExist(e) {
		t.Fatalf("first file not rolled back: %v", e)
	}
}

func TestAcceptanceA22RejectSymlinkParentBeforeWrite(t *testing.T) {
	stage, _ := twoFileStage(t)
	project := isolatedMavenProject(t)
	external := t.TempDir()
	if e := os.Symlink(external, filepath.Join(project, "src")); e != nil {
		t.Skipf("symlink creation unavailable: %v", e)
	}
	if _, e := Apply(stage, project); e == nil {
		t.Fatal("untrusted symlink project ancestor accepted")
	}
	if entries, e := os.ReadDir(external); e != nil || len(entries) != 0 {
		t.Fatalf("wrote outside project: %v %v", entries, e)
	}
}
