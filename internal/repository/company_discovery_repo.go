package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Ritik-x/HireScope/internal/models"
)

// RegisterDiscovered inserts a discovered company without overwriting
// an existing company with the same ATS provider and board token.
func (r *CompanyRepository) RegisterDiscovered(
	ctx context.Context,
	company models.Company,
) (int64, bool, error) {
	var id int64

	err := r.db.QueryRow(ctx, `
		INSERT INTO companies (
			name,
			ats_provider,
			board_token,
			website,
			is_active
		)
		VALUES ($1, $2, $3, $4, TRUE)
		ON CONFLICT (ats_provider, board_token) DO NOTHING
		RETURNING id
	`,
		company.Name,
		company.ATSProvider,
		company.BoardToken,
		company.Website,
	).Scan(&id)

	if err == nil {
		return id, true, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, false, err
	}

	// The company already exists. Return its existing ID.
	err = r.db.QueryRow(ctx, `
		SELECT id
		FROM companies
		WHERE ats_provider = $1 AND board_token = $2
	`,
		company.ATSProvider,
		company.BoardToken,
	).Scan(&id)

	if err != nil {
		return 0, false, err
	}

	return id, false, nil
}
