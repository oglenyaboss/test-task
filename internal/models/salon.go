package models

// Salon представляет салон
type Salon struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	Address string   `json:"address"`
	City    string   `json:"city"`
	Masters []Master `json:"masters,omitempty"`
}
