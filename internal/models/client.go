package models

// Client представляет клиента (компанию/салон)
type Client struct {
	ID           int     `json:"id"`
	City         string  `json:"city"`
	Owners       []User  `json:"owners"`
	Curator      User    `json:"curator"`
	Manager      User    `json:"manager"`
	FullAddress  string  `json:"full_address"`
	ShortAddress string  `json:"short_address"`
	ChairsCount  int     `json:"chairs_count"`
}

// ClientPayload представляет payload для событий клиента
type ClientPayload struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// ClientDetails представляет детальную информацию о клиенте с событиями
type ClientDetails struct {
	Client Client      `json:"client"`
	Events []EventInfo `json:"events"`
}

// Employee представляет сотрудника клиента
type Employee struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}
