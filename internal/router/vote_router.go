package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/controller"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/middleware"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/service"
)

func VoteRouter(r *chi.Mux, voteController controller.VoteController, authService service.AuthService) {
	r.Post("/api/v1/votes", middleware.UserMiddleware(voteController.Save, authService))
	r.Get("/api/v1/votes/{candidateId}", middleware.AdminMiddleware(voteController.GetTotalVotesByCandidateId, authService))
	r.Get("/ws/votes", middleware.AdminMiddleware(voteController.VotesLiveResult, authService))
	r.Get("/api/v1/user/vote-status", middleware.UserMiddleware(voteController.CheckIfUserHasVoted, authService))
}
