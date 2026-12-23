package util

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestIsFileExists(t *testing.T) {
	// Create a temporary file
	tmpFile, err := os.CreateTemp("", "test_*.txt")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	if !IsFile(tmpFile.Name()) {
		t.Errorf("IsFile(%q) = false, want true for existing file", tmpFile.Name())
	}
}

func TestIsFileNotExists(t *testing.T) {
	if IsFile("/nonexistent/path/that/does/not/exist/file.txt") {
		t.Errorf("IsFile() = true, want false for nonexistent file")
	}
}

func TestIsFileEmpty(t *testing.T) {
	if IsFile("") {
		t.Errorf("IsFile(\"\") = true, want false for empty path")
	}
}

func TestIsFileDirectory(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "testdir_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.Remove(tmpDir)

	// IsFile only reports regular files, so a directory must return false.
	if IsFile(tmpDir) {
		t.Errorf("IsFile(%q) = true, want false for directory", tmpDir)
	}
}

func TestRunDir(t *testing.T) {
	dir := RunDir()
	if dir == "" {
		t.Errorf("RunDir() returned empty string")
	}
}

func TestRunDirIsAbsolute(t *testing.T) {
	dir := RunDir()
	if !filepath.IsAbs(dir) {
		t.Errorf("RunDir() = %q, should be an absolute path", dir)
	}
}

func TestCurrentDir(t *testing.T) {
	dir := CurrentDir()
	if dir == "" {
		t.Errorf("CurrentDir() returned empty string")
	}
}

func TestCurrentDirIsAbsolute(t *testing.T) {
	dir := CurrentDir()
	if !filepath.IsAbs(dir) {
		t.Errorf("CurrentDir() = %q, should be an absolute path", dir)
	}
}

func TestUnitConstants(t *testing.T) {
	if Unit_Second != 1 {
		t.Errorf("Unit_Second = %d, want 1", Unit_Second)
	}
	if Unit_Minute != 60 {
		t.Errorf("Unit_Minute = %d, want 60", Unit_Minute)
	}
	if Unit_Hour != 3600 {
		t.Errorf("Unit_Hour = %d, want 3600", Unit_Hour)
	}
	if Unit_Day != 86400 {
		t.Errorf("Unit_Day = %d, want 86400", Unit_Day)
	}
}

func TestUnitRelationships(t *testing.T) {
	// Verify unit relationships
	if Unit_Minute != 60*Unit_Second {
		t.Errorf("Unit_Minute should equal 60 * Unit_Second")
	}
	if Unit_Hour != 60*Unit_Minute {
		t.Errorf("Unit_Hour should equal 60 * Unit_Minute")
	}
	if Unit_Day != 24*Unit_Hour {
		t.Errorf("Unit_Day should equal 24 * Unit_Hour")
	}
}

func TestRunDirSlash(t *testing.T) {
	dir := RunDir()
	if strings.Contains(dir, "\\") {
		t.Errorf("RunDir() = %q, should use / separators", dir)
	}
}

func TestRunDirMatchesExecutable(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skipf("os.Executable() unavailable: %v", err)
	}
	want, err := filepath.Abs(filepath.Dir(exe))
	if err != nil {
		t.Fatalf("filepath.Abs() error: %v", err)
	}
	if got := RunDir(); got != filepath.ToSlash(want) {
		t.Errorf("RunDir() = %q, want %q", got, filepath.ToSlash(want))
	}
}

func TestCurrentDirPointsToUtilSource(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller() failed")
	}
	want, err := filepath.Abs(filepath.Dir(file))
	if err != nil {
		t.Fatalf("filepath.Abs() error: %v", err)
	}
	if got := CurrentDir(); got != want {
		t.Errorf("CurrentDir() = %q, want %q", got, want)
	}
}

func TestIsFileBoundaries(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "regular.txt")
	if err := os.WriteFile(file, []byte("x"), 0600); err != nil {
		t.Fatalf("os.WriteFile() error: %v", err)
	}
	if !IsFile(file) {
		t.Errorf("IsFile(%q) = false, want true", file)
	}
	if IsFile(dir) {
		t.Errorf("IsFile(%q) = true, want false for directory", dir)
	}
	if IsFile(filepath.Join(dir, "missing.txt")) {
		t.Errorf("IsFile() = true, want false for missing path")
	}

	link := filepath.Join(dir, "link.txt")
	if err := os.Symlink(file, link); err == nil {
		if !IsFile(link) {
			t.Errorf("IsFile(%q) = false, want true for symlink to regular file", link)
		}
	}
}
