package usecase

import (
	"context"
	"fmt"
	"strings"

	"specforge/internal/domain"
)

type ScaffoldUsecase struct {
	specRepo SpecRepository
}

func NewScaffoldUsecase(specRepo SpecRepository) *ScaffoldUsecase {
	return &ScaffoldUsecase{specRepo: specRepo}
}

// GenerateControlFiles retorna o conteúdo (não grava em disco) dos arquivos
// STATE.md e .planning/ROADMAP.md que alimentam motores de execução
// autônomos de IA, derivados dos Workstreams da Spec. A gravação física é
// responsabilidade de um adapter de saída dedicado (storage/git), fora do
// escopo desta usecase.
func (u *ScaffoldUsecase) GenerateControlFiles(ctx context.Context, tenantID, specID string) (stateMD, roadmapMD string, err error) {
	spec, err := u.specRepo.FindByID(ctx, tenantID, specID)
	if err != nil {
		return "", "", err
	}
	if spec == nil {
		return "", "", domain.ErrNotFound
	}

	return renderState(spec), renderRoadmap(spec), nil
}

func renderState(spec *domain.Spec) string {
	return fmt.Sprintf("# STATE\n\nspec_id: %s\nstatus: %s\narchitecture: %s\n", spec.ID, spec.Status, spec.Architecture)
}

func renderRoadmap(spec *domain.Spec) string {
	var b strings.Builder
	b.WriteString("# ROADMAP\n\n")
	for i, ws := range spec.Workstreams {
		fmt.Fprintf(&b, "%d. [%s] %s\n", i+1, ws.Status, ws.Title)
	}
	return b.String()
}
