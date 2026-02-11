package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeleteRoleItemTrimAndGlob(t *testing.T) {
	root := t.TempDir()
	s := New(root)
	if err := s.EnsureNamespace("navo"); err != nil {
		t.Fatalf("EnsureNamespace: %v", err)
	}
	role := "navo.web"
	path, err := s.RolePath(role)
	if err != nil {
		t.Fatalf("RolePath: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	content := "10.0.0.1 # primary\n10.0.0.2\nnode01 // comment\nnode02\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	removed, err := s.DeleteRoleItem(role, "10.0.0.1")
	if err != nil {
		t.Fatalf("DeleteRoleItem: %v", err)
	}
	if removed != 1 {
		t.Fatalf("expected 1 removed, got %d", removed)
	}

	removed, err = s.DeleteRoleItem(role, "node0*")
	if err != nil {
		t.Fatalf("DeleteRoleItem: %v", err)
	}
	if removed != 2 {
		t.Fatalf("expected 2 removed, got %d", removed)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	out := string(data)
	if strings.Contains(out, "10.0.0.1") {
		t.Fatalf("expected 10.0.0.1 removed, got %q", out)
	}
	if strings.Contains(out, "node01") || strings.Contains(out, "node02") {
		t.Fatalf("expected node entries removed, got %q", out)
	}
	if !strings.Contains(out, "10.0.0.2") {
		t.Fatalf("expected 10.0.0.2 to remain, got %q", out)
	}
}
