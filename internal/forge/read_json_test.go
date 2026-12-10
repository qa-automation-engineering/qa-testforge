package forge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUntrustedPersistedPlanRejectsDuplicateJSONKeys(t *testing.T) {
	p := filepath.Join(t.TempDir(), "plan.json")
	if e := os.WriteFile(p, []byte(`{"schema_version":"0.2","schema_version":"0.0","cases":[]}`), 0600); e != nil {
		t.Fatal(e)
	}
	var plan Plan
	if e := ReadJSONFile(p, &plan); e == nil || !strings.Contains(e.Error(), "duplicate") {
		t.Fatalf("duplicate keys accepted in stored plan: %v", e)
	}
}

func TestUntrustedPersistedPlanSizeLimit(t *testing.T) {
	p := filepath.Join(t.TempDir(), "large.json")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	if e = f.Truncate((16 << 20) + 1); e != nil {
		t.Fatal(e)
	}
	_ = f.Close()
	var plan Plan
	if e := ReadJSONFile(p, &plan); e == nil || !strings.Contains(e.Error(), "16 MiB") {
		t.Fatalf("huge stored plan accepted: %v", e)
	}
}
