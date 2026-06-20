package httpadapter

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"specforge/internal/adapter/http/handler"
	appmw "specforge/internal/adapter/http/middleware"
	"specforge/internal/usecase"
)

type Dependencies struct {
	ProjectUC  *usecase.ProjectUsecase
	SpecUC     *usecase.SpecUsecase
	ScaffoldUC *usecase.ScaffoldUsecase
	JWTSecret  []byte
	Cache      usecase.CacheRepository
}

// NewRouter monta a árvore de rotas com a pipeline de segurança obrigatória:
// RequestID -> Recoverer -> Timeout -> Sanitize -> RateLimit para todas as
// rotas, e Authenticate -> RequireRole para as rotas protegidas
// (modelo Zero-Trust: nenhuma rota de negócio fica desprotegida por padrão).
func NewRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(appmw.Sanitize)
	r.Use(appmw.RateLimit(deps.Cache, 60, time.Minute))

	r.Get("/healthz", healthHandler)

	r.Group(func(pr chi.Router) {
		pr.Use(appmw.Authenticate(deps.JWTSecret))

		ph := handler.NewProjectHandler(deps.ProjectUC)
		sh := handler.NewSpecHandler(deps.SpecUC, deps.ScaffoldUC)

		pr.Route("/projects", func(pjr chi.Router) {
			pjr.Use(appmw.RequireRole("owner", "admin", "member"))
			pjr.Post("/", ph.Create)
			pjr.Get("/", ph.List)
			pjr.Get("/{projectID}", ph.Get)
			pjr.Post("/{projectID}/specs", sh.Create)
		})

		pr.Route("/specs", func(sr chi.Router) {
			sr.Get("/{specID}", sh.Get)
			sr.Get("/{specID}/scaffold", sh.Scaffold)
		})
	})

	return r
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
