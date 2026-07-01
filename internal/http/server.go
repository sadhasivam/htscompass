package http

import (
	"embed"
	"encoding/json"
	"errors"
	"log"
	nethttp "net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/sadhasivam/htscompass/internal/hts"
)

//go:embed web/index.html
var webFS embed.FS

type Server struct {
	svc *hts.Service
	mux *chi.Mux
}

func NewServer(svc *hts.Service) *Server {
	s := &Server{svc: svc}
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	r.Get("/", s.handleIndex)
	r.Get("/health", s.handleHealth)
	r.Get("/api/lookup/{htsCode}", s.handleLookup)
	r.Post("/api/validate", s.handleValidate)

	s.mux = r
	return s
}

func (s *Server) Handler() nethttp.Handler {
	return s.mux
}

func (s *Server) handleIndex(w nethttp.ResponseWriter, r *nethttp.Request) {
	data, err := webFS.ReadFile("web/index.html")
	if err != nil {
		nethttp.Error(w, "index not found", nethttp.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

func (s *Server) handleHealth(w nethttp.ResponseWriter, r *nethttp.Request) {
	writeJSON(w, nethttp.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleLookup(w nethttp.ResponseWriter, r *nethttp.Request) {
	code := chi.URLParam(r, "htsCode")
	commodity, normalized, err := s.svc.Lookup(r.Context(), code)
	if err != nil {
		if errors.Is(err, hts.ErrInvalidSyntax) {
			writeJSON(w, nethttp.StatusBadRequest, map[string]any{
				"error":          "invalid syntax",
				"message":        "HTS code must normalize to exactly 10 digits.",
				"normalizedCode": normalized,
			})
			return
		}
		if errors.Is(err, hts.ErrNotFound) {
			writeJSON(w, nethttp.StatusNotFound, map[string]any{
				"error":          "not found",
				"normalizedCode": normalized,
			})
			return
		}
		log.Printf("lookup error: %v", err)
		nethttp.Error(w, "internal error", nethttp.StatusInternalServerError)
		return
	}
	writeJSON(w, nethttp.StatusOK, map[string]any{
		"normalizedCode": normalized,
		"commodity":      commodity,
	})
}

func (s *Server) handleValidate(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req hts.ValidateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, nethttp.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	if req.HTSCode == "" {
		writeJSON(w, nethttp.StatusBadRequest, map[string]string{"error": "htsCode is required"})
		return
	}
	resp, err := s.svc.Validate(r.Context(), req)
	if err != nil {
		log.Printf("validate error: %v", err)
		nethttp.Error(w, "internal error", nethttp.StatusInternalServerError)
		return
	}
	writeJSON(w, nethttp.StatusOK, resp)
}

func writeJSON(w nethttp.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
