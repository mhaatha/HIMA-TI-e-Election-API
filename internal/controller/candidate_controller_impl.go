package controller

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	appError "github.com/mhaatha/HIMA-TI-e-Election/internal/errors"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/helper"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/model/web"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/service"
)

func NewCandidateController(candidateService service.CandidateService) CandidateController {
	return &CandidateControllerImpl{
		CandidateService: candidateService,
	}
}

type CandidateControllerImpl struct {
	CandidateService service.CandidateService
}

func (controller *CandidateControllerImpl) Create(w http.ResponseWriter, r *http.Request) {
	// Get request body and write it to candidateRequest
	candidateRequest := web.CandidateCreateRequest{}
	err := helper.ReadFromRequestBody(r, &candidateRequest)
	if err != nil {
		helper.WriteJSONDecodeError(w, err)
		return
	}

	// Call service
	candidateResponse, err := controller.CandidateService.Create(r.Context(), candidateRequest)
	if err != nil {
		var customError *appError.AppError

		if errors.As(err, &customError) {
			slog.Error("failed to create candidate", "error", err)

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
		Message: "Success create candidate",
		Data:    candidateResponse,
	})
}

func (controller *CandidateControllerImpl) GetCandidates(w http.ResponseWriter, r *http.Request) {
	// Get query paramaters
	period := r.URL.Query().Get("period")

	// Call service
	candidates, err := controller.CandidateService.GetCandidates(r.Context(), period)
	if err != nil {
		var customError *appError.AppError

		if errors.As(err, &customError) {
			slog.Error("failed to get candidates", "error", err)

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
		Message: "Success get candidates",
		Data:    candidates,
	})
}

func (controller *CandidateControllerImpl) GetCandidateById(w http.ResponseWriter, r *http.Request) {
	// Get id from named parameter
	candidateId := chi.URLParam(r, "candidateId")

	// Convert query params to int
	candidateIdInt, err := strconv.Atoi(candidateId)
	if err != nil {
		slog.Error("failed to convert id to int", "error", err)

		helper.WriteToResponseBody(w, http.StatusNotFound, map[string]web.WebFailedResponse{
			"error": {
				Message: "Candidate not found",
				Details: fmt.Sprintf("Candidate with id '%v' does not exist", candidateId),
			},
		})
		return
	}

	// Call service
	candidate, err := controller.CandidateService.GetCandidateById(r.Context(), candidateIdInt)
	if err != nil {
		var customError *appError.AppError

		if errors.As(err, &customError) {
			slog.Error("failed to get candidate", "error", err)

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
		Message: "Success get candidate",
		Data:    candidate,
	})
}

func (controller *CandidateControllerImpl) UpdateCandidateById(w http.ResponseWriter, r *http.Request) {
	// Get id from named parameter
	candidateId := chi.URLParam(r, "candidateId")

	// Convert query params to int
	candidateIdInt, err := strconv.Atoi(candidateId)
	if err != nil {
		slog.Error("failed to convert id to int", "error", err)

		helper.WriteToResponseBody(w, http.StatusNotFound, map[string]web.WebFailedResponse{
			"error": {
				Message: "Candidate not found",
				Details: fmt.Sprintf("Candidate with id '%v' does not exist", candidateId),
			},
		})
		return
	}

	// Get request body and write it to candidateRequest
	candidateRequest := web.CandidateUpdateRequest{}
	err = helper.ReadFromRequestBody(r, &candidateRequest)
	if err != nil {
		helper.WriteJSONDecodeError(w, err)
		return
	}

	// Call service
	updatedCandidate, err := controller.CandidateService.UpdateCandidateById(r.Context(), candidateIdInt, candidateRequest)
	if err != nil {
		var customError *appError.AppError

		if errors.As(err, &customError) {
			slog.Error("failed to update candidate", "error", err)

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
		Message: "Success update candidate",
		Data:    updatedCandidate,
	})
}

func (controller *CandidateControllerImpl) DeleteCandidateById(w http.ResponseWriter, r *http.Request) {
	// Get id from named parameter
	candidateId := chi.URLParam(r, "candidateId")

	// Convert query params to int
	candidateIdInt, err := strconv.Atoi(candidateId)
	if err != nil {
		slog.Error("failed to convert id to int", "error", err)

		helper.WriteToResponseBody(w, http.StatusNotFound, map[string]web.WebFailedResponse{
			"error": {
				Message: "Candidate not found",
				Details: fmt.Sprintf("Candidate with id '%v' does not exist", candidateId),
			},
		})
		return
	}

	// Call service
	err = controller.CandidateService.DeleteCandidateById(r.Context(), candidateIdInt)
	if err != nil {
		var customError *appError.AppError

		if errors.As(err, &customError) {
			slog.Error("failed to delete candidate", "error", err)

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
		Message: "Success delete candidate",
		Data:    nil,
	})
}
