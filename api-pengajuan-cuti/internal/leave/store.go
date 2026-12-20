package leave

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"pengajuan-cuti/internal/httpx"
	"time"
)

type LeaveStrore interface {
	GetLeaves(ctx context.Context) ([]LeaveRequest, error)
	GetLeaveByID(ctx context.Context, leave_id int) (*LeaveRequest, error)
	CreateLeave(ctx context.Context, employee_id int, startDate, endDate time.Time, reason string) error
	ApproveLeave(ctx context.Context, leave_id int) error
	RejectLeave(ctx context.Context, leave_id int) error
}

type leaveStore struct {
	DB *sql.DB
}

func NewLeaveStore(db *sql.DB) LeaveStrore {
	return &leaveStore{DB: db}
}

func (s *leaveStore) GetLeaves(ctx context.Context) ([]LeaveRequest, error) {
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

	rows, err := s.DB.QueryContext(ctx, query)
	if err != nil {
		fmt.Printf("Error, gagal ambil data: %v", err)

		return nil, fmt.Errorf("gagal ambil data leave requests: %w", httpx.ErrGetDataInternalServerError)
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

			return nil, fmt.Errorf("gagal scan data: %w", httpx.ErrScanInternalServerError)
		}

		results = append(results, lr)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal iterasi data: %w", httpx.ErrIterationInternalServerError)
	}

	return results, nil
}

