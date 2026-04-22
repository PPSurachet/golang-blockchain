package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

const (
	defaultPage     = 1
	defaultPageSize = 10
	maxPageSize     = 100
)

type HTTPHandler struct {
	service *ChantService
}

func NewHTTPHandler(service *ChantService) *HTTPHandler {
	return &HTTPHandler{service: service}
}

func (h *HTTPHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.handleHealth)
	mux.HandleFunc("GET /chants", h.handleListChants)
	mux.HandleFunc("POST /chants", h.handleCreateChant)
	mux.HandleFunc("GET /chants/", h.handleChantRoutes)
	mux.HandleFunc("GET /blocks", h.handleListBlocks)
}

func (h *HTTPHandler) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *HTTPHandler) handleCreateChant(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart form or file too large")
		return
	}

	file, header, err := r.FormFile("pdf")
	if err != nil {
		writeError(w, http.StatusBadRequest, "pdf file is required")
		return
	}
	defer file.Close()

	chant, err := h.service.CreateChant(
		r.Context(),
		r.FormValue("title"),
		r.FormValue("description"),
		file,
		header.Filename,
		header.Header.Get("Content-Type"),
	)
	if err != nil {
		switch {
		case strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "pdf"):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusCreated, chant)
}

func (h *HTTPHandler) handleListChants(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	if strings.TrimSpace(search) == "" {
		search = r.URL.Query().Get("q")
	}

	page, pageSize, err := parsePaging(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.service.ListChants(r.Context(), search, page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to query chants")
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *HTTPHandler) handleChantRoutes(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/chants/")
	path = strings.Trim(path, "/")
	if path == "" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	parts := strings.Split(path, "/")
	chantID := parts[0]

	if len(parts) == 1 && r.Method == http.MethodGet {
		h.handleGetChant(w, r, chantID)
		return
	}
	if len(parts) == 2 && parts[1] == "proof" && r.Method == http.MethodGet {
		h.handleGetProof(w, r, chantID)
		return
	}

	writeError(w, http.StatusNotFound, "not found")
}

func (h *HTTPHandler) handleGetChant(w http.ResponseWriter, r *http.Request, chantID string) {
	chant, err := h.service.GetChant(r.Context(), chantID)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "chant not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to query chant")
		return
	}

	writeJSON(w, http.StatusOK, chant)
}

func (h *HTTPHandler) handleGetProof(w http.ResponseWriter, r *http.Request, chantID string) {
	proof, err := h.service.GetProof(r.Context(), chantID)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "chant not found")
		return
	}
	if err != nil {
		if strings.Contains(err.Error(), "proof not found") {
			writeError(w, http.StatusNotFound, "proof not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to query proof")
		return
	}

	writeJSON(w, http.StatusOK, proof)
}

func (h *HTTPHandler) handleListBlocks(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.service.ListBlocks())
}

func parsePaging(r *http.Request) (int, int, error) {
	page := defaultPage
	pageSize := defaultPageSize

	if value := strings.TrimSpace(r.URL.Query().Get("page")); value != "" {
		p, err := strconv.Atoi(value)
		if err != nil || p < 1 {
			return 0, 0, fmt.Errorf("page must be an integer >= 1")
		}
		page = p
	}

	if value := strings.TrimSpace(r.URL.Query().Get("pageSize")); value != "" {
		s, err := strconv.Atoi(value)
		if err != nil || s < 1 {
			return 0, 0, fmt.Errorf("pageSize must be an integer >= 1")
		}
		if s > maxPageSize {
			s = maxPageSize
		}
		pageSize = s
	}

	return page, pageSize, nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("write json error: %v", err)
	}
}
