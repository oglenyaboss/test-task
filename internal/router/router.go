package router

import (
	"encoding/json"
	"event-processing-system/internal/service"
	"fmt"
	"sync"
)

// Router маршрутизирует события к соответствующим обработчикам
type Router struct {
	handlers map[string]service.EventHandler
	mu       sync.RWMutex
}

// NewRouter создает новый роутер событий
func NewRouter() *Router {
	return &Router{
		handlers: make(map[string]service.EventHandler),
	}
}

// RegisterHandler регистрирует обработчик для комбинации entity:event
func (r *Router) RegisterHandler(key string, handler service.EventHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handlers[key] = handler
}

// GetHandler возвращает обработчик для указанной комбинации entity и event
func (r *Router) GetHandler(entity, event string) (service.EventHandler, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	key := fmt.Sprintf("%s:%s", entity, event)
	handler, exists := r.handlers[key]
	if !exists {
		return nil, fmt.Errorf("handler not found for %s", key)
	}
	return handler, nil
}

// Handle обрабатывает событие
func (r *Router) Handle(entity, event string, payload json.RawMessage) error {
	handler, err := r.GetHandler(entity, event)
	if err != nil {
		return err
	}
	return handler.Handle(payload)
}
