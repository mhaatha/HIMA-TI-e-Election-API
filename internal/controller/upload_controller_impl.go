package controller

import (
	"errors"
	"log/slog"
	"net/http"

	appError "github.com/mhaatha/HIMA-TI-e-Election/internal/errors"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/helper"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/model/web"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/service"
)

func NewUploadController(uploadService service.UploadService) UploadController {
	return &UploadControllerImpl{
		UploadService: uploadService,
	}
}

type UploadControllerImpl struct {
	UploadService service.UploadService
}

func (controller *UploadControllerImpl) GetPresignedUrl(w http.ResponseWriter, r *http.Request) {
	// Get query paramaters
	filename := r.URL.Query().Get("filename")

	if filename != "" {
		data, err := controller.UploadService.CreatePresignedURL(r.Context(), filename)
		if err != nil {
			var customError *appError.AppError

			if errors.As(err, &customError) {
				slog.Error("failed to get presigned URL", "error", err)

				helper.WriteToResponseBody(w, customError.StatusCode, map[string]web.WebFailedResponse{
					"error": {
						Message: customError.Message,
						Details: customError.Details,
					},
				})
				return
			} else {
				slog.Error("unexpected error", "error", err)

				helper.WriteToResponseBody(w, http.StatusInternalServerError, map[string]web.WebFailedResponse{
					"error": {
						Message: "Internal Server Error",
						Details: "Internal Server Error. Please try again later.",
					},
				})
				return
			}
		}

		// Write and send the response
		helper.WriteToResponseBody(w, http.StatusOK, web.WebSuccessResponse{
			Message: "Success get presigned url",
			Data:    data,
		})
	} else {
		helper.WriteToResponseBody(w, http.StatusBadRequest, map[string]web.WebFailedResponse{
			"error": {
				Message: "Invalid request query parameters",
				Details: "Query parameter 'filename' is required",
			},
		})
		return
	}
}
