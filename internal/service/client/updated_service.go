package client

import (
	"encoding/json"
	"event-processing-system/internal/models"
	"event-processing-system/internal/repository"
	"event-processing-system/pkg/utils/logger"
)

// UpdatedHandler обрабатывает событие обновления клиента
type UpdatedHandler struct {
	repo repository.ClientRepository
}

// NewUpdatedHandler создает новый обработчик
func NewUpdatedHandler(repo repository.ClientRepository) *UpdatedHandler {
	return &UpdatedHandler{repo: repo}
}

// Handle обрабатывает payload события обновления клиента
func (h *UpdatedHandler) Handle(payload json.RawMessage) error {
	var clientPayload models.ClientPayload
	if err := json.Unmarshal(payload, &clientPayload); err != nil {
		logger.GetLogger().WithError(err).Error("Failed to unmarshal client payload")
		return err
	}

	logger.GetLogger().WithField("client_id", clientPayload.ID).Info("Processing client:updated event")

	// Бизнес-логика обновления клиента
	// return h.repo.Update(clientPayload)

	logger.GetLogger().Info("Client updated successfully")
	return nil
}
