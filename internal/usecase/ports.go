package usecase

import (
	"context"

	"specforge/internal/domain"
)

// Ports (interfaces) que o usecase depende de forma abstrata. Os adapters
// (postgres, redis, ai) implementam estes contratos — é isso que garante a
// inversão de dependência da Clean Architecture.

type ProjectRepository interface {
	Create(ctx context.Context, p *domain.Project) error
	FindByID(ctx context.Context, tenantID, id string) (*domain.Project, error)
	ListByTenant(ctx context.Context, tenantID string) ([]*domain.Project, error)
}

type SpecRepository interface {
	Create(ctx context.Context, s *domain.Spec) error
	FindByID(ctx context.Context, tenantID, id string) (*domain.Spec, error)
	Update(ctx context.Context, s *domain.Spec) error
}

type CacheRepository interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttlSeconds int) error
	Incr(ctx context.Context, key string) (int64, error)
}

type AIAdapter interface {
	TranslateVibeToSpec(ctx context.Context, rawInput string) (*domain.Spec, error)
}
