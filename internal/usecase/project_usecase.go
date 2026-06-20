package usecase

import (
	"context"

	"github.com/google/uuid"

	"specforge/internal/domain"
)

type ProjectUsecase struct {
	repo ProjectRepository
}

func NewProjectUsecase(repo ProjectRepository) *ProjectUsecase {
	return &ProjectUsecase{repo: repo}
}

func (u *ProjectUsecase) Create(ctx context.Context, tenantID, ownerID, name, description string) (*domain.Project, error) {
	if name == "" {
		return nil, domain.ErrInvalidInput
	}
	p := &domain.Project{
		ID:          uuid.NewString(),
		TenantID:    tenantID,
		OwnerID:     ownerID,
		Name:        name,
		Description: description,
	}
	if err := u.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// Get delega a checagem de propriedade para a própria query do repositório
// (filtro por tenant_id) — mitigação primária contra IDOR.
func (u *ProjectUsecase) Get(ctx context.Context, tenantID, id string) (*domain.Project, error) {
	p, err := u.repo.FindByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, domain.ErrNotFound
	}
	return p, nil
}

func (u *ProjectUsecase) List(ctx context.Context, tenantID string) ([]*domain.Project, error) {
	return u.repo.ListByTenant(ctx, tenantID)
}
