package postgres

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"specforge/internal/domain"
)

type SpecRepository struct {
	db *gorm.DB
}

func NewSpecRepository(db *gorm.DB) *SpecRepository {
	return &SpecRepository{db: db}
}

func (r *SpecRepository) Create(ctx context.Context, s *domain.Spec) error {
	return r.db.WithContext(ctx).Create(fromSpecDomain(s)).Error
}

// FindByID, assim como em ProjectRepository, sempre escopa por tenant_id.
func (r *SpecRepository) FindByID(ctx context.Context, tenantID, id string) (*domain.Spec, error) {
	var model SpecModel
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return model.toDomain(), nil
}

func (r *SpecRepository) Update(ctx context.Context, s *domain.Spec) error {
	return r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", s.TenantID, s.ID).
		Save(fromSpecDomain(s)).Error
}

func (m *SpecModel) toDomain() *domain.Spec {
	return &domain.Spec{
		ID: m.ID, TenantID: m.TenantID, ProjectID: m.ProjectID,
		RawInput: m.RawInput, Architecture: m.Architecture, StackJSON: m.StackJSON,
		Status:    domain.SpecStatus(m.Status),
		CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
}

func fromSpecDomain(s *domain.Spec) *SpecModel {
	return &SpecModel{
		ID: s.ID, TenantID: s.TenantID, ProjectID: s.ProjectID,
		RawInput: s.RawInput, Architecture: s.Architecture, StackJSON: s.StackJSON,
		Status: string(s.Status),
	}
}
