package controller_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/controller"
	appError "github.com/mhaatha/HIMA-TI-e-Election/internal/errors"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/middleware"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/model/web"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/router"
)

type fakeAuthService struct {
	loginUserFn            func(context.Context, int, web.LoginRequest) (web.LoginResponse, string, error)
	loginAdminFn           func(context.Context, int, web.LoginRequest) (web.LoginResponse, string, error)
	logoutFn               func(context.Context, string) error
	userValidateSessionFn  func(context.Context, string) (web.SessionResponse, error)
	adminValidateSessionFn func(context.Context, string) (web.SessionResponse, error)

	loginUserCalls  int
	loginAdminCalls int
	logoutCalls     int
	lastMaxAge      int
	lastLoginReq    web.LoginRequest
	lastSessionID   string
}

func (f *fakeAuthService) LoginUser(ctx context.Context, maxAge int, request web.LoginRequest) (web.LoginResponse, string, error) {
	f.loginUserCalls++
	f.lastMaxAge = maxAge
	f.lastLoginReq = request

	if f.loginUserFn != nil {
		return f.loginUserFn(ctx, maxAge, request)
	}

	return web.LoginResponse{}, "", nil
}

func (f *fakeAuthService) LoginAdmin(ctx context.Context, maxAge int, request web.LoginRequest) (web.LoginResponse, string, error) {
	f.loginAdminCalls++
	f.lastMaxAge = maxAge
	f.lastLoginReq = request

	if f.loginAdminFn != nil {
		return f.loginAdminFn(ctx, maxAge, request)
	}

	return web.LoginResponse{}, "", nil
}

func (f *fakeAuthService) Logout(ctx context.Context, sessionId string) error {
	f.logoutCalls++
	f.lastSessionID = sessionId

	if f.logoutFn != nil {
		return f.logoutFn(ctx, sessionId)
	}

	return nil
}

func (f *fakeAuthService) UserValidateSession(ctx context.Context, sessionId string) (web.SessionResponse, error) {
	if f.userValidateSessionFn != nil {
		return f.userValidateSessionFn(ctx, sessionId)
	}

	return web.SessionResponse{}, nil
}

func (f *fakeAuthService) AdminValidateSession(ctx context.Context, sessionId string) (web.SessionResponse, error) {
	if f.adminValidateSessionFn != nil {
		return f.adminValidateSessionFn(ctx, sessionId)
	}

	return web.SessionResponse{}, nil
}

type successEnvelope struct {
	Message string            `json:"message"`
	Data    web.LoginResponse `json:"data"`
}

