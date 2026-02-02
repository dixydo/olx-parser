package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"olx/models"

	"github.com/lib/pq"
)

var ErrDuplicate = errors.New("duplicate")

type AdRepository struct {
	db *sql.DB
}

func NewAdRepository(db *sql.DB) *AdRepository {
	return &AdRepository{db: db}
}

func (r *AdRepository) Create(ad *models.Ad) error {
	query := `
		INSERT INTO ads (filter_id, external_id, title, price, location, url)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, parsed_at, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		ad.FilterID,
		ad.ExternalID,
		ad.Title,
		ad.Price,
		ad.Location,
		ad.URL,
	).Scan(&ad.ID, &ad.ParsedAt, &ad.CreatedAt, &ad.UpdatedAt)

	if err != nil {
		// Check for unique constraint (duplicates)
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return ErrDuplicate
		}
		return fmt.Errorf("ad saving error: %w", err)
	}

	return nil
}

func (r *AdRepository) GetByFilterID(filterID int, limit int) ([]models.Ad, error) {
	query := `
		SELECT id, filter_id, external_id, title, price, location, url, parsed_at, created_at, updated_at
		FROM ads
		WHERE filter_id = $1
		ORDER BY parsed_at DESC
		LIMIT $2
	`

	rows, err := r.db.Query(query, filterID, limit)
	if err != nil {
		return nil, fmt.Errorf("error getting ads: %w", err)
	}
	defer rows.Close()

	var ads []models.Ad
	for rows.Next() {
		var ad models.Ad
		err := rows.Scan(
			&ad.ID,
			&ad.FilterID,
			&ad.ExternalID,
			&ad.Title,
			&ad.Price,
			&ad.Location,
			&ad.URL,
			&ad.ParsedAt,
			&ad.CreatedAt,
			&ad.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ad scanning error: %w", err)
		}
		ads = append(ads, ad)
	}

	return ads, nil
}

func (r *AdRepository) CountByFilterID(filterID int) (int, error) {
	query := `SELECT COUNT(*) FROM ads WHERE filter_id = $1`

	var count int
	err := r.db.QueryRow(query, filterID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("error counting ads: %w", err)
	}

	return count, nil
}

// Exists checks if an ad with this external_id exists for the filter
func (r *AdRepository) Exists(filterID int, externalID string) (bool, error) {
	query := `SELECT 1 FROM ads WHERE filter_id = $1 AND external_id = $2 LIMIT 1`
	var dummy int
	err := r.db.QueryRow(query, filterID, externalID).Scan(&dummy)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, fmt.Errorf("error checking ad existence: %w", err)
	}
	return true, nil
}
