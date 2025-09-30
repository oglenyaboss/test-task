package transport

import (
	"encoding/json"
	"errors"
	"event-processing-system/internal/repository"
	"event-processing-system/internal/service/clientservice"
	"event-processing-system/pkg/utils/logger"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// GetClientDetails обрабатывает GET /api/clients/{client_id}
func GetClientDetails(service *clientservice.ClientService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		clientIDStr := vars["client_id"]

		clientID, err := strconv.Atoi(clientIDStr)
		if err != nil {
			http.Error(w, "invalid client_id", http.StatusBadRequest)
			return
		}

		logger.GetLogger().WithField("client_id", clientID).Info("Getting client details")

		details, err := service.GetClientDetails(r.Context(), clientID)
		if err != nil {
			logger.GetLogger().WithError(err).WithField("client_id", clientID).Error("Failed to get client details")
			if errors.Is(err, repository.ErrNotFound) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": "client not found"})
				return
			}
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(details); err != nil {
			logger.GetLogger().WithError(err).Error("Failed to encode response")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}
}

// GetClientEmployees обрабатывает GET /api/clients/{client_id}/employees
func GetClientEmployees(service *clientservice.ClientService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		clientIDStr := vars["client_id"]

		clientID, err := strconv.Atoi(clientIDStr)
		if err != nil {
			http.Error(w, "invalid client_id", http.StatusBadRequest)
			return
		}

		logger.GetLogger().WithField("client_id", clientID).Info("Getting client employees")

		employees, err := service.GetClientEmployees(r.Context(), clientID)
		if err != nil {
			logger.GetLogger().WithError(err).WithField("client_id", clientID).Error("Failed to get client employees")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		// employees is ensured to be non-nil (empty array) by repository
		if err := json.NewEncoder(w).Encode(employees); err != nil {
			logger.GetLogger().WithError(err).Error("Failed to encode response")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}
}
