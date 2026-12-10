package forge

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type BuildResult struct {
	Phase       string   `json:"phase"`
	Project     string   `json:"project"`
	StartedAt   string   `json:"started_at"`
	CompletedAt string   `json:"completed_at"`
	DurationMS  int64    `json:"duration_ms"`
	Command     []string `json:"command"`
	ExitCode    int      `json:"exit_code"`
	Tests       int      `json:"tests"`
	Failures    int      `json:"failures"`
	Errors      int      `json:"errors"`
	Skipped     int      `json:"skipped"`
	Stdout      string   `json:"stdout"`
	Stderr      string   `json:"stderr"`
	Target      string   `json:"target,omitempty"`
}

type limitedWriter struct {
	buf       bytes.Buffer
	remaining int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	n := len(p)
	if w.remaining > 0 {
		m := n
		if m > w.remaining {
			m = w.remaining
		}
		_, _ = w.buf.Write(p[:m])
		w.remaining -= m
	}
	return n, nil
}
func redacted(s string) string {
	// Never print credentials from any supported explicit auth_env value,
	// including DB credentials. The executor does not log the environment, but
	// Maven, test frameworks or the target may echo secret values in exceptions.
	// Redact both raw and URL-encoded representations of each secret.
	secretValues := map[string]bool{}
	for _, entry := range os.Environ() {
		key, value, ok := strings.Cut(entry, "=")
		if !ok || value == "" {
			continue
		}
		upper := strings.ToUpper(key)
		secretName := strings.Contains(upper, "TOKEN") || strings.Contains(upper, "SECRET") || strings.Contains(upper, "PASSWORD") || strings.Contains(upper, "CREDENTIAL") || strings.HasSuffix(upper, "API_KEY") || strings.HasSuffix(upper, "AUTH_KEY")
		if !secretName || !(strings.HasPrefix(upper, "TESTFORGE_") || upper == "API_TOKEN" || upper == "ACCESS_TOKEN") {
			continue
		}
		secretValues[value] = true
		secretValues[url.QueryEscape(value)] = true
	}
	// Longer secrets first. Use temporary placeholders to avoid accidentally
	// editing [REDACTED] when a small secret matches part of that word.
	values := make([]string, 0, len(secretValues))
	for value := range secretValues {
		if value != "" {
			values = append(values, value)
		}
	}
	sort.Slice(values, func(i, j int) bool { return len(values[i]) > len(values[j]) })
	for _, value := range values {
		s = strings.ReplaceAll(s, value, "\x00TESTFORGE_SECRET_REDACTION\x00")
	}
	return strings.ReplaceAll(s, "\x00TESTFORGE_SECRET_REDACTION\x00", "[REDACTED]")
}

type testSuite struct {
	XMLName  xml.Name `xml:"testsuite"`
	Tests    int      `xml:"tests,attr"`
	Failures int      `xml:"failures,attr"`
	Errors   int      `xml:"errors,attr"`
	Skipped  int      `xml:"skipped,attr"`
}

type reportStamp struct {
	size     int64
	modified time.Time
}

