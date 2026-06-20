package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"specforge/internal/adapter/http/dto"
	appmw "specforge/internal/adapter/http/middleware"
	"specforge/internal/domain"
	"specforge/internal/usecase"
)

type ProjectHandler struct {
	uc *usecase.ProjectUsecase
}

func NewProjectHandler(uc *usecase.ProjectUsecase) *ProjectHandler {
	return &ProjectHandler{uc: uc}
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, _ := appmw.FromContext(r.Context())

	var req dto.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := validate.Struct(req); err != nil {
		writeError(w, http.StatusBadRequest, "validation failed")
		return
	}

	project, err := h.uc.Create(r.Context(), claims.TenantID, claims.UserID, req.Name, req.Description)
	if err != nil {
		handleUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toProjectResponse(project))
}

func (h *ProjectHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, _ := appmw.FromContext(r.Context())
	id := chi.URLParam(r, "projectID")

	project, err := h.uc.Get(r.Context(), claims.TenantID, id)
	if err != nil {
		handleUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toProjectResponse(project))
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, _ := appmw.FromContext(r.Context())

	projects, err := h.uc.List(r.Context(), claims.TenantID)
	if err != nil {
		handleUsecaseError(w, err)
		return
	}

	res := make([]dto.ProjectResponse, 0, len(projects))
	for _, p := range projects {
		res = append(res, toProjectResponse(p))
	}
	writeJSON(w, http.StatusOK, res)
}

func toProjectResponse(p *domain.Project) dto.ProjectResponse {
	return dto.ProjectResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		CreatedAt:   p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
