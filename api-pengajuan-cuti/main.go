package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type LeaveRequest struct {
	ID           int        `json:"id"`
	EmployeeID   int        `json:"employee_id"`
	EmployeeName string     `json:"employee_name"`
	StartDate    time.Time  `json:"start_date"`
	EndDate      time.Time  `json:"end_date"`
	Reason       *string    `json:"reason"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}

type Response struct {
	Message string `json:"message"`
	Data    any    `json:"data"`
}

type PostLeaveRequest struct {
	EmployeeID int    `json:"employee_id"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	Reason     string `json:"reason"`
}

func main() {
	//*** MULAI MEMBUKA KONEKSI KE DATABASE
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("Database URL tidak valid")
	}
	db, err := sql.Open("pgx", dsn)

	if err != nil {
		log.Fatalf("Gagal membuka koneksi database: %v", err)
	}

	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("Database tidak merespon: %v", err)
	}
	//*** SELESAI MEMBUKA KONEKSI KE DATABASE

	//*** MULAI MENANGANI REQUEST
	mux := http.NewServeMux()

	mux.HandleFunc("GET /leaves", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		query := `
			SELECT 
				l.id, 
				l.employee_id, 
				e.name, 
				l.start_date, 
				l.end_date, 
				l.status, 
				l.reason, 
				l.created_at
			FROM leave_requests l 
			JOIN employees e ON l.employee_id = e.id
			ORDER BY l.created_at DESC;
		`

		rows, err := db.QueryContext(r.Context(), query)
		if err != nil {
			fmt.Printf("Error, gagal ambil data: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{
				Message: "Gagal ambil data", Data: nil,
			})
			return
		}

		defer rows.Close()

		results := make([]LeaveRequest, 0)

		for rows.Next() {
			var lr LeaveRequest

			err := rows.Scan(
				&lr.ID,
				&lr.EmployeeID,
				&lr.EmployeeName,
				&lr.StartDate,
				&lr.EndDate,
				&lr.Status,
				&lr.Reason,
				&lr.CreatedAt,
			)

			if err != nil {
				fmt.Printf("Gagal scan data: %v", err)
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(Response{
					Message: "Gagal scan data", Data: nil,
				})
				return
			}

			results = append(results, lr)
		}

		if err := rows.Err(); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{
				Message: "Gagal iterasi semua data",
				Data:    nil,
			})
			return
		}

		var res Response
		res.Message = "Berhasil ambil data"
		res.Data = results

		json.NewEncoder(w).Encode(res)
	})

	mux.HandleFunc("GET /leaves/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		query := `
			SELECT 
				l.id, 
				l.employee_id, 
				e.name, 
				l.start_date, 
				l.end_date, 
				l.status, 
				l.reason, 
				l.created_at,
				l.updated_at
			FROM leave_requests l 
			JOIN employees e ON l.employee_id = e.id
			WHERE l.id = $1
			ORDER BY l.created_at DESC;
		`

		var leave_request LeaveRequest

		leave_id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			var numErr *strconv.NumError
			if errors.As(err, &numErr) {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(
					Response{
						Message: "id haruslah berupa angka valid.",
						Data:    nil,
					},
				)
				return
			}

			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{
				Message: "Bad request",
				Data:    nil,
			})
			return
		}

		var res Response

		err = db.QueryRowContext(r.Context(), query, leave_id).Scan(
			&leave_request.ID,
			&leave_request.EmployeeID,
			&leave_request.EmployeeName,
			&leave_request.StartDate,
			&leave_request.EndDate,
			&leave_request.Status,
			&leave_request.Reason,
			&leave_request.CreatedAt,
			&leave_request.UpdatedAt,
		)
		if err != nil {
			if err == sql.ErrNoRows {
				res.Message = "Data tidak ditemukan"
				res.Data = nil
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(res)
				return
			} else {
				fmt.Printf("Error, gagal ambil data: %v", err)
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(Response{
					Message: "Gagal ambil data", Data: nil,
				})
				return
			}
		}

		res.Message = "Berhasil ambil data"
		res.Data = leave_request

		json.NewEncoder(w).Encode(res)
	})

	mux.HandleFunc("POST /leaves", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var req PostLeaveRequest

		err := json.NewDecoder(r.Body).Decode(&req)

		// ada banyak macem macem error decode
		// saran kedepannya: buat function buat decode json dan switch case didalamnya macam macam error, reference hasil decode jadi parameter
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{
				Message: "json gagal decode",
				Data:    nil,
			})
			return
		}

		startDate, err := time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{
				Message: "start_date tidak valid",
				Data:    nil,
			})
			return
		}

		endDate, err := time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{
				Message: "end_date tidak valid",
				Data:    nil,
			})
			return
		}

		if strings.Trim(req.Reason, " ") == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{
				Message: "Reason tidak boleh kosong",
				Data:    nil,
			})
			return
		}

		if endDate.Before(startDate) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{
				Message: "Start date harus sebelum end date",
				Data:    nil,
			})
			return
		}

		count_over_lapped := 0
		checkOverlapStartDateEndDateQuery := `
			SELECT 
				COUNT(id)
			FROM leave_requests
			WHERE 
				employee_id = $1
			AND end_date >= $2 
			AND start_date <= $3 
			AND status != 'rejected'
		`

		if err := db.QueryRowContext(
			r.Context(),
			checkOverlapStartDateEndDateQuery,
			req.EmployeeID,
			startDate,
			endDate).
			Scan(&count_over_lapped); err != nil {
			if err == sql.ErrNoRows {
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(Response{
					Message: "Data tidak ditemukan",
				})
				return
			} else {
				fmt.Printf("Error, gagal ambil data: %v", err)
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(Response{
					Message: "Gagal ambil data", Data: nil,
				})
				return
			}
		}

		if count_over_lapped != 0 {
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(Response{
				Message: "leave request overlapped",
				Data:    nil,
			})
			return
		}

		balance := 0
		leaveDays := int(endDate.Sub(startDate).Hours()/24) + 1

		checkEmployeeBalanceQuery := `SELECT leave_balances FROM employees WHERE id = $1`

		err = db.QueryRowContext(r.Context(), checkEmployeeBalanceQuery, req.EmployeeID).Scan(&balance)

		if err == sql.ErrNoRows {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(Response{
				Message: "Employee tidak ditemukan",
				Data:    nil,
			})
			return
		}

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{
				Message: "Kesalahan server",
				Data:    nil,
			})
			return
		}

		if leaveDays > balance {
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(Response{
				Message: fmt.Sprintf("Leave balance tidak cukup. Anda punya jatah %d hari, Anda mengajukan %d hari", balance, leaveDays),
				Data:    nil,
			})
			return
		}

		insertQuery := `
			INSERT INTO leave_requests
				(employee_id, start_date, end_date, reason)
			VALUES ($1, $2, $3, $4)
		`

		if _, err := db.ExecContext(r.Context(), insertQuery, req.EmployeeID, startDate, endDate, req.Reason); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{
				Message: "Gagal insert data", Data: nil,
			})
			return
		}

		res := Response{
			Message: "Berhasil membuat data",
			Data:    nil,
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(&res)
	})

	// yang harus dilakukan:
	// 1. ambil id leave
	// 2. cek id leave ada atau nggak, apakah masih pending
	// 3. cek apakah saldo cukup
	// 4. cek tanggal yang tumpang tindih (leave start date <= start date / end date <= leave end date )
	// 5. update status jadi approved
	// 6. kurangi leave balance
	// 7. return response
	mux.HandleFunc("PATCH /leaves/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		leave_id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			var numErr *strconv.NumError
			if errors.As(err, &numErr) {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(
					Response{
						Message: "id haruslah berupa angka valid.",
						Data:    nil,
					},
				)
				return
			}

			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{
				Message: "Bad request",
				Data:    nil,
			})
			return
		}

		checkLeaveQuery := `
			SELECT 
				l.id, 
				l.employee_id, 
				e.name, 
				l.start_date, 
				l.end_date, 
				l.status, 
				l.reason, 
				l.created_at
			FROM leave_requests l 
			JOIN employees e ON l.employee_id = e.id
			WHERE l.id = $1
		`

		var leave LeaveRequest

		if err := db.QueryRowContext(r.Context(), checkLeaveQuery, leave_id).Scan(
			&leave.ID,
			&leave.EmployeeID,
			&leave.EmployeeName,
			&leave.StartDate,
			&leave.EndDate,
			&leave.Status,
			&leave.Reason,
			&leave.CreatedAt,
		); err != nil {
			if err == sql.ErrNoRows {
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(Response{
					Message: "Data tidak ditemukan",
				})
				return
			} else {
				fmt.Printf("Error, gagal ambil data: %v", err)
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(Response{
					Message: "Gagal ambil data", Data: nil,
				})
				return
			}
		}

		if leave.Status != "pending" {
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(Response{
				Message: "Status sudah berubah menjadi " + leave.Status, Data: nil,
			})
			return
		}

		var leave_balances = 0

		checkEmployeeBalanceQuery := `SELECT leave_balances FROM employees WHERE id = $1`

		if err := db.QueryRowContext(r.Context(), checkEmployeeBalanceQuery, leave.EmployeeID).Scan(&leave_balances); err != nil {
			if err == sql.ErrNoRows {
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(Response{
					Message: "Data tidak ditemukan",
				})
				return
			} else {
				fmt.Printf("Error, gagal ambil data: %v", err)
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(Response{
					Message: "Gagal ambil data", Data: nil,
				})
				return
			}
		}

		leave_days := int(leave.EndDate.Sub(leave.StartDate).Hours()/24) + 1

		if leave_days > leave_balances {
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(Response{
				Message: fmt.Sprintf("Leave balance tidak cukup. Karyawan %s punya jatah %d hari, Anda mengajukan %d hari",
					leave.EmployeeName,
					leave_balances,
					leave_days,
				),
				Data: nil,
			})
			return
		}

		count_over_lapped := 0
		checkOverlapStartDateEndDateQuery := `
			SELECT 
				COUNT(id)
			FROM leave_requests
			WHERE 
				employee_id = $1
			AND end_date >= $2 
			AND start_date <= $3 
			AND status = 'approved' AND id != $4
		`

		if err := db.QueryRowContext(
			r.Context(),
			checkOverlapStartDateEndDateQuery,
			leave.EmployeeID,
			leave.StartDate,
			leave.EndDate,
			leave.ID).
			Scan(&count_over_lapped); err != nil {
			if err == sql.ErrNoRows {
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(Response{
					Message: "Data tidak ditemukan",
				})
				return
			} else {
				fmt.Printf("Error, gagal ambil data: %v", err)
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(Response{
					Message: "Gagal ambil data", Data: nil,
				})
				return
			}
		}

		if count_over_lapped != 0 {
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(Response{
				Message: "leave request overlapped",
				Data:    nil,
			})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5 * time.Second)
		defer cancel()

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			log.Println(fmt.Errorf("Gagal buka transaksi database: %v", err))
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{
				Message: "Internal server error",
				Data:    nil,
			})
			return
		}

		defer tx.Rollback()

		update_leave_approved_query := `UPDATE leave_requests SET status = 'approved', updated_at = now() WHERE id = $1`

		_, err = tx.ExecContext(r.Context(), update_leave_approved_query, leave_id)
		if err != nil {
			log.Println(fmt.Errorf("Gagal update status: %v", err))
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{
				Message: "Gagal update status",
				Data:    nil,
			})
			return
		}

		update_leave_balances_employee := `UPDATE employees SET leave_balances = leave_balances - $1, updated_at = now() WHERE id = $2`

		_, err = tx.ExecContext(r.Context(), update_leave_balances_employee, leave_days, leave.EmployeeID)
		if err != nil {
			log.Println(fmt.Errorf("Gagal update leave balances: %v", err))
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{
				Message: "Gagal update leave balances",
				Data:    nil,
			})
			return
		}

		err = tx.Commit()
		if err != nil {
			log.Println(fmt.Errorf("Gagal commit ke database: %v", err))
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{
				Message: "Gagal update leave balances",
				Data:    nil,
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Response{
			Message: "Berhasil approve",
			Data:    nil,
		})
	})

	// yang harus dilakukan
	// 1. cek apakah leave request benar benar ada
	// 2. cek apakah status nya masih pending
	// 3. reject
	// 4. response
	mux.HandleFunc("PATCH /leaves/{id}/reject", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		leave_id, err := strconv.Atoi(r.PathValue("id"))

		if err != nil {
			var numErr *strconv.NumError
			if errors.As(err, &numErr) {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(
					Response{
						Message: "id haruslah berupa angka valid.",
						Data:    nil,
					},
				)
				return
			}

			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(
				Response{
					Message: "Bad request.",
					Data:    nil,
				},
			)
			return
		}

		checkLeaveQuery := `
			SELECT 
				l.id, 
				l.employee_id, 
				e.name, 
				l.start_date, 
				l.end_date, 
				l.status, 
				l.reason, 
				l.created_at
			FROM leave_requests l 
			JOIN employees e ON l.employee_id = e.id
			WHERE l.id = $1
		`

		var leave LeaveRequest

		if err := db.QueryRowContext(r.Context(), checkLeaveQuery, leave_id).Scan(
			&leave.ID,
			&leave.EmployeeID,
			&leave.EmployeeName,
			&leave.StartDate,
			&leave.EndDate,
			&leave.Status,
			&leave.Reason,
			&leave.CreatedAt,
		); err != nil {
			if err == sql.ErrNoRows {
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(Response{
					Message: "Data tidak ditemukan",
				})
				return
			} else {
				fmt.Printf("Error, gagal ambil data: %v", err)
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(Response{
					Message: "Gagal ambil data", Data: nil,
				})
				return
			}
		}

		if leave.Status != "pending" {
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(Response{
				Message: "Status sudah berubah menjadi " + leave.Status, Data: nil,
			})
			return
		}

		update_leave_rejected_query := `UPDATE leave_requests SET status = 'rejected', updated_at = now() WHERE id = $1`

		_, err = db.ExecContext(r.Context(), update_leave_rejected_query, leave_id)
		if err != nil {
			log.Println(fmt.Errorf("Gagal update status: %v", err))
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{
				Message: "Gagal update status",
				Data:    nil,
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Response{
			Message: "Berhasil reject",
			Data:    nil,
		})

	})

	fmt.Println("Server is lintening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Panicf("Gagal jalankan server: %v", err)
	}
}
