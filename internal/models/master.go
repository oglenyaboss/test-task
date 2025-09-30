package models

// Master представляет мастера
type Master struct {
	ID             int    `json:"id"`
	FullName       string `json:"full_name"`
	Specialization string `json:"specialization"`
	Salon          *Salon `json:"salon,omitempty"`
}

// SearchResult представляет результат поиска
type SearchResult struct {
	Query   string       `json:"query"`
	Results []SearchItem `json:"results"`
}

// SearchItem представляет элемент результата поиска
type SearchItem struct {
	Type           string   `json:"type"` // "salon" | "master" | "client"
	ID             int      `json:"id"`
	Name           string   `json:"name,omitempty"`
	Address        string   `json:"address,omitempty"`
	City           string   `json:"city,omitempty"`
	FullName       string   `json:"full_name,omitempty"`
	Specialization string   `json:"specialization,omitempty"`
	Masters        []Master `json:"masters,omitempty"`
	Salon          *Salon   `json:"salon,omitempty"`
	ShortAddress   string   `json:"short_address,omitempty"`
}
