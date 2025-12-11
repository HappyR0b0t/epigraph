package handler

import (
	"bibliomancy/service"
	"encoding/json"
	"net/http"
)

type Handler struct {
	svc *service.QuoteService
}

func NewHandler(svc *service.QuoteService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) HandleQuote(w http.ResponseWriter, r *http.Request) {
	// Parse query params
	q := r.URL.Query()
	topic := q.Get("topic")
	author := q.Get("author")
	lang := q.Get("lang")
	qType := q.Get("type")

	// Call service
	resp, err := h.svc.GetQuote(topic, author, lang, qType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError) // Simplified error handling
		return
	}

	// Response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
