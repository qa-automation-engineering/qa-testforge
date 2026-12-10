package forge

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Change struct {
	Path            string `json:"path"`
	Status          string `json:"status"`
	ExistingSHA256  string `json:"existing_sha256,omitempty"`
	GeneratedSHA256 string `json:"generated_sha256"`
}

func VerifyManifest(stage string) (Manifest, error) {
	var man Manifest
	if err := ReadJSONFile(filepath.Join(stage, "manifest.json"), &man); err != nil {
		return man, err
	}
	if man.SchemaVersion != SchemaVersion || man.Product != "QA TestForge" || man.Phase != "GENERATED" {
		return man, fmt.Errorf("invalid generated manifest metadata")
	}
	if len(man.Files) == 0 {
		return man, fmt.Errorf("empty generated file manifest")
	}
	seen := map[string]bool{}
	for _, f := range man.Files {
		if !ValidRelPath(f.Path) {
			return man, fmt.Errorf("manifest unsafe path: %q", f.Path)
		}
		if seen[f.Path] {
			return man, fmt.Errorf("duplicate generated file entry: %s", f.Path)
		}
		seen[f.Path] = true
		cur := stage
		if st, e := os.Lstat(cur); e != nil || st.Mode()&os.ModeSymlink != 0 || !st.IsDir() {
			return man, fmt.Errorf("symlink or inaccessible staging root")
		}
		for _, part := range strings.Split(f.Path, "/") {
			cur = filepath.Join(cur, part)
			st, e := os.Lstat(cur)
			if e != nil {
				return man, e
			}
			if st.Mode()&os.ModeSymlink != 0 {
				return man, fmt.Errorf("staging symlink traversal blocked: %s", f.Path)
			}
		}
		path := filepath.Join(stage, filepath.FromSlash(f.Path))
		st, e := os.Lstat(path)
		if e != nil {
			return man, e
		}
		if !st.Mode().IsRegular() {
			return man, fmt.Errorf("manifest file is not regular: %s", f.Path)
		}
		if st.Size() > 4<<20 {
			return man, fmt.Errorf("manifest file unexpectedly large")
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return man, e
		}
		if len(b) != f.Bytes || Hash(b) != f.SHA256 {
			return man, fmt.Errorf("staged file modified: %s", f.Path)
		}
	}
	return man, nil
}

func allowedIntegrationPath(rel string) bool {
	return strings.HasPrefix(rel, "src/test/java/") && strings.HasSuffix(rel, ".java") && ValidRelPath(rel)
}
func safeDestinationPath(project, rel string) (string, error) {
	if !allowedIntegrationPath(rel) {
		return "", fmt.Errorf("not a supported integration path: %s", rel)
	}
	root, err := filepath.Abs(project)
	if err != nil {
		return "", err
	}
	if st, e := os.Lstat(root); e != nil || !st.IsDir() {
		return "", fmt.Errorf("target project directory unavailable")
	}
	if st, e := os.Lstat(filepath.Join(root, "pom.xml")); e != nil || !st.Mode().IsRegular() {
		return "", fmt.Errorf("target is not a Maven project (pom.xml missing)")
	}
	parts := strings.Split(rel, "/")
	cur := root
	for _, p := range parts[:len(parts)-1] {
		cur = filepath.Join(cur, p)
		if st, e := os.Lstat(cur); e == nil {
			if st.Mode()&os.ModeSymlink != 0 {
				return "", fmt.Errorf("symlink traversal blocked: %s", cur)
			}
			if !st.IsDir() {
				return "", fmt.Errorf("not directory: %s", cur)
			}
		} else if !os.IsNotExist(e) {
			return "", e
		}
	}
	return filepath.Join(root, filepath.FromSlash(rel)), nil
}

func Diff(stage, project string) ([]Change, error) {
	man, err := VerifyManifest(stage)
	if err != nil {
		return nil, err
	}
	out := []Change{}
	for _, f := range man.Files {
		if !allowedIntegrationPath(f.Path) {
			continue
		}
		dest, e := safeDestinationPath(project, f.Path)
		if e != nil {
			return nil, e
		}
		change := Change{Path: f.Path, GeneratedSHA256: f.SHA256, Status: "NEW"}
		st, e := os.Lstat(dest)
		if e == nil {
			if !st.Mode().IsRegular() {
				change.Status = "CONFLICT"
			} else {
				b, readErr := os.ReadFile(dest)
				if readErr != nil {
					return nil, readErr
				}
				change.ExistingSHA256 = Hash(b)
				if change.ExistingSHA256 == f.SHA256 {
					change.Status = "UNCHANGED"
				} else {
					change.Status = "CONFLICT"
				}
			}
		} else if !os.IsNotExist(e) {
			return nil, e
		}
		out = append(out, change)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

type createdFile struct {
	path string
	info os.FileInfo // Only undo the file that THIS invocation created.
}

// mkdirNewParents records exactly which directories this operation created.
// This also rejects a symlink introduced between Diff and Apply's write step.
func mkdirNewParents(root, file string) ([]string, error) {
	relative, err := filepath.Rel(root, filepath.Dir(file))
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("generated file escapes project root")
	}
	created := []string{}
	cur := root
	if relative == "." {
		return created, nil
	}
	for _, component := range strings.Split(relative, string(filepath.Separator)) {
		cur = filepath.Join(cur, component)
		st, e := os.Lstat(cur)
		if e == nil {
			if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
				return created, fmt.Errorf("unsafe integration directory: %s", cur)
			}
		} else if os.IsNotExist(e) {
			if e = os.Mkdir(cur, 0755); e == nil {
				created = append(created, cur)
			} else if os.IsExist(e) {
				st, e = os.Lstat(cur)
				if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
					return created, fmt.Errorf("unsafe concurrently created directory: %s", cur)
				}
			} else {
				return created, e
			}
		} else {
			return created, e
		}
	}
	return created, nil
}

