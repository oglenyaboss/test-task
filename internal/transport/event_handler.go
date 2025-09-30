package transport

import (
	"encoding/json"
	"event-processing-system/internal/models"
	"event-processing-system/internal/router"
	"event-processing-system/pkg/utils/logger"
	"event-processing-system/pkg/utils/validator"
	"net/http"
)

// HandleEvent обрабатывает события (POST/PUT/DELETE /api/events)
func HandleEvent(eventRouter *router.Router) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var event models.Event

		// Парсинг тела запроса
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			logger.GetLogger().WithError(err).Error("Failed to decode request body")
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		// Валидация
		// Проверка, есть ли обработчик для этого события — если нет, вернуть "unknown event"
		if _, err := eventRouter.GetHandler(event.Entity, event.Event); err != nil {
			logger.GetLogger().WithError(err).Error("Validation failed or handler not found")
			http.Error(w, "unknown event", http.StatusBadRequest)
			return
		}

		// Валидация данных события (теги validate в модели)
		if err := validator.Validate(&event); err != nil {
			logger.GetLogger().WithError(err).Error("Validation failed")
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Формирование ключа: entity:event
		eventKey := event.Entity + ":" + event.Event
		logger.GetLogger().WithField("event_key", eventKey).Info("Processing event")

		// Обработка события
		if err := eventRouter.Handle(event.Entity, event.Event, event.Payload); err != nil {
			logger.GetLogger().WithError(err).Error("Failed to handle event")
			response := models.EventResponse{
				Status:   "error",
				Message:  err.Error(),
				EventKey: eventKey,
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(response)
			return
		}

		// Успешный ответ
		response := models.EventResponse{
			Status:   "success",
			Message:  "Event processed successfully",
			EventKey: eventKey,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			logger.GetLogger().WithError(err).Error("Failed to encode response")
		}
	}
}
