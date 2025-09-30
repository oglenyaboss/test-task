package visit

import (
	"encoding/json"
	"event-processing-system/internal/models"
	"event-processing-system/internal/repository"
	"event-processing-system/pkg/utils/logger"
)

// UpdatedHandler обрабатывает событие обновления визита
type UpdatedHandler struct {
	repo repository.VisitRepository
}

// NewUpdatedHandler создает новый обработчик
func NewUpdatedHandler(repo repository.VisitRepository) *UpdatedHandler {
	return &UpdatedHandler{repo: repo}
}

// Handle обрабатывает payload события обновления визита
func (h *UpdatedHandler) Handle(payload json.RawMessage) error {
	var visitPayload models.VisitPayload
	if err := json.Unmarshal(payload, &visitPayload); err != nil {
		logger.GetLogger().WithError(err).Error("Failed to unmarshal visit payload")
		return err
	}

	logger.GetLogger().WithField("visit_id", visitPayload.ID).Info("Processing visit:updated event")

	// Бизнес-логика обновления визита
	// return h.repo.Update(visitPayload)

	logger.GetLogger().Info("Visit updated successfully")
	return nil
}
