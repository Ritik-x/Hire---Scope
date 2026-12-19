package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Ritik-x/HireScope/internal/models"
)

type CompanyRepository struct {
	db *pgxpool.Pool
}

func NewCompanyRepository(db *pgxpool.Pool) *CompanyRepository {
	return &CompanyRepository{
		db: db,
	}
}

func (r *CompanyRepository) Create(
	ctx context.Context,
	company models.Company,
) (int64, error) {
	query := `
		INSERT INTO companies (
			name, ats_provider, board_token, website, is_active
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	var id int64

	err := r.db.QueryRow(
		ctx,
		query,
		company.Name,
		company.ATSProvider,
		company.BoardToken,
		company.Website,
		company.IsActive,
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("create company: %w", err)
	}

	return id, nil
}

func (r *CompanyRepository) GetByID(
	ctx context.Context,
	id int64,
) (models.Company, error) {
	var company models.Company

	query := `
		SELECT id, name, ats_provider, board_token, website,
		       is_active, created_at, updated_at
		FROM companies
		WHERE id = $1
	`

	err := r.db.QueryRow(ctx, query, id).Scan(
		&company.ID,
		&company.Name,
		&company.ATSProvider,
		&company.BoardToken,
		&company.Website,
		&company.IsActive,
		&company.CreatedAt,
		&company.UpdatedAt,
	)

	if err != nil {
		return models.Company{}, fmt.Errorf("get company: %w", err)
	}

	return company, nil
}

func (r *CompanyRepository) ListActive(
	ctx context.Context,
) ([]models.Company, error) {
	query := `
		SELECT id, name, ats_provider, board_token, website,
		       is_active, created_at, updated_at
		FROM companies
		WHERE is_active = TRUE
		ORDER BY name ASC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list active companies: %w", err)
	}
	defer rows.Close()

	companies := make([]models.Company, 0)

	for rows.Next() {
		var company models.Company

		err := rows.Scan(
			&company.ID,
			&company.Name,
			&company.ATSProvider,
			&company.BoardToken,
			&company.Website,
			&company.IsActive,
			&company.CreatedAt,
			&company.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan company: %w", err)
		}

		companies = append(companies, company)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate companies: %w", err)
	}

	return companies, nil
}

func (r *CompanyRepository) UpdateStatus(
	ctx context.Context,
	id int64,
	isActive bool,
) error {
	query := `
		UPDATE companies
		SET is_active = $1,
		    updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.Exec(ctx, query, isActive, id)
	if err != nil {
		return fmt.Errorf("update company status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("company not found")
	}

	return nil
}
