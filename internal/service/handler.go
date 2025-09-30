package service

import "encoding/json"

// EventHandler интерфейс для обработчиков событий
type EventHandler interface {
	Handle(payload json.RawMessage) error
}
