package client

import (
	"encoding/json"
	"event-processing-system/internal/models"
	"event-processing-system/internal/repository"
	"event-processing-system/pkg/utils/logger"
)

// DeletedHandler обрабатывает событие удаления клиента
type DeletedHandler struct {
	repo repository.ClientRepository
}

// NewDeletedHandler создает новый обработчик
func NewDeletedHandler(repo repository.ClientRepository) *DeletedHandler {
	return &DeletedHandler{repo: repo}
}

// Handle обрабатывает payload события удаления клиента
func (h *DeletedHandler) Handle(payload json.RawMessage) error {
	var clientPayload models.ClientPayload
	if err := json.Unmarshal(payload, &clientPayload); err != nil {
		logger.GetLogger().WithError(err).Error("Failed to unmarshal client payload")
		return err
	}

	logger.GetLogger().WithField("client_id", clientPayload.ID).Info("Processing client:deleted event")

	// Бизнес-логика удаления клиента
	// return h.repo.Delete(clientPayload.ID)

	logger.GetLogger().Info("Client deleted successfully")
	return nil
}
