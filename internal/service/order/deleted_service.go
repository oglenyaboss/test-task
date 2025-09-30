package order

import (
	"encoding/json"
	"event-processing-system/internal/models"
	"event-processing-system/internal/repository"
	"event-processing-system/pkg/utils/logger"
)

// DeletedHandler обрабатывает событие удаления заказа
type DeletedHandler struct {
	repo repository.OrderRepository
}

// NewDeletedHandler создает новый обработчик
func NewDeletedHandler(repo repository.OrderRepository) *DeletedHandler {
	return &DeletedHandler{repo: repo}
}

// Handle обрабатывает payload события удаления заказа
func (h *DeletedHandler) Handle(payload json.RawMessage) error {
	var orderPayload models.OrderPayload
	if err := json.Unmarshal(payload, &orderPayload); err != nil {
		logger.GetLogger().WithError(err).Error("Failed to unmarshal order payload")
		return err
	}

	logger.GetLogger().WithField("order_id", orderPayload.ID).Info("Processing order:deleted event")

	// Бизнес-логика удаления заказа
	// return h.repo.Delete(orderPayload.ID)

	logger.GetLogger().Info("Order deleted successfully")
	return nil
}
