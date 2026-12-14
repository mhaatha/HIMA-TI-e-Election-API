package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/controller"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/middleware"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/service"
)

func UserRouter(r *chi.Mux, userController controller.UserController, authService service.AuthService) {
	r.Post("/api/v1/users", middleware.AdminMiddleware(userController.Create, authService))
	r.Get("/api/v1/users", middleware.AdminMiddleware(userController.GetAll, authService))
	r.Get("/api/v1/users/current", middleware.UserMiddleware(userController.GetCurrent, authService))
	r.Patch("/api/v1/users/{userId}", middleware.AdminMiddleware(userController.UpdateById, authService))
	r.Delete("/api/v1/users/{userId}", middleware.AdminMiddleware(userController.DeleteById, authService))
	r.Post("/api/v1/users/bulk", middleware.AdminMiddleware(userController.BulkCreate, authService))
	r.Post("/api/v1/users/generate-passwords", middleware.AdminMiddleware(userController.GeneratePassword, authService))
}
