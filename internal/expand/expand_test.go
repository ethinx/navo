package expand

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ethinx/navo/internal/store"
)

func TestExpandExample(t *testing.T) {
	root := t.TempDir()
	s := store.New(root)
	if err := s.EnsureNamespace("navo"); err != nil {
		t.Fatalf("EnsureNamespace: %v", err)
	}

	writeRole(t, s, "navo.zookeeper", `
# top role
@navo.master.zookeeper.dev
@navo.slave.zookeeper.dev

/* ignore this block
line2
*/
192.168.11.110
node01.zk.dev.pek.home.lab
node02.zk.dev.pek.home.lab # inline
node{03-04}.zk.dev.pek.home.lab
`)

	writeRole(t, s, "navo.master.zookeeper.dev", `
10.20.117.10
10.20.117.20
`)

	writeRole(t, s, "navo.slave.zookeeper.dev", `
172.16.100.10
172.16.100.20
`)

	expander := New(s)
	expander.Warn = io.Discard
	items, err := expander.Expand("navo.zookeeper")
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}

	expected := []string{
		"10.20.117.10",
		"10.20.117.20",
		"172.16.100.10",
		"172.16.100.20",
		"192.168.11.110",
		"node01.zk.dev.pek.home.lab",
		"node02.zk.dev.pek.home.lab",
		"node03.zk.dev.pek.home.lab",
		"node04.zk.dev.pek.home.lab",
	}

	if !reflect.DeepEqual(items, expected) {
		t.Fatalf("unexpected items:\nwant: %#v\n got: %#v", expected, items)
	}
}

func TestExpandCycleIgnored(t *testing.T) {
	root := t.TempDir()
	s := store.New(root)
	if err := s.EnsureNamespace("navo"); err != nil {
		t.Fatalf("EnsureNamespace: %v", err)
	}

	writeRole(t, s, "navo.zk", `
@navo.zk.dev
10.0.0.1
`)
	writeRole(t, s, "navo.zk.dev", `
@navo.zk
10.0.0.2
`)

	expander := New(s)
	expander.Warn = io.Discard
	items, err := expander.Expand("navo.zk")
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}

	expected := []string{
		"10.0.0.2",
		"10.0.0.1",
	}
	if !reflect.DeepEqual(items, expected) {
		t.Fatalf("unexpected items:\nwant: %#v\n got: %#v", expected, items)
	}
}

func writeRole(t *testing.T, s *store.Store, role, content string) {
	t.Helper()
	path, err := s.RolePath(role)
	if err != nil {
		t.Fatalf("RolePath: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}
