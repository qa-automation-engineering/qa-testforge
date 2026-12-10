package forge

import (
	"net/url"
	"strings"
	"testing"
)

func TestRedactSensitiveRuntimeValuesInEvidence(t *testing.T) {
	t.Setenv("TESTFORGE_API_TOKEN", "example-bearer-secret-21")
	t.Setenv("TESTFORGE_DB_PASSWORD", "example-db-pass:123")
	t.Setenv("TESTFORGE_CUSTOM_AUTH_KEY", "custom-auth-key-1234")
	t.Setenv("TESTFORGE_UNRELATED_CONFIG", "non-secret-keep")
	before := "Maven failed: bearer example-bearer-secret-21 and password example-db-pass:123 and " + url.QueryEscape("example-db-pass:123") + " custom-auth-key-1234 non-secret-keep"
	after := redacted(before)
	for _, secret := range []string{"example-bearer-secret-21", "example-db-pass:123", url.QueryEscape("example-db-pass:123"), "custom-auth-key-1234"} {
		if strings.Contains(after, secret) {
			t.Fatalf("secret leaked in evidence: %q", after)
		}
	}
	if !strings.Contains(after, "non-secret-keep") || !strings.Contains(after, "[REDACTED]") {
		t.Fatalf("missing expected retained text/redaction: %q", after)
	}
}
