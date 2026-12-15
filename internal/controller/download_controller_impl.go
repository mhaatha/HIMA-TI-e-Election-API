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

func NewDownloadController(downloadService service.DownloadService) DownloadController {
	return &DownloadControllerImpl{
		DownloadService: downloadService,
	}
}

type DownloadControllerImpl struct {
	DownloadService service.DownloadService
}

func (controller *DownloadControllerImpl) GetPresignedUrl(w http.ResponseWriter, r *http.Request) {
	// Get query paramaters
	filename := r.URL.Query().Get("filename")

	if filename != "" {
		data, err := controller.DownloadService.CreatePresignedURL(r.Context(), filename)
		if err != nil {
			var customError *appError.AppError

			if errors.As(err, &customError) {
				slog.Error("failed to get download presigned URL", "error", err)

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
			Message: "Success download log file",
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
