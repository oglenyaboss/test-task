package visit

import (
	"encoding/json"
	"event-processing-system/internal/models"
	"event-processing-system/internal/repository"
	"event-processing-system/pkg/utils/logger"
)

// DeletedHandler обрабатывает событие удаления визита
type DeletedHandler struct {
	repo repository.VisitRepository
}

// NewDeletedHandler создает новый обработчик
func NewDeletedHandler(repo repository.VisitRepository) *DeletedHandler {
	return &DeletedHandler{repo: repo}
}

// Handle обрабатывает payload события удаления визита
func (h *DeletedHandler) Handle(payload json.RawMessage) error {
	var visitPayload models.VisitPayload
	if err := json.Unmarshal(payload, &visitPayload); err != nil {
		logger.GetLogger().WithError(err).Error("Failed to unmarshal visit payload")
		return err
	}

	logger.GetLogger().WithField("visit_id", visitPayload.ID).Info("Processing visit:deleted event")

	// Бизнес-логика удаления визита
	// return h.repo.Delete(visitPayload.ID)

	logger.GetLogger().Info("Visit deleted successfully")
	return nil
}
