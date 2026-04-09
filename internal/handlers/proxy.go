package handlers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"path/filepath"

	"green-api/internal/api"
)

type Handler struct {
	Client *api.GreenClient
}

func (h *Handler) RenderIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tmpl, err := template.ParseFiles(filepath.Join("templates", "index.html"))
	if err != nil {
		h.sendJSON(w, Response{Error: "template error: " + err.Error()}, 500)
		return
	}
	_ = tmpl.Execute(w, nil)
}

func (h *Handler) ExecuteProxy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendJSON(w, Response{Error: "POST required"}, 405)
		return
	}

	var req ProxyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendJSON(w, Response{Error: "invalid json"}, 400)
		return
	}

	execute, ok := methodRegistry[req.MethodName]
	if !ok {
		h.sendJSON(w, Response{Error: "unknown method: " + req.MethodName}, 404)
		return
	}

	h.sendJSON(w, execute(r.Context(), h, req), http.StatusOK)
}

func (h *Handler) sendJSON(w http.ResponseWriter, resp Response, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(resp)
}
