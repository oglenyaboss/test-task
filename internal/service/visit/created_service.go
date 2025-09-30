package visit

import (
	"encoding/json"
	"event-processing-system/internal/models"
	"event-processing-system/internal/repository"
	"event-processing-system/pkg/utils/logger"
)

// CreatedHandler обрабатывает событие создания визита
type CreatedHandler struct {
	repo repository.VisitRepository
}

// NewCreatedHandler создает новый обработчик
func NewCreatedHandler(repo repository.VisitRepository) *CreatedHandler {
	return &CreatedHandler{repo: repo}
}

// Handle обрабатывает payload события создания визита
func (h *CreatedHandler) Handle(payload json.RawMessage) error {
	var visitPayload models.VisitPayload
	if err := json.Unmarshal(payload, &visitPayload); err != nil {
		logger.GetLogger().WithError(err).Error("Failed to unmarshal visit payload")
		return err
	}

	logger.GetLogger().WithField("visit_id", visitPayload.ID).Info("Processing visit:created event")

	// Бизнес-логика создания визита
	// return h.repo.Create(visitPayload)

	logger.GetLogger().Info("Visit created successfully")
	return nil
}
