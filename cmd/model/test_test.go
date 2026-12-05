package model

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openfga/cli/internal/storetest"
)

// writeRegularFile writes a minimal regular test file at path. Shared by both this file and
// test_unix_test.go.
func writeRegularFile(t *testing.T, path string) error {
	t.Helper()

	if err := os.WriteFile(path, []byte("name: ok\n"), 0o600); err != nil {
		return fmt.Errorf("failed to write test file %s: %w", path, err)
	}

	return nil
}

// A glob pattern (contains metacharacters) that matches no files should fail with a
// not-found/no-match error rather than being treated as a literal path or returning an empty
// result.
func TestResolveTestFilesNoMatchesFails(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	pattern := filepath.Join(dir, "*.fga.yaml")

	fileNames, err := resolveTestFiles(pattern)
	if err == nil {
		t.Fatalf("expected an error, got fileNames=%v", fileNames)
	}
}

// An explicitly named, existing regular file (no glob metacharacters) is honored as-is - this
// preserves existing behavior for explicitly named paths.
func TestResolveTestFilesLiteralExistingPath(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "ok.fga.yaml")

	if err := writeRegularFile(t, path); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	fileNames, err := resolveTestFiles(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(fileNames) != 1 || fileNames[0] != path {
		t.Fatalf("expected [%s], got %v", path, fileNames)
	}
}

// A JUnit report replaces any existing content of the report file.
func TestWriteJUnitReportOverwritesFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "report.xml")

	if err := os.WriteFile(path, []byte("stale report"), 0o600); err != nil {
		t.Fatalf("failed to write report file: %v", err)
	}

	results := []storetest.TestFileResults{{
		File:    "store.fga.yaml",
		Results: storetest.TestResults{Results: []storetest.TestResult{{Name: "test-1"}}},
	}}

	if err := writeJUnitReport(path, results); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read report file: %v", err)
	}

	report := string(contents)
	if !strings.HasPrefix(report, "<?xml") || !strings.Contains(report, `<testcase name="test-1"`) {
		t.Fatalf("expected a JUnit report with test-1, got %q", report)
	}

	if strings.Contains(report, "stale report") {
		t.Fatalf("expected the existing content to be replaced, got %q", report)
	}
}

// Failing to write the JUnit report is an error rather than being silently ignored.
func TestWriteJUnitReportFailsWhenDirectoryIsMissing(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "missing", "report.xml")

	if err := writeJUnitReport(path, nil); err == nil {
		t.Fatal("expected an error, got nil")
	}
}
