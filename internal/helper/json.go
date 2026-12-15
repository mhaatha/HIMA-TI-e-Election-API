package helper

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/mhaatha/HIMA-TI-e-Election/internal/model/web"
)

// ReadFromRequestBody reads the request body and stores it in the result parameter
func ReadFromRequestBody(r *http.Request, result interface{}) error {
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(result)
	if err != nil {
		slog.Error("error when reading request body", "error", err)
		return err
	}

	return nil
}

// WriteToResponseBody writes the result parameter to the response body
func WriteToResponseBody(w http.ResponseWriter, statusCode int, response interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	encoder := json.NewEncoder(w)
	if err := encoder.Encode(response); err != nil {
		slog.Error("error when writing response body", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// WriteJSONDecodeError writes an error response to the client if json decoding fails.
func WriteJSONDecodeError(w http.ResponseWriter, err error) {
	switch e := err.(type) {
	case *json.UnmarshalTypeError:
		w.WriteHeader(http.StatusBadRequest)
		WriteToResponseBody(w, http.StatusBadRequest, map[string]web.WebFailedResponse{
			"error": {
				Message: "Invalid request body",
				Details: fmt.Sprintf("Invalid type %v for field %v", e.Value, e.Field),
			},
		})
	case *json.SyntaxError:
		w.WriteHeader(http.StatusBadRequest)
		WriteToResponseBody(w, http.StatusBadRequest, map[string]web.WebFailedResponse{
			"error": {
				Message: "Invalid request body",
				Details: e.Error(),
			},
		})
	default:
		w.WriteHeader(http.StatusInternalServerError)
		WriteToResponseBody(w, http.StatusInternalServerError, map[string]web.WebFailedResponse{
			"error": {
				Message: "Internal Server Error",
				Details: "Internal Server Error. Please try again later.",
			},
		})
	}
}
