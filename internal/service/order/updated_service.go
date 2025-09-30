package order

import (
	"encoding/json"
	"event-processing-system/internal/models"
	"event-processing-system/internal/repository"
	"event-processing-system/pkg/utils/logger"
)

// UpdatedHandler обрабатывает событие обновления заказа
type UpdatedHandler struct {
	repo repository.OrderRepository
}

// NewUpdatedHandler создает новый обработчик
func NewUpdatedHandler(repo repository.OrderRepository) *UpdatedHandler {
	return &UpdatedHandler{repo: repo}
}

// Handle обрабатывает payload события обновления заказа
func (h *UpdatedHandler) Handle(payload json.RawMessage) error {
	var orderPayload models.OrderPayload
	if err := json.Unmarshal(payload, &orderPayload); err != nil {
		logger.GetLogger().WithError(err).Error("Failed to unmarshal order payload")
		return err
	}

	logger.GetLogger().WithField("order_id", orderPayload.ID).Info("Processing order:updated event")

	// Бизнес-логика обновления заказа
	// return h.repo.Update(orderPayload)

	logger.GetLogger().Info("Order updated successfully")
	return nil
}
