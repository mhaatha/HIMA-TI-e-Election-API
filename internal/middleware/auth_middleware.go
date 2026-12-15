package middleware

import (
	"context"
	"errors"
	"log/slog"
	"mime"
	"net/http"

	appError "github.com/mhaatha/HIMA-TI-e-Election/internal/errors"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/helper"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/model/web"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/service"
)

type contextKey string

const SessionContextKey contextKey = "session"

func UserMiddleware(authService service.AuthService) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check if req header is application/json, if not reject and return 415
			mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || mediaType != "application/json" {
				slog.Warn("user request header is unsupported media type", "content_type", r.Header.Get("Content-Type"))

				helper.WriteToResponseBody(w, http.StatusUnsupportedMediaType, map[string]web.WebFailedResponse{
					"errors": {
						Message: "Unsupported media type",
						Details: "Content-Type header must be application/json",
					},
				})
				return
			}

			// Get cookie from header
			cookie, err := r.Cookie("e_election_session")

			// Check if cookie exists
			if err != nil || cookie.Value == "" {
				slog.Error("cookie not found", "error", err)

				helper.WriteToResponseBody(w, http.StatusUnauthorized, map[string]web.WebFailedResponse{
					"error": {
						Message: "Cookie not found",
						Details: "Either cookie not found or cookie value is empty",
					},
				})
				return
			}

			// Call service
			session, err := authService.UserValidateSession(r.Context(), cookie.Value)
			if err != nil {
				var customError *appError.AppError

				if errors.As(err, &customError) {
					slog.Error("invalid session", "error", err)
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

			// Send session data through context
			ctx := context.WithValue(r.Context(), SessionContextKey, session)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func AdminMiddleware(authService service.AuthService) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check if req header is application/json, if not reject and return 415
			mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || mediaType != "application/json" {
				slog.Warn("user request header is unsupported media type", "content_type", r.Header.Get("Content-Type"))

				helper.WriteToResponseBody(w, http.StatusUnsupportedMediaType, map[string]web.WebFailedResponse{
					"errors": {
						Message: "Unsupported media type",
						Details: "Content-Type header must be application/json",
					},
				})
				return
			}

			// Get cookie from header
			cookie, err := r.Cookie("e_election_session")

			// Check if cookie exists
			if err != nil || cookie.Value == "" {
				slog.Error("cookie not found", "error", err)

				helper.WriteToResponseBody(w, http.StatusUnauthorized, map[string]web.WebFailedResponse{
					"error": {
						Message: "Cookie not found",
						Details: "Either cookie not found or cookie value is empty",
					},
				})
				return
			}

			// Call service
			session, err := authService.AdminValidateSession(r.Context(), cookie.Value)
			if err != nil {
				var customError *appError.AppError

				if errors.As(err, &customError) {
					slog.Error("invalid session", "error", err)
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

			// Send session data through context
			ctx := context.WithValue(r.Context(), SessionContextKey, session)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