type logoutSuccessEnvelope struct {
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type errorEnvelope struct {
	Error struct {
		Message string `json:"message"`
		Details string `json:"details"`
	} `json:"error"`
}

func TestAuthControllerLogin(t *testing.T) {
	now := time.Date(2026, time.December, 15, 10, 0, 0, 0, time.UTC)
	adminResponse := web.LoginResponse{
		ID:          1,
		FullName:    "Admin HIMA TI",
		Role:        "admin",
		PhoneNumber: "081234567890",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	studentResponse := web.LoginResponse{
		ID:           2,
		NIM:          "12345678910",
		FullName:     "John Doe",
		StudyProgram: "Teknologi Rekayasa Komputer",
		Role:         "student",
		PhoneNumber:  "081234567891",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	const (
		studentBody   = `{"nim":"12345678910","password":"secret123"}`
		adminBody     = `{"password":"secret123"}`
		sessionID     = "test-session-id"
		jsonMediaType = "application/json"
	)

	tests := []struct {
		name           string
		body           string
		contentType    string
		setup          func(*fakeAuthService)
		wantStatus     int
		wantMessage    string
		wantError      string
		wantUserCalls  int
		wantAdminCalls int
		wantMaxAge     int
		wantLoginReq   *web.LoginRequest
		wantData       *web.LoginResponse
		wantCookie     bool
		wantSession    string
	}{
		{
			name:        "returns 200 and sets cookie on student login",
			body:        studentBody,
			contentType: jsonMediaType,
			setup: func(f *fakeAuthService) {
				f.loginUserFn = func(context.Context, int, web.LoginRequest) (web.LoginResponse, string, error) {
					return studentResponse, sessionID, nil
				}
			},
			wantStatus:    http.StatusOK,
			wantMessage:   "Login success",
			wantUserCalls: 1,
			wantMaxAge:    controller.MaxAge,
			wantLoginReq: &web.LoginRequest{
				NIM:      "12345678910",
				Password: "secret123",
			},
			wantData:    &studentResponse,
			wantCookie:  true,
			wantSession: sessionID,
		},
		{
			name:        "returns 200 and sets cookie on admin login without nim",
			body:        adminBody,
			contentType: jsonMediaType,
			setup: func(f *fakeAuthService) {
				f.loginAdminFn = func(context.Context, int, web.LoginRequest) (web.LoginResponse, string, error) {
					return adminResponse, sessionID, nil
				}
			},
			wantStatus:     http.StatusOK,
			wantMessage:    "Login success",
			wantAdminCalls: 1,
			wantMaxAge:     controller.MaxAge,
			wantLoginReq: &web.LoginRequest{
				Password: "secret123",
			},
			wantData:    &adminResponse,
			wantCookie:  true,
			wantSession: sessionID,
		},
		{
			name:        "returns 401 when service rejects credentials",
			body:        studentBody,
			contentType: jsonMediaType,
			setup: func(f *fakeAuthService) {
				f.loginUserFn = func(context.Context, int, web.LoginRequest) (web.LoginResponse, string, error) {
					return web.LoginResponse{}, "", appError.NewAppError(
						http.StatusUnauthorized,
						"Invalid credentials",
						"The NIM or password is incorrect",
						errors.New("invalid credentials"),
					)
				}
			},
			wantStatus:    http.StatusUnauthorized,
			wantError:     "Invalid credentials",
			wantUserCalls: 1,
			wantMaxAge:    controller.MaxAge,
			wantLoginReq: &web.LoginRequest{
				NIM:      "12345678910",
				Password: "secret123",
			},
		},
		{
			name:        "returns 400 when service rejects payload",
			body:        studentBody,
			contentType: jsonMediaType,
			setup: func(f *fakeAuthService) {
				f.loginUserFn = func(context.Context, int, web.LoginRequest) (web.LoginResponse, string, error) {
					return web.LoginResponse{}, "", appError.NewAppError(
						http.StatusBadRequest,
						"Invalid request payload",
						"password must be at least 6 characters",
						errors.New("validation failed"),
					)
				}
			},
			wantStatus:    http.StatusBadRequest,
			wantError:     "Invalid request payload",
			wantUserCalls: 1,
			wantMaxAge:    controller.MaxAge,
			wantLoginReq: &web.LoginRequest{
				NIM:      "12345678910",
				Password: "secret123",
			},
		},
		{
			name:        "returns 500 when service returns unexpected error",
			body:        studentBody,
			contentType: jsonMediaType,
			setup: func(f *fakeAuthService) {
				f.loginUserFn = func(context.Context, int, web.LoginRequest) (web.LoginResponse, string, error) {
					return web.LoginResponse{}, "", errors.New("database is down")
				}
			},
			wantStatus:    http.StatusInternalServerError,
			wantError:     "Internal Server Error",
			wantUserCalls: 1,
			wantMaxAge:    controller.MaxAge,
			wantLoginReq: &web.LoginRequest{
				NIM:      "12345678910",
				Password: "secret123",
			},
		},
		{
			name:        "returns 400 on malformed json",
			body:        `{"nim":`,
			contentType: jsonMediaType,
			wantStatus:  http.StatusBadRequest,
			wantError:   "Invalid request body",
		},
		{
			name:        "returns 400 on wrong json field type",
			body:        `{"nim":123,"password":"secret123"}`,
			contentType: jsonMediaType,
			wantStatus:  http.StatusBadRequest,
			wantError:   "Invalid request body",
		},
		{
			name:        "returns 400 on empty body",
			body:        "",
			contentType: jsonMediaType,
			wantStatus:  http.StatusBadRequest,
			wantError:   "Invalid request body",
		},
		{
			name:        "returns 400 on unknown json field",
			body:        `{"nim":"12345678910","password":"secret123","role":"admin"}`,
			contentType: jsonMediaType,
			wantStatus:  http.StatusBadRequest,
			wantError:   "Invalid request body",
		},
		{
			name:        "returns 415 on unsupported media type",
			body:        studentBody,
			contentType: "text/plain",
			wantStatus:  http.StatusUnsupportedMediaType,
			wantError:   "Unsupported media type",
		},
		{
			name:       "returns 415 when content type is missing",
			body:       studentBody,
			wantStatus: http.StatusUnsupportedMediaType,
			wantError:  "Unsupported media type",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fakeService := &fakeAuthService{}
			if tc.setup != nil {
				tc.setup(fakeService)
			}

			handler := controller.NewAuthController(fakeService)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(tc.body))
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			rec := httptest.NewRecorder()

			handler.Login(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", rec.Code, tc.wantStatus, rec.Body.String())
			}

			if got := rec.Header().Get("Content-Type"); got != jsonMediaType {
				t.Fatalf("Content-Type = %q, want %q", got, jsonMediaType)
			}

			if fakeService.loginUserCalls != tc.wantUserCalls {
				t.Fatalf("LoginUser calls = %d, want %d", fakeService.loginUserCalls, tc.wantUserCalls)
			}
			if fakeService.loginAdminCalls != tc.wantAdminCalls {
				t.Fatalf("LoginAdmin calls = %d, want %d", fakeService.loginAdminCalls, tc.wantAdminCalls)
			}

			if tc.wantMaxAge != 0 && fakeService.lastMaxAge != tc.wantMaxAge {
				t.Fatalf("maxAge = %d, want %d", fakeService.lastMaxAge, tc.wantMaxAge)
			}
			if tc.wantLoginReq != nil && fakeService.lastLoginReq != *tc.wantLoginReq {
				t.Fatalf("request = %+v, want %+v", fakeService.lastLoginReq, *tc.wantLoginReq)
			}

			cookies := rec.Result().Cookies()
			if tc.wantCookie {
				cookie := findCookie(cookies, controller.SessionName)
				if cookie == nil {
					t.Fatalf("cookie %q is not set; cookies: %v", controller.SessionName, cookies)
				}
				if cookie.Value != tc.wantSession {
					t.Fatalf("cookie value = %q, want %q", cookie.Value, tc.wantSession)
				}
				if cookie.MaxAge != controller.MaxAge {
					t.Fatalf("cookie MaxAge = %d, want %d", cookie.MaxAge, controller.MaxAge)
				}
				if !cookie.HttpOnly {
					t.Fatal("cookie must be HttpOnly")
				}
				if !cookie.Secure {
					t.Fatal("cookie must be Secure")
				}
				if cookie.SameSite != http.SameSiteNoneMode {
					t.Fatalf("cookie SameSite = %v, want %v", cookie.SameSite, http.SameSiteNoneMode)
				}
				if cookie.Path != "/" {
					t.Fatalf("cookie Path = %q, want %q", cookie.Path, "/")
				}
			} else if len(cookies) != 0 {
				t.Fatalf("unexpected cookies: %v", cookies)
			}

			if tc.wantData != nil {
				got := decodeSuccess(t, rec.Body.Bytes())
				if got.Message != tc.wantMessage {
					t.Fatalf("message = %q, want %q", got.Message, tc.wantMessage)
				}
				if !reflect.DeepEqual(got.Data, *tc.wantData) {
					t.Fatalf("data = %+v, want %+v", got.Data, *tc.wantData)
				}
			}

			if tc.wantError != "" {
				got := decodeError(t, rec.Body.Bytes())
				if got.Error.Message != tc.wantError {
					t.Fatalf("error message = %q, want %q", got.Error.Message, tc.wantError)
				}
				if got.Error.Details == "" {
					t.Fatal("error details must not be empty")
				}
			}
		})
	}
}

func TestAuthControllerLogout(t *testing.T) {
	now := time.Date(2026, time.December, 15, 10, 0, 0, 0, time.UTC)

	const (
		sessionID     = "test-session-id"
		jsonMediaType = "application/json"
	)

	sessionData := web.SessionResponse{
		SessionId:     sessionID,
		UserId:        1,
		CreatedAt:     now,
		MaxAgeSeconds: controller.MaxAge,
	}

	tests := []struct {
		name             string
		ctxValue         any
		setup            func(*fakeAuthService)
		wantStatus       int
		wantMessage      string
		wantError        string
		wantLogoutCalls  int
		wantSessionID    string
		wantDeleteCookie bool
	}{
		{
			name:             "returns 200 and clears session cookie on success",
			ctxValue:         sessionData,
			wantStatus:       http.StatusOK,
			wantMessage:      "Logout success",
			wantLogoutCalls:  1,
			wantSessionID:    sessionID,
			wantDeleteCookie: true,
		},
		{
			name:       "returns 401 when session data is missing from context",
			wantStatus: http.StatusUnauthorized,
			wantError:  "Invalid session data",
		},
		{
			name:       "returns 401 when session data in context has invalid type",
			ctxValue:   "not-a-session",
			wantStatus: http.StatusUnauthorized,
			wantError:  "Invalid session data",
		},
		{
			name:     "returns 401 when service rejects the session",
			ctxValue: sessionData,
			setup: func(f *fakeAuthService) {
				f.logoutFn = func(context.Context, string) error {
					return appError.NewAppError(
						http.StatusUnauthorized,
						"Invalid session data",
						"Session data may be corrupted, missing or expired",
						errors.New("session not found"),
					)
				}
			},
			wantStatus:      http.StatusUnauthorized,
			wantError:       "Invalid session data",
			wantLogoutCalls: 1,
			wantSessionID:   sessionID,
		},
		{
			name:     "returns 500 when service returns internal server error",
			ctxValue: sessionData,
			setup: func(f *fakeAuthService) {
				f.logoutFn = func(context.Context, string) error {
					return appError.NewAppError(
						http.StatusInternalServerError,
						"Internal Server Error",
						"Failed to process your request due to an unexpected error. Please try again later.",
						errors.New("transaction failed"),
					)
				}
			},
			wantStatus:      http.StatusInternalServerError,
			wantError:       "Internal Server Error",
			wantLogoutCalls: 1,
			wantSessionID:   sessionID,
		},
		{
			name:     "returns 500 when service returns unexpected error",
			ctxValue: sessionData,
			setup: func(f *fakeAuthService) {
				f.logoutFn = func(context.Context, string) error {
					return errors.New("database is down")
				}
			},
			wantStatus:      http.StatusInternalServerError,
			wantError:       "Internal Server Error",
			wantLogoutCalls: 1,
			wantSessionID:   sessionID,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fakeService := &fakeAuthService{}
			if tc.setup != nil {
				tc.setup(fakeService)
			}

			handler := controller.NewAuthController(fakeService)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
			if tc.ctxValue != nil {
				ctx := context.WithValue(req.Context(), middleware.SessionContextKey, tc.ctxValue)
				req = req.WithContext(ctx)
			}
			rec := httptest.NewRecorder()

			handler.Logout(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", rec.Code, tc.wantStatus, rec.Body.String())
			}

			if got := rec.Header().Get("Content-Type"); got != jsonMediaType {
				t.Fatalf("Content-Type = %q, want %q", got, jsonMediaType)
			}

			if fakeService.logoutCalls != tc.wantLogoutCalls {
				t.Fatalf("Logout calls = %d, want %d", fakeService.logoutCalls, tc.wantLogoutCalls)
			}
			if fakeService.lastSessionID != tc.wantSessionID {
				t.Fatalf("session id = %q, want %q", fakeService.lastSessionID, tc.wantSessionID)
			}

			cookies := rec.Result().Cookies()
			if tc.wantDeleteCookie {
				cookie := findCookie(cookies, controller.SessionName)
				if cookie == nil {
					t.Fatalf("cookie %q is not set; cookies: %v", controller.SessionName, cookies)
				}
				if cookie.Value != "" {
					t.Fatalf("cookie value = %q, want empty", cookie.Value)
				}
				if cookie.MaxAge != -1 {
					t.Fatalf("cookie MaxAge = %d, want -1", cookie.MaxAge)
				}
				if !cookie.HttpOnly {
					t.Fatal("cookie must be HttpOnly")
				}
				if !cookie.Secure {
					t.Fatal("cookie must be Secure")
				}
				if cookie.Path != "/" {
					t.Fatalf("cookie Path = %q, want %q", cookie.Path, "/")
				}
			} else if len(cookies) != 0 {
				t.Fatalf("unexpected cookies: %v", cookies)
			}

			if tc.wantMessage != "" {
				var got logoutSuccessEnvelope
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode success response: %v; body: %s", err, rec.Body.String())
				}
				if got.Message != tc.wantMessage {
					t.Fatalf("message = %q, want %q", got.Message, tc.wantMessage)
				}
				if string(got.Data) != "null" {
					t.Fatalf("data = %s, want null", got.Data)
				}
			}

			if tc.wantError != "" {
				got := decodeError(t, rec.Body.Bytes())
				if got.Error.Message != tc.wantError {
					t.Fatalf("error message = %q, want %q", got.Error.Message, tc.wantError)
				}
				if got.Error.Details == "" {
					t.Fatal("error details must not be empty")
				}
			}
		})
	}
}

func TestAuthControllerLogoutMethodNotAllowed(t *testing.T) {
	fakeService := &fakeAuthService{}
	handler := controller.NewAuthController(fakeService)

	r := chi.NewRouter()
	router.AuthRouter(r, handler, fakeService)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/logout", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusMethodNotAllowed, rec.Body.String())
	}
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie
		}
	}

	return nil
}

func decodeSuccess(t *testing.T, body []byte) successEnvelope {
	t.Helper()

	var got successEnvelope
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("decode success response: %v; body: %s", err, body)
	}

	return got
}

func decodeError(t *testing.T, body []byte) errorEnvelope {
	t.Helper()

	var got errorEnvelope
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("decode error response: %v; body: %s", err, body)
	}

	return got
}
