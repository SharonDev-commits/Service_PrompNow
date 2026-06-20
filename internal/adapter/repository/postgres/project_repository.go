package postgres

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"specforge/internal/domain"
)

type ProjectRepository struct {
	db *gorm.DB
}

func NewProjectRepository(db *gorm.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func (r *ProjectRepository) Create(ctx context.Context, p *domain.Project) error {
	return r.db.WithContext(ctx).Create(fromProjectDomain(p)).Error
}

// FindByID SEMPRE filtra por tenant_id na própria query — nunca confia
// apenas no ID do recurso (mitigação IDOR). Parâmetros são ligados via
// placeholders do GORM, nunca concatenados em string (mitigação SQLi).
func (r *ProjectRepository) FindByID(ctx context.Context, tenantID, id string) (*domain.Project, error) {
	var model ProjectModel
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

func (r *ProjectRepository) ListByTenant(ctx context.Context, tenantID string) ([]*domain.Project, error) {
	var models []ProjectModel
	if err := r.db.WithContext(ctx).Where("tenant_id = ?", tenantID).Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]*domain.Project, 0, len(models))
	for i := range models {
		out = append(out, models[i].toDomain())
	}
	return out, nil
}

func (m *ProjectModel) toDomain() *domain.Project {
	return &domain.Project{
		ID: m.ID, TenantID: m.TenantID, OwnerID: m.OwnerID,
		Name: m.Name, Description: m.Description,
		CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
}

func fromProjectDomain(p *domain.Project) *ProjectModel {
	return &ProjectModel{
		ID: p.ID, TenantID: p.TenantID, OwnerID: p.OwnerID,
		Name: p.Name, Description: p.Description,
	}
}
