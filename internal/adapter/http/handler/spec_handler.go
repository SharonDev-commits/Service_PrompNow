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

type SpecHandler struct {
	specUC     *usecase.SpecUsecase
	scaffoldUC *usecase.ScaffoldUsecase
}

func NewSpecHandler(specUC *usecase.SpecUsecase, scaffoldUC *usecase.ScaffoldUsecase) *SpecHandler {
	return &SpecHandler{specUC: specUC, scaffoldUC: scaffoldUC}
}

func (h *SpecHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, _ := appmw.FromContext(r.Context())
	projectID := chi.URLParam(r, "projectID")

	var req dto.CreateSpecRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := validate.Struct(req); err != nil {
		writeError(w, http.StatusBadRequest, "validation failed")
		return
	}

	spec, err := h.specUC.CreateSpecFromVibe(r.Context(), claims.TenantID, claims.UserID, projectID, req.RawInput)
	if err != nil {
		handleUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toSpecResponse(spec))
}

func (h *SpecHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, _ := appmw.FromContext(r.Context())
	id := chi.URLParam(r, "specID")

	spec, err := h.specUC.GetSpec(r.Context(), claims.TenantID, id)
	if err != nil {
		handleUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toSpecResponse(spec))
}

func (h *SpecHandler) Scaffold(w http.ResponseWriter, r *http.Request) {
	claims, _ := appmw.FromContext(r.Context())
	id := chi.URLParam(r, "specID")

	stateMD, roadmapMD, err := h.scaffoldUC.GenerateControlFiles(r.Context(), claims.TenantID, id)
	if err != nil {
		handleUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.ScaffoldResponse{StateMD: stateMD, RoadmapMD: roadmapMD})
}

func toSpecResponse(s *domain.Spec) dto.SpecResponse {
	return dto.SpecResponse{
		ID:           s.ID,
		ProjectID:    s.ProjectID,
		Status:       string(s.Status),
		Architecture: s.Architecture,
		StackJSON:    s.StackJSON,
		CreatedAt:    s.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
