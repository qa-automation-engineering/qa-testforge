package forge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPortableMavenDiscoveryAndVersionOrdering(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", filepath.Join(root, "empty-bin"))
	t.Setenv("MAVEN_HOME", "")
	t.Setenv("LOCALAPPDATA", root)
	for _, version := range []string{"3.9.9", "3.9.16"} {
		path := filepath.Join(root, "QAEngineering", "tools", "apache-maven-"+version, "bin", "mvn.cmd")
		if e := os.MkdirAll(filepath.Dir(path), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(path, []byte("#!/bin/sh\necho mvn\n"), 0755); e != nil {
			t.Fatal(e)
		}
	}
	found, err := FindMaven(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(found, "3.9.16") {
		t.Fatalf("found %s; expected newest semantic version", found)
	}
}

func TestMavenDiscoveryExplicitMissingNoFallback(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", filepath.Join(root, "empty-bin"))
	t.Setenv("MAVEN_HOME", "")
	t.Setenv("LOCALAPPDATA", filepath.Join(root, "nothing"))
	if _, err := FindMaven(root, filepath.Join(root, "missing-mvn")); err == nil {
		t.Fatal("explicitly requested missing Maven silently substituted")
	}
	if _, err := FindMaven(root, ""); err == nil {
		t.Fatal("missing Maven should return useful error")
	}
}
