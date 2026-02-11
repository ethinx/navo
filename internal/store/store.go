package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ethinx/navo/internal/parse"
)

var ErrNamespaceNotFound = errors.New("namespace not found")
var ErrRoleNotFound = errors.New("role not found")

type Store struct {
	Root string
}

func New(root string) *Store {
	return &Store{Root: root}
}

func (s *Store) NamespacePath(ns string) string {
	return filepath.Join(s.Root, ns)
}

func (s *Store) EnsureNamespace(ns string) error {
	if err := validateNamespace(ns); err != nil {
		return err
	}
	return os.MkdirAll(s.NamespacePath(ns), 0o755)
}

func (s *Store) NamespaceExists(ns string) (bool, error) {
	if err := validateNamespace(ns); err != nil {
		return false, err
	}
	_, err := os.Stat(s.NamespacePath(ns))
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (s *Store) DeleteNamespace(ns string) error {
	if err := validateNamespace(ns); err != nil {
		return err
	}
	path := s.NamespacePath(ns)
	_, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %s", ErrNamespaceNotFound, ns)
		}
		return err
	}
	return os.RemoveAll(path)
}

func (s *Store) RequireNamespace(ns string) error {
	exists, err := s.NamespaceExists(ns)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("%w: %s", ErrNamespaceNotFound, ns)
	}
	return nil
}

func (s *Store) ListNamespaces() ([]string, error) {
	entries, err := os.ReadDir(s.Root)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	namespaces := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if err := validateNamespace(name); err != nil {
			continue
		}
		namespaces = append(namespaces, name)
	}
	sort.Strings(namespaces)
	return namespaces, nil
}

func (s *Store) RolePath(role string) (string, error) {
	ns, parts, err := splitRole(role)
	if err != nil {
		return "", err
	}
	if err := s.RequireNamespace(ns); err != nil {
		return "", err
	}
	segments := append([]string{s.Root, ns}, parts...)
	segments = append(segments, "role.txt")
	return filepath.Join(segments...), nil
}

func (s *Store) WriteRoleFromFile(role, srcPath string) error {
	path, err := s.RolePath(role)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (s *Store) AddRoleItem(role, item string) error {
	item = strings.TrimSpace(item)
	if item == "" {
		return fmt.Errorf("item is empty")
	}
	if strings.Contains(item, "\n") {
		return fmt.Errorf("item contains newline")
	}
	path, err := s.RolePath(role)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.WriteString(item + "\n")
	return err
}

func (s *Store) DeleteRoleItem(role, item string) (int, error) {
	item = strings.TrimSpace(item)
	if item == "" {
		return 0, fmt.Errorf("item is empty")
	}
	path, err := s.RolePath(role)
	if err != nil {
		return 0, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}

	matcher := newMatcher(item)
	lines := strings.Split(string(data), "\n")
	kept := make([]string, 0, len(lines))
	removed := 0
	inBlock := false

	for _, line := range lines {
		value := parse.StripInlineComments(line, &inBlock)
		if value != "" && matcher.Match(value) {
			removed++
			continue
		}
		kept = append(kept, line)
	}

	if removed == 0 {
		return 0, nil
	}

	out := strings.Join(kept, "\n")
	if strings.HasSuffix(string(data), "\n") && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}

	return removed, os.WriteFile(path, []byte(out), 0o644)
}

func (s *Store) ReadRole(role string) (string, error) {
	path, err := s.RolePath(role)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("%w: %s", ErrRoleNotFound, role)
		}
		return "", err
	}
	return string(data), nil
}

func (s *Store) DeleteRole(role string) error {
	ns, parts, err := splitRole(role)
	if err != nil {
		return err
	}
	if err := s.RequireNamespace(ns); err != nil {
		return err
	}
	path := filepath.Join(append([]string{s.Root, ns}, append(parts, "role.txt")...)...)
	if err := os.Remove(path); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %s", ErrRoleNotFound, role)
		}
		return err
	}

	base := s.NamespacePath(ns)
	dir := filepath.Dir(path)
	for dir != base {
		entries, err := os.ReadDir(dir)
		if err != nil {
			break
		}
		if len(entries) != 0 {
			break
		}
		if err := os.Remove(dir); err != nil {
			break
		}
		dir = filepath.Dir(dir)
	}
	return nil
}

func (s *Store) WriteRoleContent(role, content string) error {
	path, err := s.RolePath(role)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func (s *Store) ListRoles(namespace, prefix string) ([]string, error) {
	if err := s.RequireNamespace(namespace); err != nil {
		return nil, err
	}
	base := s.NamespacePath(namespace)
	roles := []string{}
	_ = filepath.WalkDir(base, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "role.txt" {
			return nil
		}
		dir := filepath.Dir(path)
		rel, err := filepath.Rel(base, dir)
		if err != nil || rel == "." {
			return nil
		}
		parts := strings.Split(rel, string(filepath.Separator))
		if len(parts) == 0 {
			return nil
		}
		roleSuffix := strings.Join(parts, ".")
		role := namespace + "." + roleSuffix
		if prefix == "" || strings.HasPrefix(roleSuffix, prefix) {
			roles = append(roles, role)
		}
		return nil
	})
	sort.Strings(roles)
	return roles, nil
}

func splitRole(role string) (string, []string, error) {
	role = strings.TrimSpace(role)
	role = strings.TrimPrefix(role, "@")
	if role == "" {
		return "", nil, fmt.Errorf("role is empty")
	}
	parts := strings.Split(role, ".")
	if len(parts) < 2 {
		return "", nil, fmt.Errorf("role must include namespace prefix")
	}
	for _, part := range parts {
		if err := validateRolePart(part); err != nil {
			return "", nil, err
		}
	}
	return parts[0], parts[1:], nil
}

func validateNamespace(ns string) error {
	if ns == "" {
		return fmt.Errorf("namespace is empty")
	}
	if err := validateRolePart(ns); err != nil {
		return err
	}
	return nil
}

func validateRolePart(part string) error {
	if part == "" {
		return fmt.Errorf("role segment is empty")
	}
	if strings.ContainsAny(part, "/\\") {
		return fmt.Errorf("role segment contains path separator: %q", part)
	}
	if part == "." || part == ".." {
		return fmt.Errorf("invalid role segment: %q", part)
	}
	return nil
}

type matcher struct {
	pattern string
	glob    bool
}

func newMatcher(pattern string) matcher {
	glob := strings.ContainsAny(pattern, "*?[")
	return matcher{pattern: pattern, glob: glob}
}

func (m matcher) Match(value string) bool {
	if !m.glob {
		return value == m.pattern
	}
	matched, err := filepath.Match(m.pattern, value)
	if err != nil {
		return false
	}
	return matched
}
