package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/controller"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/middleware"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/service"
)

func UserRouter(r *chi.Mux, userController controller.UserController, authService service.AuthService) {
	r.Group(func(r chi.Router) {
		r.Use(middleware.AdminMiddleware(authService))
		r.Post("/api/v1/users", userController.Create)
		r.Get("/api/v1/users", userController.GetAll)
		r.Patch("/api/v1/users/{userId}", userController.UpdateById)
		r.Delete("/api/v1/users/{userId}", userController.DeleteById)
		r.Post("/api/v1/users/bulk", userController.BulkCreate)
		r.Post("/api/v1/users/generate-passwords", userController.GeneratePassword)
	})
	r.With(middleware.UserMiddleware(authService)).Get("/api/v1/users/current", userController.GetCurrent)
}