func surefireSnapshot(project string) map[string]reportStamp {
	out := map[string]reportStamp{}
	files, _ := filepath.Glob(filepath.Join(project, "target", "surefire-reports", "TEST-*.xml"))
	for _, f := range files {
		if st, e := os.Stat(f); e == nil {
			out[f] = reportStamp{st.Size(), st.ModTime()}
		}
	}
	return out
}
func parseSurefire(project string, since time.Time, before map[string]reportStamp) (tests, failures, errorsCount, skipped int) {
	dir := filepath.Join(project, "target", "surefire-reports")
	files, _ := filepath.Glob(filepath.Join(dir, "TEST-*.xml"))
	for _, path := range files {
		info, e := os.Stat(path)
		if e != nil || info.Size() > 2<<20 || info.ModTime().Before(since.Add(-2*time.Second)) {
			continue
		}
		if old, ok := before[path]; ok && old.size == info.Size() && old.modified.Equal(info.ModTime()) {
			// Old report: Maven may exit 0 without executing any tests.
			continue
		}
		content, e := os.ReadFile(path)
		if e != nil {
			continue
		}
		var s testSuite
		if xml.Unmarshal(content, &s) == nil && s.XMLName.Local == "testsuite" {
			tests += s.Tests
			failures += s.Failures
			errorsCount += s.Errors
			skipped += s.Skipped
		}
	}
	return
}
func Maven(ctx context.Context, project, mvn, phase, target string) (BuildResult, error) {
	if phase != "build" && phase != "run" {
		return BuildResult{}, fmt.Errorf("unknown Maven phase")
	}
	root, e := filepath.Abs(project)
	if e != nil {
		return BuildResult{}, e
	}
	if st, e := os.Stat(filepath.Join(root, "pom.xml")); e != nil || !st.Mode().IsRegular() {
		return BuildResult{}, fmt.Errorf("pom.xml missing in %s", root)
	}
	exe, e := FindMaven(root, mvn)
	if e != nil {
		return BuildResult{Phase: "ERROR", Project: root, ExitCode: 1, Stderr: e.Error()}, e
	}
	args := []string{"-B", "-ntp", "-DskipTests", "test-compile"}
	if phase == "run" {
		args = []string{"-B", "-ntp", "-DfailIfNoTests=true", "test"}
	}
	childEnv := os.Environ()
	if RequiresJava21(root) {
		jdk, findErr := Java21Home()
		if findErr != nil {
			return BuildResult{Phase: "ERROR", Project: root, ExitCode: 1, Stderr: findErr.Error()}, findErr
		}
		childEnv = WithJavaHome(childEnv, jdk)
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = root
	cmd.Env = childEnv
	if phase == "run" {
		cmd.Env = append(cmd.Env, "TESTFORGE_BASE_URL="+target)
	}
	stdout := &limitedWriter{remaining: 2 << 20}
	stderr := &limitedWriter{remaining: 2 << 20}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	beforeReports := surefireSnapshot(root)
	started := time.Now().UTC()
	err := cmd.Run()
	end := time.Now().UTC()
	result := BuildResult{Phase: "ERROR", Project: root, StartedAt: started.Format(time.RFC3339), CompletedAt: end.Format(time.RFC3339), DurationMS: end.Sub(started).Milliseconds(), Command: append([]string{filepath.Base(exe)}, args...), Stdout: redacted(stdout.buf.String()), Stderr: redacted(stderr.buf.String()), Target: target}
	if err == nil {
		result.ExitCode = 0
	} else {
		result.ExitCode = 1
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			result.ExitCode = exit.ExitCode()
		}
	}
	if phase == "build" {
		if err == nil {
			result.Phase = "COMPILED"
		}
		return result, err
	}
	result.Tests, result.Failures, result.Errors, result.Skipped = parseSurefire(root, started, beforeReports)
	if err != nil {
		if result.Tests > 0 && (result.Failures > 0 || result.Errors > 0) {
			result.Phase = "EXECUTED_FAIL"
		} else {
			result.Phase = "ERROR"
		}
		return result, err
	}
	if result.Tests == 0 {
		result.Phase = "ERROR"
		return result, fmt.Errorf("Maven exited 0 but no Surefire tests were discovered")
	}
	if result.Failures != 0 || result.Errors != 0 {
		result.Phase = "EXECUTED_FAIL"
		return result, fmt.Errorf("Surefire reported failing tests")
	}
	if result.Skipped == result.Tests {
		result.Phase = "ERROR"
		return result, fmt.Errorf("all tests were skipped")
	}
	result.Phase = "EXECUTED_PASS"
	return result, nil
}

func ApproveTarget(raw string, allowedOrigins []string) error {
	u, e := url.Parse(raw)
	if e != nil {
		return e
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("only HTTP(S) targets supported")
	}
	if u.User != nil || u.Hostname() == "" || u.RawQuery != "" || u.Fragment != "" || u.Path != "" && u.Path != "/" {
		return fmt.Errorf("target must be an origin with no credentials, path, query or fragment")
	}
	if u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1" {
		return nil
	}
	// Deliberately do not auto-resolve public or private DNS hostnames.
	if ip := net.ParseIP(u.Hostname()); ip != nil && ip.IsLoopback() {
		return nil
	}
	for _, s := range allowedOrigins {
		if s == raw {
			return nil
		}
	}
	return fmt.Errorf("target %q is not loopback and not explicitly allowlisted", raw)
}
func SaveRunResult(path string, v BuildResult) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, JSON(v), 0600)
}
