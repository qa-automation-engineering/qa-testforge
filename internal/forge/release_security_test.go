package forge

import (
	"strings"
	"testing"
)

// A server controlled by a test environment may return a redirect to a third
// party. Approved origins only authorize requests to that origin; generated
// tests must not follow redirects to a new host automatically.
func TestReleaseGeneratedTestsDoNotFollowRedirects(t *testing.T) {
	plan := testPlan(t)
	files, _, err := GenerateArtifacts(plan, GenerationOptions{Framework: "junit5"})
	if err != nil {
		t.Fatal(err)
	}
	code := string(files["src/test/java/engineering/qa/generated/GeneratedApiContractTest.java"])
	if !strings.Contains(code, `.redirects().follow(false)`) {
		t.Fatal("generated contract tests may automatically follow a redirect outside approved origin")
	}
	j := demoJourney()
	journeyFiles, _, err := GenerateJourneyArtifacts(j, GenerationOptions{Framework: "junit5"})
	if err != nil {
		t.Fatal(err)
	}
	code = string(journeyFiles["src/test/java/engineering/qa/generated/GeneratedBusinessJourneyTest.java"])
	if !strings.Contains(code, `.redirects().follow(false)`) {
		t.Fatal("generated business journey may automatically follow a redirect outside approved origin")
	}
}
