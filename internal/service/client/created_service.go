package client

import (
	"encoding/json"
	"event-processing-system/internal/models"
	"event-processing-system/internal/repository"
	"event-processing-system/pkg/utils/logger"
)

// CreatedHandler обрабатывает событие создания клиента
type CreatedHandler struct {
	repo repository.ClientRepository
}

// NewCreatedHandler создает новый обработчик
func NewCreatedHandler(repo repository.ClientRepository) *CreatedHandler {
	return &CreatedHandler{repo: repo}
}

// Handle обрабатывает payload события создания клиента
func (h *CreatedHandler) Handle(payload json.RawMessage) error {
	var clientPayload models.ClientPayload
	if err := json.Unmarshal(payload, &clientPayload); err != nil {
		logger.GetLogger().WithError(err).Error("Failed to unmarshal client payload")
		return err
	}

	logger.GetLogger().WithField("client_id", clientPayload.ID).Info("Processing client:created event")

	// Бизнес-логика создания клиента
	// В реальном приложении здесь была бы работа с БД
	// return h.repo.Create(clientPayload)

	// Пока просто логируем успех
	logger.GetLogger().Info("Client created successfully")
	return nil
}
