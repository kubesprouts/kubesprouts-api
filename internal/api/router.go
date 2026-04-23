package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/kubesprouts/kubesprouts-api/internal/project"
)

func NewRouter(projectHandler *project.Handler) http.Handler {
	r := chi.NewRouter()

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api/v1", func(api chi.Router) {
		api.Post("/projects", projectHandler.CreateProject)
		api.Get("/projects/{name}", projectHandler.GetProject)
		api.Patch("/projects/{name}", projectHandler.UpdateProject)
		api.Delete("/projects/{name}", projectHandler.DeleteProject)
	})

	return r
}
