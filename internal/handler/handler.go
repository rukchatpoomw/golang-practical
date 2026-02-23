package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"interview/internal/models"
	"interview/internal/service"
	"interview/internal/worker"
)

type RecommendationHandler struct {
	service service.RecommendationService
	worker  *worker.RecommendationWorkerPool
}

func NewRecommendationHandler(svc service.RecommendationService, w *worker.RecommendationWorkerPool) *RecommendationHandler {
	return &RecommendationHandler{
		service: svc,
		worker:  w,
	}
}

func (h *RecommendationHandler) GetRecommendation(w http.ResponseWriter, r *http.Request) {
	// Simple path param extraction (since we likely won't use a heavy router frame for a single endpoint test)
	// assuming path is /recommendations/{user_id}
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(parts[2])
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}

	recs, err := h.service.GetRecommendationsForUser(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := models.RecommendationResponse{
		UserID:          userID,
		Recommendations: recs,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *RecommendationHandler) BatchRecommendation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.BatchRecommendationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.UserIDs) == 0 {
		http.Error(w, "no user ids provided", http.StatusBadRequest)
		return
	}

	results := h.worker.ProcessBatch(r.Context(), req.UserIDs)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
