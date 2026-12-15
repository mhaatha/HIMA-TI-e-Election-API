package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/controller"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/middleware"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/service"
)

func CandidateRouter(r *chi.Mux, candidateController controller.CandidateController, authService service.AuthService) {
	r.Group(func(r chi.Router) {
		r.Use(middleware.AdminMiddleware(authService))
		r.Post("/api/v1/candidates", candidateController.Create)
		r.Get("/api/v1/candidates/{candidateId}", candidateController.GetCandidateById)
		r.Patch("/api/v1/candidates/{candidateId}", candidateController.UpdateCandidateById)
		r.Delete("/api/v1/candidates/{candidateId}", candidateController.DeleteCandidateById)
	})
	r.With(middleware.UserMiddleware(authService)).Get("/api/v1/candidates", candidateController.GetCandidates)
}
