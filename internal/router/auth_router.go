package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/controller"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/middleware"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/service"
)

func AuthRouter(r *chi.Mux, authController controller.AuthController, authService service.AuthService) {
	r.Post("/api/v1/auth/login", authController.Login)
	r.Post("/api/v1/auth/logout", middleware.UserMiddleware(authController.Logout, authService))
}
