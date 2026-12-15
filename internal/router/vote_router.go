package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/controller"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/middleware"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/service"
)

func VoteRouter(r *chi.Mux, voteController controller.VoteController, authService service.AuthService) {
	r.Group(func(r chi.Router) {
		r.Use(middleware.AdminMiddleware(authService))
		r.Get("/api/v1/votes/{candidateId}", voteController.GetTotalVotesByCandidateId)
		r.Get("/ws/votes", voteController.VotesLiveResult)
	})
	r.Group(func(r chi.Router) {
		r.Use(middleware.UserMiddleware(authService))
		r.Post("/api/v1/votes", voteController.Save)
		r.Get("/api/v1/user/vote-status", voteController.CheckIfUserHasVoted)
	})
}