// Apply copies only NEW Java test files into a Maven project, preserving ALL
// existing files. On any failure it rolls back only files/directories it made.
// os.O_EXCL prevents a concurrent creator from being overwritten. This is a
// best-effort filesystem transaction, not an OS-level atomic multi-file commit.
func Apply(stage, project string) ([]Change, error) {
	return applyWithHook(stage, project, nil)
}

// afterWrite is deliberately private; acceptance tests use it to inject a real
// failure *after* the first file was created, exercising rollback on disk.
func applyWithHook(stage, project string, afterWrite func(string) error) (changes []Change, err error) {
	changes, err = Diff(stage, project)
	if err != nil {
		return changes, err
	}
	for _, c := range changes {
		if c.Status == "CONFLICT" {
			return changes, fmt.Errorf("existing file conflict %s; no changes made", c.Path)
		}
	}
	root, err := filepath.Abs(project)
	if err != nil {
		return changes, err
	}
	// Capture verified bytes up front. The manifest is verified again here and
	// each source is hash-checked before anything is written into the project.
	man, err := VerifyManifest(stage)
	if err != nil {
		return changes, err
	}
	expected := map[string]ManagedFile{}
	for _, f := range man.Files {
		expected[f.Path] = f
	}
	contents := map[string][]byte{}
	for _, c := range changes {
		if c.Status == "UNCHANGED" {
			continue
		}
		b, e := os.ReadFile(filepath.Join(stage, filepath.FromSlash(c.Path)))
		if e != nil {
			return changes, e
		}
		f := expected[c.Path]
		if len(b) != f.Bytes || Hash(b) != c.GeneratedSHA256 {
			return changes, fmt.Errorf("staged file changed during apply: %s", c.Path)
		}
		contents[c.Path] = b
	}
	madeFiles := []createdFile{}
	madeDirs := []string{}
	defer func() {
		if err == nil {
			return
		}
		var rollback []error
		for i := len(madeFiles) - 1; i >= 0; i-- {
			owned := madeFiles[i]
			now, statErr := os.Lstat(owned.path)
			if statErr == nil && os.SameFile(now, owned.info) {
				if e := os.Remove(owned.path); e != nil {
					rollback = append(rollback, fmt.Errorf("rollback %s: %w", owned.path, e))
				}
			} else if statErr == nil {
				rollback = append(rollback, fmt.Errorf("rollback skipped concurrently replaced file: %s", owned.path))
			} else if !os.IsNotExist(statErr) {
				rollback = append(rollback, statErr)
			}
		}
		for i := len(madeDirs) - 1; i >= 0; i-- {
			e := os.Remove(madeDirs[i]) // never remove nonempty directories
			if e != nil && !os.IsNotExist(e) {
				rollback = append(rollback, fmt.Errorf("rollback directory %s: %w", madeDirs[i], e))
			}
		}
		if len(rollback) > 0 {
			err = errors.Join(append([]error{err}, rollback...)...)
		}
	}()
	for _, c := range changes {
		if c.Status == "UNCHANGED" {
			continue
		}
		dest, e := safeDestinationPath(root, c.Path)
		if e != nil {
			err = e
			return changes, err
		}
		dirs, e := mkdirNewParents(root, dest)
		madeDirs = append(madeDirs, dirs...)
		if e != nil {
			err = e
			return changes, err
		}
		out, e := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if e != nil {
			err = e
			return changes, err
		}
		info, e := out.Stat()
		if e != nil {
			_ = out.Close()
			err = e
			return changes, err
		}
		madeFiles = append(madeFiles, createdFile{path: dest, info: info})
		_, e = out.Write(contents[c.Path])
		if e == nil {
			e = out.Sync()
		}
		closeErr := out.Close()
		if e == nil {
			e = closeErr
		}
		if e != nil {
			err = e
			return changes, err
		}
		b, e := os.ReadFile(dest)
		if e != nil {
			err = e
			return changes, err
		}
		if Hash(b) != c.GeneratedSHA256 {
			err = fmt.Errorf("post-write hash mismatch %s", c.Path)
			return changes, err
		}
		if afterWrite != nil {
			if e = afterWrite(c.Path); e != nil {
				err = e
				return changes, err
			}
		}
	}
	return changes, nil
}
