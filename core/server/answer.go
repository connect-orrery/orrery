package server

import (
	"encoding/json"
	"errors"
	"net/http"
)

// failure is an error and the HTTP status that a request gets for it.
type failure struct {
	error
	status int
}

// fail gives err the status to answer with. It returns nil if there is no error.
func fail(status int, err error) error {
	if err == nil {
		return nil
	}
	return failure{err, status}
}

// done is the result of a request that has nothing else to answer.
var done = map[string]bool{"ok": true}

// accepted is a result whose work goes on after the answer.
type accepted struct{ result any }

// answer serves do and sends its result as JSON. Without a result, the answer is
// empty. An error that fail gave no status is answered with 500.
func answer(do func(*http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result, err := do(r)
		if err != nil {
			f := failure{status: http.StatusInternalServerError}
			errors.As(err, &f)
			writeError(w, f.status, err)
			return
		}
		switch result := result.(type) {
		case nil:
			w.WriteHeader(http.StatusNoContent)
		case accepted:
			writeJSON(w, http.StatusAccepted, result.result)
		default:
			writeJSON(w, http.StatusOK, result)
		}
	}
}

// answerTo is answer for a request with a body, which do gets as a T.
func answerTo[T any](do func(*http.Request, T) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		answer(func(r *http.Request) (any, error) {
			var body T
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&body); err != nil {
				return nil, fail(http.StatusBadRequest, err)
			}
			return do(r, body)
		})(w, r)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}
