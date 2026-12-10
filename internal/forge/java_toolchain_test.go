package forge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJava21DetectionChoosesPortableJDKOverJava17(t *testing.T) {
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	t.Setenv("JAVA_HOME", filepath.Join(base, "jdk-17"))
	t.Setenv("TESTFORGE_JAVA_HOME", "")
	exe := "javac"
	if os.PathSeparator == '\\' {
		exe = "javac.exe"
	}
	for _, tc := range []struct{ name, version string }{
		{"jdk-17", "17.0.10"},
		{"QAEngineering/tools/jdk-21.0.13.1+2", "21.0.13.1"},
	} {
		home := filepath.Join(base, filepath.FromSlash(tc.name))
		if e := os.MkdirAll(filepath.Join(home, "bin"), 0755); e != nil {
			t.Fatal(e)
		}
		if os.PathSeparator == '\\' {
			t.Skip("portable fake shell javac fixture requires Unix")
		}
		if e := os.WriteFile(filepath.Join(home, "bin", exe), []byte("#!/bin/sh\necho 'javac "+tc.version+"'\n"), 0755); e != nil {
			t.Fatal(e)
		}
	}
	found, e := Java21Home()
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(found, "jdk-21.0.13.1+2") {
		t.Fatalf("should select portable Java21: %s", found)
	}
	env := WithJavaHome([]string{"Path=/old/bin", "JAVA_HOME=/jdk-17", "EXAMPLE=ok"}, found)
	foundJava, foundPath := false, false
	for _, item := range env {
		if item == "JAVA_HOME="+found {
			foundJava = true
		}
		if strings.HasPrefix(item, "PATH="+filepath.Join(found, "bin")) {
			foundPath = true
		}
	}
	if !foundJava || !foundPath {
		t.Fatalf("child environment not configured: %v", env)
	}
}

func TestRequireJava21OnlyForConfiguredProjects(t *testing.T) {
	root := t.TempDir()
	pom := filepath.Join(root, "pom.xml")
	if e := os.WriteFile(pom, []byte("<project><properties><maven.compiler.release>21</maven.compiler.release></properties></project>"), 0600); e != nil {
		t.Fatal(e)
	}
	if !RequiresJava21(root) {
		t.Fatal("Java21 Maven project not recognized")
	}
	if e := os.WriteFile(pom, []byte("<project><properties><maven.compiler.release>17</maven.compiler.release></properties></project>"), 0600); e != nil {
		t.Fatal(e)
	}
	if RequiresJava21(root) {
		t.Fatal("Java17 Maven project incorrectly forced to JDK21")
	}
}

func TestExplicitJavaHomeMisconfigurationFailsInsteadOfSilentFallback(t *testing.T) {
	root := t.TempDir()
	t.Setenv("TESTFORGE_JAVA_HOME", filepath.Join(root, "missing-java21"))
	if _, err := Java21Home(); err == nil || !strings.Contains(err.Error(), "TESTFORGE_JAVA_HOME") {
		t.Fatalf("explicit invalid JDK silently ignored: %v", err)
	}
}
