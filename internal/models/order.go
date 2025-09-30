package models

import "time"

// Order представляет заказ
type Order struct {
	ID          int       `json:"id"`
	ClientID    int       `json:"client_id"`
	Status      string    `json:"status"`
	TotalAmount float64   `json:"total_amount"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// OrderPayload представляет payload для событий заказа
type OrderPayload struct {
	ID          string  `json:"id"`
	ClientID    string  `json:"client_id"`
	Status      string  `json:"status"`
	TotalAmount float64 `json:"total_amount"`
}
