package search

import (
	"context"
	"event-processing-system/internal/models"
	"event-processing-system/internal/repository"
)

// SearchService сервис для поиска
type SearchService struct {
	salonRepo  repository.SalonRepository
	masterRepo repository.MasterRepository
}

// NewSearchService создает новый сервис поиска
func NewSearchService(salonRepo repository.SalonRepository, masterRepo repository.MasterRepository) *SearchService {
	return &SearchService{
		salonRepo:  salonRepo,
		masterRepo: masterRepo,
	}
}

// Search выполняет поиск по салонам и мастерам
func (s *SearchService) Search(ctx context.Context, query string) (*models.SearchResult, error) {
	result := &models.SearchResult{
		Query:   query,
		Results: []models.SearchItem{},
	}

	// Поиск салонов
	salons, err := s.salonRepo.Search(ctx, query)
	if err == nil {
		for _, salon := range salons {
			item := models.SearchItem{
				Type:    "salon",
				ID:      salon.ID,
				Name:    salon.Name,
				Address: salon.Address,
				City:    salon.City,
				Masters: salon.Masters,
			}
			result.Results = append(result.Results, item)
		}
	}

	// Поиск мастеров
	masters, err := s.masterRepo.Search(ctx, query)
	if err == nil {
		for _, master := range masters {
			item := models.SearchItem{
				Type:           "master",
				ID:             master.ID,
				FullName:       master.FullName,
				Specialization: master.Specialization,
				Salon:          master.Salon,
			}
			result.Results = append(result.Results, item)
		}
	}

	return result, nil
}
