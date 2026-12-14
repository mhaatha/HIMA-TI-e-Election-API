package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/controller"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/middleware"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/service"
)

func CandidateRouter(r *chi.Mux, candidateController controller.CandidateController, authService service.AuthService) {
	r.Post("/api/v1/candidates", middleware.AdminMiddleware(candidateController.Create, authService))
	r.Get("/api/v1/candidates", middleware.UserMiddleware(candidateController.GetCandidates, authService))
	r.Get("/api/v1/candidates/{candidateId}", middleware.AdminMiddleware(candidateController.GetCandidateById, authService))
	r.Patch("/api/v1/candidates/{candidateId}", middleware.AdminMiddleware(candidateController.UpdateCandidateById, authService))
	r.Delete("/api/v1/candidates/{candidateId}", middleware.AdminMiddleware(candidateController.DeleteCandidateById, authService))
}
