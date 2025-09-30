package repository

import (
	"context"
	"errors"
	"event-processing-system/internal/models"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ClientRepository интерфейс для работы с клиентами
type ClientRepository interface {
	GetByID(ctx context.Context, id int) (*models.Client, error)
	GetEmployees(ctx context.Context, clientID int) ([]models.Employee, error)
	GetEvents(ctx context.Context, clientID int) ([]models.EventInfo, error)
}

// ClientRepo реализация репозитория клиентов
type ClientRepo struct {
	db *pgxpool.Pool
}

// NewClientRepository создает новый репозиторий клиентов
func NewClientRepository(db *pgxpool.Pool) ClientRepository {
	return &ClientRepo{db: db}
}

// ErrNotFound возвращается когда запись не найдена
var ErrNotFound = errors.New("not found")

// GetByID получает клиента по ID
func (r *ClientRepo) GetByID(ctx context.Context, id int) (*models.Client, error) {
	query := `
		SELECT c.id, c.city, c.full_address, c.short_address, c.chairs_count,
		       cu.id as curator_id, cu.name as curator_name, cu.avatar_url as curator_avatar,
		       m.id as manager_id, m.name as manager_name, m.avatar_url as manager_avatar
		FROM clients c
		LEFT JOIN users cu ON c.curator_id = cu.id
		LEFT JOIN users m ON c.manager_id = m.id
		WHERE c.id = $1
	`

	var client models.Client
	var curator models.User
	var manager models.User

	err := r.db.QueryRow(ctx, query, id).Scan(
		&client.ID, &client.City, &client.FullAddress, &client.ShortAddress, &client.ChairsCount,
		&curator.ID, &curator.Name, &curator.AvatarURL,
		&manager.ID, &manager.Name, &manager.AvatarURL,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get client: %w", err)
	}

	client.Curator = curator
	client.Manager = manager

	// Получаем владельцев
	ownersQuery := `
		SELECT u.id, u.name, u.avatar_url
		FROM users u
		INNER JOIN client_owners co ON u.id = co.user_id
		WHERE co.client_id = $1
	`

	rows, err := r.db.Query(ctx, ownersQuery, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get owners: %w", err)
	}
	defer rows.Close()

	var owners []models.User
	for rows.Next() {
		var owner models.User
		if err := rows.Scan(&owner.ID, &owner.Name, &owner.AvatarURL); err != nil {
			return nil, fmt.Errorf("failed to scan owner: %w", err)
		}
		owners = append(owners, owner)
	}

	client.Owners = owners

	return &client, nil
}

// GetEmployees получает сотрудников клиента
func (r *ClientRepo) GetEmployees(ctx context.Context, clientID int) ([]models.Employee, error) {
	query := `
		SELECT id, name, avatar_url
		FROM employees
		WHERE client_id = $1
	`

	rows, err := r.db.Query(ctx, query, clientID)
	if err != nil {
		return nil, fmt.Errorf("failed to get employees: %w", err)
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var employee models.Employee
		if err := rows.Scan(&employee.ID, &employee.Name, &employee.AvatarURL); err != nil {
			return nil, fmt.Errorf("failed to scan employee: %w", err)
		}
		employees = append(employees, employee)
	}

	// ensure we return empty slice instead of nil when no employees
	if employees == nil {
		employees = make([]models.Employee, 0)
	}

	return employees, nil
}

// GetEvents получает события клиента
func (r *ClientRepo) GetEvents(ctx context.Context, clientID int) ([]models.EventInfo, error) {
	query := `
		SELECT e.id, e.created_at, e.title, e.comment, e.changes,
		       u.id as user_id, u.name as user_name, u.avatar_url as user_avatar
		FROM events e
		LEFT JOIN users u ON e.created_by_id = u.id
		WHERE e.client_id = $1
		ORDER BY e.created_at DESC
	`

	rows, err := r.db.Query(ctx, query, clientID)
	if err != nil {
		return nil, fmt.Errorf("failed to get events: %w", err)
	}
	defer rows.Close()

	var events []models.EventInfo
	for rows.Next() {
		var event models.EventInfo
		var user models.User
		if err := rows.Scan(
			&event.ID, &event.CreatedAt, &event.Title, &event.Comment, &event.Changes,
			&user.ID, &user.Name, &user.AvatarURL,
		); err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		event.CreatedBy = user
		events = append(events, event)
	}

	return events, nil
}
