package overlay

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateFile(t *testing.T) {
	d := t.TempDir()
	old := filepath.Join(d, "Lumio", "Perch", "config.json")
	nw := filepath.Join(d, "Perch", "config.json")
	if MigrateFile(old, nw) {
		t.Fatal("copied a file that does not exist")
	}
	os.MkdirAll(filepath.Dir(old), 0o755)
	os.WriteFile(old, []byte(`{"skin":"ember"}`), 0o644)
	if !MigrateFile(old, nw) {
		t.Fatal("did not migrate")
	}
	if b, _ := os.ReadFile(nw); string(b) != `{"skin":"ember"}` {
		t.Fatalf("content %q", b)
	}
	if _, err := os.Stat(old); err != nil {
		t.Fatal("old file was removed")
	}
	os.WriteFile(nw, []byte(`{"skin":"robin"}`), 0o644)
	if MigrateFile(old, nw) {
		t.Fatal("overwrote an existing new config")
	}
	if b, _ := os.ReadFile(nw); string(b) != `{"skin":"robin"}` {
		t.Fatalf("new config changed: %q", b)
	}
}
