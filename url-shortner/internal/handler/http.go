package handler

import (
	"encoding/json"
	"net/http"

	"github.com/4hbab/Misc-projects-system-design/url-shortner/internal/service"
)

type URLHandler struct {
	svc *service.URLService
}

func NewURLHandler(svc *service.URLService) *URLHandler {
	return &URLHandler{svc: svc}
}

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortCode string `json:"short_code"`
}

func (h *URLHandler) HandleShorten(w http.ResponseWriter, r *http.Request) {
	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	shortCode, err := h.svc.Shorten(r.Context(), req.URL)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(ShortenResponse{ShortCode: shortCode})
}

func (h *URLHandler) HandleRedirect(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code") // Go 1.22 routing feature

	longURL, err := h.svc.Resolve(r.Context(), shortCode)
	if err != nil {
		http.Error(w, "URL Not Found", http.StatusNotFound)
		return
	}

	// 302 Temporary Redirect is perfect here for future analytics
	http.Redirect(w, r, longURL, http.StatusFound)
}

func (h *URLHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /shorten", h.HandleShorten)
	mux.HandleFunc("GET /{short_code}", h.HandleRedirect)
}