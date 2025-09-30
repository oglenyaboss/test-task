package models

import "time"

// Visit представляет визит
type Visit struct {
	ID        int       `json:"id"`
	ClientID  int       `json:"client_id"`
	MasterID  int       `json:"master_id"`
	VisitDate string    `json:"visit_date"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// VisitPayload представляет payload для событий визита
type VisitPayload struct {
	ID        string `json:"id"`
	ClientID  string `json:"client_id"`
	MasterID  string `json:"master_id"`
	VisitDate string `json:"visit_date"`
	Status    string `json:"status"`
}
