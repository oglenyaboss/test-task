package order

import (
	"encoding/json"
	"event-processing-system/internal/models"
	"event-processing-system/internal/repository"
	"event-processing-system/pkg/utils/logger"
)

// CreatedHandler обрабатывает событие создания заказа
type CreatedHandler struct {
	repo repository.OrderRepository
}

// NewCreatedHandler создает новый обработчик
func NewCreatedHandler(repo repository.OrderRepository) *CreatedHandler {
	return &CreatedHandler{repo: repo}
}

// Handle обрабатывает payload события создания заказа
func (h *CreatedHandler) Handle(payload json.RawMessage) error {
	var orderPayload models.OrderPayload
	if err := json.Unmarshal(payload, &orderPayload); err != nil {
		logger.GetLogger().WithError(err).Error("Failed to unmarshal order payload")
		return err
	}

	logger.GetLogger().WithField("order_id", orderPayload.ID).Info("Processing order:created event")

	// Бизнес-логика создания заказа
	// return h.repo.Create(orderPayload)

	logger.GetLogger().Info("Order created successfully")
	return nil
}
