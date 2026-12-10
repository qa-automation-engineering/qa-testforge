package forge

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// FindMaven respects an explicit Maven path, then PATH, then a small set of
// documented local installations. It never searches arbitrary user files or
// silently downloads tools. A project wrapper is an explicit, trusted part of
// that project; calling it executes project-controlled code.
func FindMaven(project, requested string) (string, error) {
	if requested != "" {
		path, err := exec.LookPath(requested)
		if err != nil {
			return "", fmt.Errorf("specified Maven executable unavailable: %w", err)
		}
		return path, nil
	}
	if p, err := exec.LookPath("mvn"); err == nil {
		return p, nil
	}
	candidates := []string{}
	ext := ""
	if os.PathSeparator == '\\' {
		ext = ".cmd"
	}
	if home := os.Getenv("MAVEN_HOME"); home != "" {
		candidates = append(candidates, filepath.Join(home, "bin", "mvn"+ext))
	}
	if base := os.Getenv("LOCALAPPDATA"); base != "" {
		dirs, e := filepath.Glob(filepath.Join(base, "QAEngineering", "tools", "apache-maven-*", "bin", "mvn.cmd"))
		if e == nil {
			sort.Slice(dirs, func(i, j int) bool { return mavenVersionKey(dirs[i]) > mavenVersionKey(dirs[j]) })
			candidates = append(candidates, dirs...)
		}
		dirs, e = filepath.Glob(filepath.Join(base, "RDC-Tools", "apache-maven-*", "bin", "mvn.cmd"))
		if e == nil {
			sort.Slice(dirs, func(i, j int) bool { return mavenVersionKey(dirs[i]) > mavenVersionKey(dirs[j]) })
			candidates = append(candidates, dirs...)
		}
	}
	if home := os.Getenv("HOME"); home != "" && ext == "" {
		candidates = append(candidates, filepath.Join(home, ".sdkman", "candidates", "maven", "current", "bin", "mvn"))
	}
	for _, candidate := range candidates {
		st, e := os.Stat(candidate)
		if e == nil && st.Mode().IsRegular() {
			// LookPath verifies executable permissions on Unix; Windows .cmd
			// is executed by Go's platform-specific process launcher.
			if p, e := exec.LookPath(candidate); e == nil {
				return p, nil
			}
		}
	}
	wrapper := "mvnw"
	if ext != "" {
		wrapper = "mvnw.cmd"
	}
	wrapperPath := filepath.Join(project, wrapper)
	if st, e := os.Stat(wrapperPath); e == nil && st.Mode().IsRegular() {
		if p, e := exec.LookPath(wrapperPath); e == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("Maven not found in PATH or known local tools; use --mvn with an installed executable")
}

// Sort portable Maven versions numerically, not lexicographically (3.9.16 > 3.9.9).
func mavenVersionKey(path string) string {
	parts := strings.Split(filepath.ToSlash(path), "/")
	for _, part := range parts {
		if strings.HasPrefix(part, "apache-maven-") {
			var major, minor, patch int
			_, _ = fmt.Sscanf(strings.TrimPrefix(part, "apache-maven-"), "%d.%d.%d", &major, &minor, &patch)
			return fmt.Sprintf("%06d.%06d.%06d", major, minor, patch)
		}
	}
	return ""
}
