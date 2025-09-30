package repository

import (
	"context"
	"event-processing-system/internal/models"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// MasterRepository интерфейс для работы с мастерами
type MasterRepository interface {
	Search(ctx context.Context, query string) ([]models.Master, error)
}

// MasterRepo реализация репозитория мастеров
type MasterRepo struct {
	db *pgxpool.Pool
}

// NewMasterRepository создает новый репозиторий мастеров
func NewMasterRepository(db *pgxpool.Pool) MasterRepository {
	return &MasterRepo{db: db}
}

// Search выполняет поиск мастеров с салонами
func (r *MasterRepo) Search(ctx context.Context, searchQuery string) ([]models.Master, error) {
	query := `
		SELECT m.id, m.full_name, m.specialization,
		       s.id as salon_id, s.name as salon_name, s.address as salon_address, s.city as salon_city
		FROM masters m
		JOIN salons s ON m.salon_id = s.id
		WHERE LOWER(m.full_name) LIKE LOWER($1)
		   OR LOWER(m.specialization) LIKE LOWER($1)
	`

	searchPattern := "%" + searchQuery + "%"
	rows, err := r.db.Query(ctx, query, searchPattern)
	if err != nil {
		return nil, fmt.Errorf("failed to search masters: %w", err)
	}
	defer rows.Close()

	var masters []models.Master
	for rows.Next() {
		var master models.Master
		var salon models.Salon

		if err := rows.Scan(
			&master.ID, &master.FullName, &master.Specialization,
			&salon.ID, &salon.Name, &salon.Address, &salon.City,
		); err != nil {
			return nil, fmt.Errorf("failed to scan master: %w", err)
		}

		master.Salon = &salon
		masters = append(masters, master)
	}

	return masters, nil
}
