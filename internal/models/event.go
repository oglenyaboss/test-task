package models

import (
	"encoding/json"
	"time"
)

// Event представляет входящее событие
type Event struct {
	Entity  string          `json:"entity" validate:"required,oneof=client order visit"`
	Event   string          `json:"event" validate:"required,oneof=created updated deleted"`
	Payload json.RawMessage `json:"payload" validate:"required"`
}

// EventResponse представляет ответ на обработку события
type EventResponse struct {
	Status   string `json:"status"`
	Message  string `json:"message"`
	EventKey string `json:"event_key"`
}

// EventInfo представляет информацию о событии для клиента
type EventInfo struct {
	ID        int       `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	CreatedBy User      `json:"created_by"`
	Title     string    `json:"title"`
	Comment   string    `json:"comment"`
	Changes   string    `json:"changes"`
}

// User представляет пользователя системы
type User struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}
