package clientservice

import (
	"context"
	"event-processing-system/internal/models"
	"event-processing-system/internal/repository"
)

// ClientService сервис для работы с клиентами
type ClientService struct {
	clientRepo repository.ClientRepository
}

// NewClientService создает новый сервис клиентов
func NewClientService(clientRepo repository.ClientRepository) *ClientService {
	return &ClientService{
		clientRepo: clientRepo,
	}
}

// GetClientDetails получает детали клиента с событиями
func (s *ClientService) GetClientDetails(ctx context.Context, clientID int) (*models.ClientDetails, error) {
	client, err := s.clientRepo.GetByID(ctx, clientID)
	if err != nil {
		return nil, err
	}

	events, err := s.clientRepo.GetEvents(ctx, clientID)
	if err != nil {
		return nil, err
	}

	return &models.ClientDetails{
		Client: *client,
		Events: events,
	}, nil
}

// GetClientEmployees получает сотрудников клиента
func (s *ClientService) GetClientEmployees(ctx context.Context, clientID int) ([]models.Employee, error) {
	return s.clientRepo.GetEmployees(ctx, clientID)
}