func (s *leaveStore) GetLeaveByID(ctx context.Context, leave_id int) (*LeaveRequest, error) {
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
		`

	var leave_request LeaveRequest

	err := s.DB.QueryRowContext(ctx, query, leave_id).Scan(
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
			return nil, fmt.Errorf("leave request tidak ditemukan: %w", httpx.ErrNotFound)
		}

		return nil, fmt.Errorf("gagal mengambil data: %w", httpx.ErrGetDataInternalServerError)
	}

	return &leave_request, nil
}

func (s *leaveStore) CreateLeave(ctx context.Context, employee_id int, startDate, endDate time.Time, reason string) error {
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

	if err := s.DB.QueryRowContext(
		ctx,
		checkOverlapStartDateEndDateQuery,
		employee_id,
		startDate,
		endDate).
		Scan(&count_over_lapped); err != nil {
		if err == sql.ErrNoRows {
			// w.WriteHeader(http.StatusNotFound)
			// json.NewEncoder(w).Encode(Response{
			// 	Message: "Data tidak ditemukan",
			// })
			return fmt.Errorf("data karyawan tidak ditemukan: %w", httpx.ErrNotFound)
		} else {
			// fmt.Printf("Error, gagal ambil data: %v", err)
			// w.WriteHeader(http.StatusInternalServerError)
			// json.NewEncoder(w).Encode(Response{
			// 	Message: "Gagal ambil data", Data: nil,
			// })
			return fmt.Errorf("gagal ambil data: %w", httpx.ErrGetDataInternalServerError)
		}
	}

	if count_over_lapped != 0 {
		// w.WriteHeader(http.StatusConflict)
		// json.NewEncoder(w).Encode(Response{
		// 	Message: "leave request overlapped",
		// 	Data:    nil,
		// })
		return fmt.Errorf("request cuti overlap dengan request lain: %w", httpx.ErrOverlapt)
	}

	balance := 0
	leaveDays := int(endDate.Sub(startDate).Hours()/24) + 1

	checkEmployeeBalanceQuery := `SELECT leave_balances FROM employees WHERE id = $1`

	err := s.DB.QueryRowContext(ctx, checkEmployeeBalanceQuery, employee_id).Scan(&balance)

	if err == sql.ErrNoRows {
		// w.WriteHeader(http.StatusNotFound)
		// json.NewEncoder(w).Encode(Response{
		// 	Message: "Employee tidak ditemukan",
		// 	Data:    nil,
		// })
		return fmt.Errorf("data karyawan tidak ditemukan: %w", httpx.ErrNotFound)
	}

	if err != nil {
		// w.WriteHeader(http.StatusInternalServerError)
		// json.NewEncoder(w).Encode(Response{
		// 	Message: "Kesalahan server",
		// 	Data:    nil,
		// })
		return fmt.Errorf("gagal ambil data: %w", httpx.ErrGetDataInternalServerError)
	}

	if leaveDays > balance {
		// w.WriteHeader(http.StatusUnprocessableEntity)
		// json.NewEncoder(w).Encode(Response{
		// 	Message: fmt.Sprintf("Leave balance tidak cukup. Anda punya jatah %d hari, Anda mengajukan %d hari", balance, leaveDays),
		// 	Data:    nil,
		// })

		return fmt.Errorf("Leave balance tidak cukup. Anda punya jatah %d hari, Anda mengajukan %d hari: %w", balance, leaveDays, httpx.ErrInsufficientBalance)
	}

	insertQuery := `
			INSERT INTO leave_requests
				(employee_id, start_date, end_date, reason)
			VALUES ($1, $2, $3, $4)
		`

	if _, err := s.DB.ExecContext(ctx, insertQuery, employee_id, startDate, endDate, reason); err != nil {
		// w.WriteHeader(http.StatusInternalServerError)
		// json.NewEncoder(w).Encode(Response{
		// 	Message: "Gagal insert data", Data: nil,
		// })
		return fmt.Errorf("gagal insert data: %w", httpx.ErrCreateDataInternalServerError)
	}

	return nil
}

func (s *leaveStore) ApproveLeave(ctx context.Context, leave_id int) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		log.Println(fmt.Errorf("Gagal buka transaksi database: %v", err))

		return fmt.Errorf("gagal membuka transaksi: %w", httpx.ErrOpenTXInternalServerError)
	}

	defer tx.Rollback()

	var employee_id int
	var start, end time.Time
	var status string

	err = tx.QueryRowContext(ctx, "SELECT employee_id, start_date, end_date, status FROM leave_requests WHERE id = $1 FOR UPDATE", leave_id).Scan(
		&employee_id,
		&start,
		&end,
		&status,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("data tidak ditemukan: %w", httpx.ErrNotFound)
		}

		return fmt.Errorf("internal server error saat ambil data: %w", httpx.ErrGetDataInternalServerError)
	}

	if status != "pending" {
		return fmt.Errorf("status bukan pending: %w", httpx.ErrNotPending)
	}

	var leave_balances = 0

	checkEmployeeBalanceQuery := `SELECT leave_balances FROM employees WHERE id = $1 FOR UPDATE`

	if err := tx.QueryRowContext(ctx, checkEmployeeBalanceQuery, employee_id).Scan(&leave_balances); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("leave dengan id %d tidak ditemukan: %w", leave_id, httpx.ErrNotFound)
		} else {
			return fmt.Errorf("gagal mengambil data: %w", httpx.ErrGetDataInternalServerError)
		}
	}

	leave_days := int(end.Sub(start).Hours()/24) + 1

	if leave_days > leave_balances {
		return fmt.Errorf("Leave balance tidak cukup. Anda punya jatah %d hari, Anda mengajukan %d hari: %w", leave_balances, leave_days, httpx.ErrInsufficientBalance)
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

	if err := tx.QueryRowContext(
		ctx,
		checkOverlapStartDateEndDateQuery,
		employee_id,
		start,
		end,
		leave_id).
		Scan(&count_over_lapped); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("gagal mengambil data: %w", httpx.ErrNotFound)
		} else {
			return fmt.Errorf("internal server error saat mengambil data: %w", httpx.ErrGetDataInternalServerError)
		}
	}

	if count_over_lapped != 0 {
		return fmt.Errorf("request cuti overlap dengan request lain: %w", httpx.ErrOverlapt)
	}

	update_leave_approved_query := `UPDATE leave_requests SET status = 'approved', updated_at = now() WHERE id = $1`

	_, err = tx.ExecContext(ctx, update_leave_approved_query, leave_id)
	if err != nil {
		log.Println(fmt.Errorf("Gagal update status: %v", err))

		return fmt.Errorf("gagal update data: %w", httpx.ErrUpdateDataInternalServerError)
	}

	update_leave_balances_employee := `UPDATE employees SET leave_balances = leave_balances - $1, updated_at = now() WHERE id = $2`

	_, err = tx.ExecContext(ctx, update_leave_balances_employee, leave_days, employee_id)
	if err != nil {
		log.Println(fmt.Errorf("Gagal update leave balances: %v", err))

		return fmt.Errorf("gagal update data: %w", httpx.ErrUpdateDataInternalServerError)
	}

	err = tx.Commit()
	if err != nil {
		log.Println(fmt.Errorf("Gagal commit ke database: %v", err))

		return fmt.Errorf("gagal update data: %w", httpx.ErrUpdateDataInternalServerError)
	}

	return nil
}

func (s *leaveStore) RejectLeave(ctx context.Context, leave_id int) error {
	var leave *LeaveRequest

	leave, err := s.GetLeaveByID(ctx, leave_id)

	if err != nil {
		return err
	}

	if leave.Status != "pending" {
		// w.WriteHeader(http.StatusConflict)
		// json.NewEncoder(w).Encode(Response{
		// 	Message: "Status sudah berubah menjadi " + leave.Status, Data: nil,
		// })
		return fmt.Errorf("status bukan pending: %w", httpx.ErrNotPending)
	}

	update_leave_rejected_query := `UPDATE leave_requests SET status = 'rejected', updated_at = now() WHERE id = $1 AND status = 'pending'`

	res, err := s.DB.ExecContext(ctx, update_leave_rejected_query, leave_id)
	if err != nil {
		// log.Println(fmt.Errorf("Gagal update status: %v", err))
		// w.WriteHeader(http.StatusInternalServerError)
		// json.NewEncoder(w).Encode(Response{
		// 	Message: "Gagal update status",
		// 	Data:    nil,
		// })
		return fmt.Errorf("gagal update data: %w", httpx.ErrUpdateDataInternalServerError)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal update data: %w", httpx.ErrUpdateDataInternalServerError)
	}

	if n == 0 {
		if _, err := s.GetLeaveByID(ctx, leave_id); err != nil {
			return fmt.Errorf("internal server error gagal ambil data: %w", httpx.ErrGetDataInternalServerError)
		}
		return fmt.Errorf("status bukan pending: %w", httpx.ErrNotPending)
	}

	return nil
}
