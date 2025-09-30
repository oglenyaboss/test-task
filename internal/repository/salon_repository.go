package repository

import (
	"context"
	"event-processing-system/internal/models"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SalonRepository интерфейс для работы с салонами
type SalonRepository interface {
	Search(ctx context.Context, query string) ([]models.Salon, error)
}

// SalonRepo реализация репозитория салонов
type SalonRepo struct {
	db *pgxpool.Pool
}

// NewSalonRepository создает новый репозиторий салонов
func NewSalonRepository(db *pgxpool.Pool) SalonRepository {
	return &SalonRepo{db: db}
}

// Search выполняет поиск салонов с мастерами
func (r *SalonRepo) Search(ctx context.Context, searchQuery string) ([]models.Salon, error) {
	query := `
		SELECT DISTINCT s.id, s.name, s.address, s.city
		FROM salons s
		WHERE LOWER(s.name) LIKE LOWER($1)
		   OR LOWER(s.address) LIKE LOWER($1)
		   OR LOWER(s.city) LIKE LOWER($1)
	`

	searchPattern := "%" + searchQuery + "%"
	rows, err := r.db.Query(ctx, query, searchPattern)
	if err != nil {
		return nil, fmt.Errorf("failed to search salons: %w", err)
	}
	defer rows.Close()

	var salons []models.Salon
	salonMap := make(map[int]*models.Salon)

	for rows.Next() {
		var salon models.Salon
		if err := rows.Scan(&salon.ID, &salon.Name, &salon.Address, &salon.City); err != nil {
			return nil, fmt.Errorf("failed to scan salon: %w", err)
		}
		salonMap[salon.ID] = &salon
		salons = append(salons, salon)
	}

	// Загружаем мастеров для найденных салонов
	if len(salons) > 0 {
		for i := range salons {
			mastersQuery := `
				SELECT id, full_name, specialization
				FROM masters
				WHERE salon_id = $1
			`
			masterRows, err := r.db.Query(ctx, mastersQuery, salons[i].ID)
			if err != nil {
				continue
			}

			var masters []models.Master
			for masterRows.Next() {
				var master models.Master
				if err := masterRows.Scan(&master.ID, &master.FullName, &master.Specialization); err != nil {
					continue
				}
				masters = append(masters, master)
			}
			masterRows.Close()
			salons[i].Masters = masters
		}
	}

	return salons, nil
}
