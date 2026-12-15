package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/controller"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/middleware"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/service"
)

func UploadRouter(r *chi.Mux, uploadController controller.UploadController, authService service.AuthService) {
	r.With(middleware.AdminMiddleware(authService)).Get("/api/v1/upload/candidates/presigned-url", uploadController.GetPresignedUrl)
}
