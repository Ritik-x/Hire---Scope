package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/Ritik-x/HireScope/internal/models"
)

type CompanyStore interface {
	Create(ctx context.Context, company models.Company) (int64, error)
	GetByID(ctx context.Context, id int64) (models.Company, error)
	ListActive(ctx context.Context) ([]models.Company, error)
	UpdateStatus(ctx context.Context, id int64, isActive bool) error
}

type CompanyService struct {
	repo CompanyStore
}

func NewCompanyService(repo CompanyStore) *CompanyService {
	return &CompanyService{
		repo: repo,
	}
}

func (s *CompanyService) Create(
	ctx context.Context,
	company models.Company,
) (int64, error) {
	company.Name = strings.TrimSpace(company.Name)
	company.ATSProvider = strings.ToLower(
		strings.TrimSpace(company.ATSProvider),
	)
	company.BoardToken = strings.TrimSpace(company.BoardToken)
	company.Website = strings.TrimSpace(company.Website)

	if company.Name == "" {
		return 0, fmt.Errorf("company name is required")
	}

	if company.BoardToken == "" {
		return 0, fmt.Errorf("board token is required")
	}

	if company.ATSProvider != "greenhouse" &&
		company.ATSProvider != "lever" {
		return 0, fmt.Errorf("unsupported ATS provider: %s", company.ATSProvider)
	}

	// Newly registered companies are active by default.
	company.IsActive = true

	id, err := s.repo.Create(ctx, company)
	if err != nil {
		return 0, fmt.Errorf("register company: %w", err)
	}

	return id, nil
}

func (s *CompanyService) GetByID(
	ctx context.Context,
	id int64,
) (models.Company, error) {
	if id <= 0 {
		return models.Company{}, fmt.Errorf("invalid company ID")
	}

	return s.repo.GetByID(ctx, id)
}

func (s *CompanyService) ListActive(
	ctx context.Context,
) ([]models.Company, error) {
	return s.repo.ListActive(ctx)
}

func (s *CompanyService) UpdateStatus(
	ctx context.Context,
	id int64,
	isActive bool,
) error {
	if id <= 0 {
		return fmt.Errorf("invalid company ID")
	}

	return s.repo.UpdateStatus(ctx, id, isActive)
}
