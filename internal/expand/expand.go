package expand

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ethinx/navo/internal/parse"
	"github.com/ethinx/navo/internal/store"
	"github.com/ethinx/rangeexpr"
)

type Expander struct {
	Store *store.Store
	Warn  io.Writer
}

func New(s *store.Store) *Expander {
	return &Expander{Store: s, Warn: os.Stderr}
}

func (e *Expander) Expand(role string) ([]string, error) {
	items, err := e.expandRole(role, make(map[string]bool))
	if err != nil {
		return nil, err
	}
	results := make([]string, 0, len(items))
	seen := make(map[string]bool)
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if !seen[item] {
			seen[item] = true
			results = append(results, item)
		}
	}
	return results, nil
}

func (e *Expander) expandRole(role string, stack map[string]bool) ([]string, error) {
	role = strings.TrimSpace(strings.TrimPrefix(role, "@"))
	if role == "" {
		return nil, fmt.Errorf("role reference is empty")
	}
	if stack[role] {
		e.warnf("cycle detected: %s (ignored)", role)
		return nil, nil
	}

	stack[role] = true
	defer delete(stack, role)

	content, err := e.Store.ReadRole(role)
	if err != nil {
		return nil, err
	}
	lines := parse.LinesNoComments(content)
	items := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(line, "@") {
			ref := strings.TrimSpace(strings.TrimPrefix(line, "@"))
			if ref == "" {
				return nil, fmt.Errorf("invalid role reference in %s", role)
			}
			if stack[ref] {
				e.warnf("cycle detected: %s (ignored)", ref)
				continue
			}
			childItems, err := e.expandRole(ref, stack)
			if err != nil {
				return nil, err
			}
			items = append(items, childItems...)
			continue
		}

		expanded, err := expandItem(line)
		if err != nil {
			return nil, err
		}
		items = append(items, expanded...)
	}

	return items, nil
}

func (e *Expander) warnf(format string, args ...interface{}) {
	if e.Warn == nil {
		return
	}
	fmt.Fprintf(e.Warn, "warning: "+format+"\n", args...)
}

func expandItem(item string) ([]string, error) {
	if item == "" {
		return nil, nil
	}
	if hasRangeMeta(item) {
		values, err := rangeexpr.Expand(item)
		if err != nil {
			return nil, err
		}
		return values, nil
	}
	values, err := rangeexpr.Expand(item)
	if err != nil {
		return []string{item}, nil
	}
	return values, nil
}

func hasRangeMeta(value string) bool {
	return strings.ContainsAny(value, "[]{},")
}
