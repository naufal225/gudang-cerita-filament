package httpx

import (
	"encoding/json"
	"errors"
	"net/http"
)

type Response struct {
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func WriteJSON(w http.ResponseWriter, code int, msg string, data interface{}) {
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(Response{
		Message: msg, Data: data,
	})
}

func WriteError(w http.ResponseWriter, err error) {
	switch {
		case errors.Is(err, ErrScanInternalServerError), 
			errors.Is(err, ErrIterationInternalServerError),
			errors.Is(err, ErrGetDataInternalServerError),
			errors.Is(err, ErrCreateDataInternalServerError),
			errors.Is(err, ErrUpdateDataInternalServerError),
			errors.Is(err, ErrOpenTXInternalServerError):
			WriteJSON(w, http.StatusInternalServerError, err.Error(), nil)
		
		case errors.Is(err, ErrNotFound):
			WriteJSON(w, http.StatusNotFound, err.Error(), nil)
		
		case errors.Is(err, ErrNotPending),
			errors.Is(err, ErrOverlapt):
			WriteJSON(w, http.StatusConflict, err.Error(), nil)

		case errors.Is(err, ErrInsufficientBalance):
			WriteJSON(w, http.StatusUnprocessableEntity, err.Error(), nil)
		
		default:
			WriteJSON(w, http.StatusInternalServerError, "internal server error", nil)
	}
}

// func DecodeJSON(r *http.Request, json string, res *interface{}) {

// }

var (
	ErrScanInternalServerError       = errors.New("internal server error: scan failed")
	ErrIterationInternalServerError  = errors.New("internal server error: iteration failed")
	ErrGetDataInternalServerError    = errors.New("internal server error: get data failed")
	ErrCreateDataInternalServerError = errors.New("internal server error: create data failed")
	ErrUpdateDataInternalServerError = errors.New("internal server error: update data failed")
	ErrOpenTXInternalServerError     = errors.New("internal server error: open transaction failed")

	ErrNotFound            = errors.New("data not found")
	ErrNotPending          = errors.New("data not pending")
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrOverlapt            = errors.New("data overlap")
)
