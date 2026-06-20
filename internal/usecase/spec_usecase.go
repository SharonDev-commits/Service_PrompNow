package usecase

import (
	"context"

	"github.com/google/uuid"

	"specforge/internal/domain"
)

type SpecUsecase struct {
	specRepo    SpecRepository
	projectRepo ProjectRepository
	cache       CacheRepository
	ai          AIAdapter
}

func NewSpecUsecase(specRepo SpecRepository, projectRepo ProjectRepository, cache CacheRepository, aiAdapter AIAdapter) *SpecUsecase {
	return &SpecUsecase{specRepo: specRepo, projectRepo: projectRepo, cache: cache, ai: aiAdapter}
}

// CreateSpecFromVibe orquestra a tradução de uma ideia em linguagem natural
// para uma especificação técnica estruturada. Valida antes a propriedade do
// projeto (mitigação IDOR) e só então persiste o resultado.
func (u *SpecUsecase) CreateSpecFromVibe(ctx context.Context, tenantID, userID, projectID, rawInput string) (*domain.Spec, error) {
	project, err := u.projectRepo.FindByID(ctx, tenantID, projectID)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, domain.ErrNotFound
	}

	spec, err := u.ai.TranslateVibeToSpec(ctx, rawInput)
	if err != nil {
		return nil, err
	}

	spec.ID = uuid.NewString()
	spec.TenantID = tenantID
	spec.ProjectID = project.ID

	if err := u.specRepo.Create(ctx, spec); err != nil {
		return nil, err
	}
	return spec, nil
}

func (u *SpecUsecase) GetSpec(ctx context.Context, tenantID, id string) (*domain.Spec, error) {
	spec, err := u.specRepo.FindByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if spec == nil {
		return nil, domain.ErrNotFound
	}
	return spec, nil
}
