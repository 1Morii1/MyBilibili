package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSingleExeRuntime(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, "data")
	path, err := ensureMPV(data)
	if err != nil || !verifiedDLL(path) || !filepath.IsLocal(mustRel(t, data, path)) {
		t.Fatal(path, err)
	}
	if err = os.WriteFile(path, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	path, err = ensureMPV(data)
	if err != nil || !verifiedDLL(path) {
		t.Fatal("repair failed", err)
	}
}
func mustRel(t *testing.T, base, path string) string {
	r, err := filepath.Rel(base, path)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
