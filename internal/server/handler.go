package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/ethinx/navo/internal/expand"
	"github.com/ethinx/navo/internal/store"
)

type Handler struct {
	Store *store.Store
}

func NewHandler(s *store.Store) *Handler {
	return &Handler{Store: s}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1")
	if path == r.URL.Path {
		http.NotFound(w, r)
		return
	}
	path = strings.TrimPrefix(path, "/")
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		http.NotFound(w, r)
		return
	}

	switch {
	case path == "health":
		h.handleHealth(w, r)
	case path == "namespaces":
		h.handleNamespaces(w, r)
	case strings.HasPrefix(path, "namespaces/"):
		h.handleNamespaceGet(w, r, strings.TrimPrefix(path, "namespaces/"))
	case path == "roles":
		h.handleRoleList(w, r)
	case strings.HasPrefix(path, "roles/"):
		h.handleRoleRoutes(w, r, strings.TrimPrefix(path, "roles/"))
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) handleNamespaces(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		namespaces, err := h.Store.ListNamespaces()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string][]string{"namespaces": namespaces})
	case http.MethodPost:
		var req struct {
			Name string `json:"name"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
			return
		}
		if strings.TrimSpace(req.Name) == "" {
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", "name is required")
			return
		}
		if err := h.Store.EnsureNamespace(req.Name); err != nil {
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"name": req.Name})
	default:
		writeMethodNotAllowed(w)
	}
}

func (h *Handler) handleNamespaceGet(w http.ResponseWriter, r *http.Request, name string) {
	if strings.Contains(name, "/") || name == "" {
		http.NotFound(w, r)
		return
	}
	name, err := url.PathUnescape(name)
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid namespace")
		return
	}
	switch r.Method {
	case http.MethodGet:
		ok, err := h.Store.NamespaceExists(name)
		if err != nil {
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
			return
		}
		if !ok {
			writeError(w, http.StatusNotFound, "NAMESPACE_NOT_FOUND", "namespace not found")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"name": name})
	case http.MethodDelete:
		if err := h.Store.DeleteNamespace(name); err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"name": name})
	default:
		writeMethodNotAllowed(w)
	}
}

func (h *Handler) handleRoleList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}
	namespace := strings.TrimSpace(r.URL.Query().Get("namespace"))
	prefix := strings.TrimSpace(r.URL.Query().Get("prefix"))
	if namespace == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "namespace is required")
		return
	}
	roles, err := h.Store.ListRoles(namespace, prefix)
	if err != nil {
		if errors.Is(err, store.ErrNamespaceNotFound) {
			writeError(w, http.StatusNotFound, "NAMESPACE_NOT_FOUND", "namespace not found")
			return
		}
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string][]string{"roles": roles})
}

func (h *Handler) handleRoleRoutes(w http.ResponseWriter, r *http.Request, rest string) {
	if rest == "" {
		http.NotFound(w, r)
		return
	}
	if strings.HasPrefix(rest, "@") {
		if strings.Contains(rest, "/") {
			http.NotFound(w, r)
			return
		}
		role, err := url.PathUnescape(strings.TrimPrefix(rest, "@"))
		if err != nil || role == "" {
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid role")
			return
		}
		h.handleRoleExpand(w, r, role)
		return
	}

	parts := strings.SplitN(rest, "/", 2)
	role, err := url.PathUnescape(parts[0])
	if err != nil || role == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid role")
		return
	}
	if len(parts) == 1 {
		h.handleRoleContent(w, r, role)
		return
	}

	switch parts[1] {
	case "items":
		h.handleRoleItems(w, r, role)
	case "items:delete":
		h.handleRoleItemsDelete(w, r, role)
	case "expand":
		h.handleRoleExpand(w, r, role)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) handleRoleContent(w http.ResponseWriter, r *http.Request, role string) {
	switch r.Method {
	case http.MethodGet:
		content, err := h.Store.ReadRole(role)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"role": role, "content": content})
	case http.MethodPut:
		content, err := readRoleContent(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
			return
		}
		if err := h.Store.WriteRoleContent(role, content); err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"role": role})
	case http.MethodDelete:
		if err := h.Store.DeleteRole(role); err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"role": role})
	default:
		writeMethodNotAllowed(w)
	}
}

func (h *Handler) handleRoleItems(w http.ResponseWriter, r *http.Request, role string) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}
	var req struct {
		Item string `json:"item"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	if strings.TrimSpace(req.Item) == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "item is required")
		return
	}
	if err := h.Store.AddRoleItem(role, req.Item); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"role": role})
}

func (h *Handler) handleRoleItemsDelete(w http.ResponseWriter, r *http.Request, role string) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}
	var req struct {
		Item string `json:"item"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	if strings.TrimSpace(req.Item) == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "item is required")
		return
	}
	removed, err := h.Store.DeleteRoleItem(role, req.Item)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"removed": removed})
}

func (h *Handler) handleRoleExpand(w http.ResponseWriter, r *http.Request, role string) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}
	expander := expand.New(h.Store)
	items, err := expander.Expand(role)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]string{"items": items})
}

func readRoleContent(r *http.Request) (string, error) {
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "text/plain") {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}
	var req struct {
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &req); err != nil {
		return "", err
	}
	return req.Content, nil
}

func decodeJSON(r *http.Request, out interface{}) error {
	de := json.NewDecoder(r.Body)
	if err := de.Decode(out); err != nil {
		return err
	}
	if de.More() {
		return errors.New("invalid JSON payload")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]map[string]string{
		"error": {
			"code":    code,
			"message": message,
		},
	})
}

func writeMethodNotAllowed(w http.ResponseWriter) {
	writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNamespaceNotFound):
		writeError(w, http.StatusNotFound, "NAMESPACE_NOT_FOUND", "namespace not found")
	case errors.Is(err, store.ErrRoleNotFound):
		writeError(w, http.StatusNotFound, "ROLE_NOT_FOUND", "role not found")
	default:
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	}
}
