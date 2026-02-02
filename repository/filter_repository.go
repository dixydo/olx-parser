package repository

import (
	"database/sql"
	"fmt"

	"olx/models"

	"github.com/lib/pq"
)

type FilterRepository struct {
	db *sql.DB
}

func NewFilterRepository(db *sql.DB) *FilterRepository {
	return &FilterRepository{db: db}
}

func (r *FilterRepository) Create(filter *models.Filter) error {
	query := `
		INSERT INTO filters (name, url, keywords, location, max_pages, refresh_time)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at, refresh_time, refreshed_at
	`

	err := r.db.QueryRow(
		query,
		filter.Name,
		filter.URL,
		pq.Array(filter.Keywords),
		filter.Location,
		filter.MaxPages,
		filter.RefreshTime,
	).Scan(&filter.ID, &filter.CreatedAt, &filter.UpdatedAt, &filter.RefreshTime, &filter.RefreshedAt)

	if err != nil {
		return fmt.Errorf("filter creation error: %w", err)
	}

	return nil
}

func (r *FilterRepository) GetByID(id int) (*models.Filter, error) {
	query := `
		SELECT id, name, url, keywords, location, max_pages, refresh_time, refreshed_at, created_at, updated_at
		FROM filters
		WHERE id = $1
	`

	filter := &models.Filter{}
	err := r.db.QueryRow(query, id).Scan(
		&filter.ID,
		&filter.Name,
		&filter.URL,
		pq.Array(&filter.Keywords),
		&filter.Location,
		&filter.MaxPages,
		&filter.RefreshTime,
		&filter.RefreshedAt,
		&filter.CreatedAt,
		&filter.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("фільтр не знайдено")
		}
		return nil, fmt.Errorf("помилка отримання фільтра: %w", err)
	}

	return filter, nil
}

func (r *FilterRepository) GetByName(name string) (*models.Filter, error) {
	query := `
		SELECT id, name, url, keywords, location, max_pages, refresh_time, refreshed_at, created_at, updated_at
		FROM filters
		WHERE name = $1
	`

	filter := &models.Filter{}
	err := r.db.QueryRow(query, name).Scan(
		&filter.ID,
		&filter.Name,
		&filter.URL,
		pq.Array(&filter.Keywords),
		&filter.Location,
		&filter.MaxPages,
		&filter.RefreshTime,
		&filter.RefreshedAt,
		&filter.CreatedAt,
		&filter.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("filter not found")
		}
		return nil, fmt.Errorf("error getting filter: %w", err)
	}

	return filter, nil
}

func (r *FilterRepository) List() ([]models.Filter, error) {
	query := `
		SELECT id, name, url, keywords, location, max_pages, refresh_time, refreshed_at, created_at, updated_at
		FROM filters
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error getting filters list: %w", err)
	}
	defer rows.Close()

	var filters []models.Filter
	for rows.Next() {
		var filter models.Filter
		err := rows.Scan(
			&filter.ID,
			&filter.Name,
			&filter.URL,
			pq.Array(&filter.Keywords),
			&filter.Location,
			&filter.MaxPages,
			&filter.RefreshTime,
			&filter.RefreshedAt,
			&filter.CreatedAt,
			&filter.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("filter scanning error: %w", err)
		}
		filters = append(filters, filter)
	}

	return filters, nil
}

func (r *FilterRepository) Delete(id int) error {
	query := `DELETE FROM filters WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("filter deletion error: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("result check error: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("filter not found")
	}

	return nil
}

// UpdateRefreshedAt sets refreshed_at to current time for the filter
func (r *FilterRepository) UpdateRefreshedAt(id int) error {
	query := `UPDATE filters SET refreshed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $1`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error updating refreshed_at: %w", err)
	}
	return nil
}
