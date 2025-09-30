package transport

import (
	"encoding/json"
	"event-processing-system/internal/service/search"
	"event-processing-system/pkg/utils/logger"
	"net/http"
)

// HandleSearch обрабатывает запросы поиска
func HandleSearch(service *search.SearchService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("q")
		if query == "" {
			http.Error(w, "query parameter 'q' is required", http.StatusBadRequest)
			return
		}

		logger.GetLogger().WithField("query", query).Info("Processing search request")

		result, err := service.Search(r.Context(), query)
		if err != nil {
			logger.GetLogger().WithError(err).Error("Failed to search")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(result); err != nil {
			logger.GetLogger().WithError(err).Error("Failed to encode response")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}
}
