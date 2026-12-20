package leave

import (
	"encoding/json"
	"errors"
	"net/http"
	"pengajuan-cuti/internal/httpx"
	"strconv"
	"strings"
	"time"
)

type LeaveHandler interface {
	GetLeaves(w http.ResponseWriter, r *http.Request)
	GetLeaveByID(w http.ResponseWriter, r *http.Request)
	CreateLeave(w http.ResponseWriter, r *http.Request)
	ApproveLeave(w http.ResponseWriter, r *http.Request)
	RejectLeave(w http.ResponseWriter, r *http.Request)
}

type leaveHandler struct {
	ls LeaveStrore
}

func NewLeaveHandler(leaveStore LeaveStrore) LeaveHandler {
	return &leaveHandler{ls: leaveStore}
}

func (h *leaveHandler) GetLeaves(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	results, err := h.ls.GetLeaves(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, "Berhasil ambil data", results)
}

func (h *leaveHandler) GetLeaveByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	leave_id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		var numErr *strconv.NumError
		if errors.As(err, &numErr) {
			httpx.WriteJSON(w, http.StatusBadRequest, "id harus berupa angka", nil)
			return
		}

		httpx.WriteJSON(w, http.StatusBadRequest, "Bad request", nil)
		return
	}

	if leave_id <= 0 {
		httpx.WriteJSON(w, http.StatusBadRequest, "id lebih dari 0", nil)
		return
	}

	leave, err := h.ls.GetLeaveByID(r.Context(), leave_id)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, "Berhasil membuat data", leave)
}

func (h *leaveHandler) CreateLeave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req PostLeaveRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	// ada banyak macem macem error decode
	// saran kedepannya: buat function buat decode json dan switch case didalamnya macam macam error, reference hasil decode jadi parameter
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(httpx.Response{
			Message: "json gagal decode",
			Data:    nil,
		})
		return
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(httpx.Response{
			Message: "start_date tidak valid",
			Data:    nil,
		})
		return
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(httpx.Response{
			Message: "end_date tidak valid",
			Data:    nil,
		})
		return
	}

	if strings.Trim(req.Reason, " ") == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(httpx.Response{
			Message: "Reason tidak boleh kosong",
			Data:    nil,
		})
		return
	}

	if endDate.Before(startDate) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(httpx.Response{
			Message: "Start date harus sebelum end date",
			Data:    nil,
		})
		return
	}

	err = h.ls.CreateLeave(r.Context(), req.EmployeeID, startDate, endDate, req.Reason)

	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	res := httpx.Response{
		Message: "Berhasil membuat data",
		Data:    nil,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(&res)
}

func (h *leaveHandler) ApproveLeave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	leave_id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		var numErr *strconv.NumError
		if errors.As(err, &numErr) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(
				httpx.Response{
					Message: "id haruslah berupa angka valid.",
					Data:    nil,
				},
			)
			return
		}

		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(httpx.Response{
			Message: "Bad request",
			Data:    nil,
		})
		return
	}

	err = h.ls.ApproveLeave(r.Context(), leave_id)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(httpx.Response{
		Message: "Berhasil approve",
		Data:    nil,
	})
}

func (h *leaveHandler) RejectLeave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	leave_id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		var numErr *strconv.NumError
		if errors.As(err, &numErr) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(
				httpx.Response{
					Message: "id haruslah berupa angka valid.",
					Data:    nil,
				},
			)
			return
		}

		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(
			httpx.Response{
				Message: "Bad request.",
				Data:    nil,
			},
		)
		return
	}

	err = h.ls.RejectLeave(r.Context(), leave_id)

	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(httpx.Response{
		Message: "Berhasil reject",
		Data:    nil,
	})

}
