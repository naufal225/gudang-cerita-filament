package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"pengajuan-cuti/db"
	"pengajuan-cuti/internal/config"
	"pengajuan-cuti/internal/leave"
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
	var cfg *config.Config
	cfg = cfg.LoadConfig()

	db := db.Connect(cfg)

	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("Database tidak merespon: %v", err)
	}
	//*** SELESAI MEMBUKA KONEKSI KE DATABASE

	//
	leaveStore := leave.NewLeaveStore(db)
	leaveHandler := leave.NewLeaveHandler(leaveStore)

	//*** MULAI MENANGANI REQUEST
	mux := http.NewServeMux()

	mux.HandleFunc("GET /leaves", leaveHandler.GetLeaves)

	mux.HandleFunc("GET /leaves/{id}", leaveHandler.GetLeaveByID)

	mux.HandleFunc("POST /leaves", leaveHandler.CreateLeave)

	// yang harus dilakukan:
	// 1. ambil id leave
	// 2. cek id leave ada atau nggak, apakah masih pending
	// 3. cek apakah saldo cukup
	// 4. cek tanggal yang tumpang tindih (leave start date <= start date / end date <= leave end date )
	// 5. update status jadi approved
	// 6. kurangi leave balance
	// 7. return response
	mux.HandleFunc("PATCH /leaves/{id}/approve", leaveHandler.ApproveLeave)

	// yang harus dilakukan
	// 1. cek apakah leave request benar benar ada
	// 2. cek apakah status nya masih pending
	// 3. reject
	// 4. response
	mux.HandleFunc("PATCH /leaves/{id}/reject", leaveHandler.RejectLeave)

	fmt.Println("Server is lintening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Panicf("Gagal jalankan server: %v", err)
	}
}
