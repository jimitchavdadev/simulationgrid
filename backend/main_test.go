package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	_ "github.com/lib/pq"
)

func TestComputeSimulationMetrics(t *testing.T) {
	dur1, err1 := computeSimulationMetrics("OpenFOAM-RANS", 8, 1000, 42)
	dur2, err2 := computeSimulationMetrics("OpenFOAM-RANS", 16, 1000, 42)
	if dur1 <= dur2 {
		t.Fatalf("expected higher CPU limit to reduce duration: dur1=%d dur2=%d", dur1, dur2)
	}
	if err1 <= 0 || err2 <= 0 {
		t.Fatalf("expected positive convergence error, got %v %v", err1, err2)
	}
}

func TestSimulationGridAPIScheduleAndMetrics(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://simulationgrid:simulationgrid_dev_password@127.0.0.1:16305/simulationgrid?sslmode=disable"
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("db open: %v", err)
	}
	defer db.Close()
	if err := initSchema(db); err != nil {
		t.Fatalf("initSchema: %v", err)
	}

	handler := newMux(db)

	// Invalid solver rejected with 422
	badReq := httptest.NewRequest(http.MethodPost, "/api/experiments", bytes.NewReader([]byte(`{"name":"Bad","solver":"FakeSolver","cpu_limit":8,"mem_mb":4096,"iterations":1000}`)))
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for unsupported solver, got %d", badRec.Code)
	}

	expPayload := []byte(`{"name":"Plasma MHD Sweep","solver":"MHD-FV","cpu_limit":8,"mem_mb":4096,"iterations":2000}`)
	req := httptest.NewRequest(http.MethodPost, "/api/experiments", bytes.NewReader(expPayload))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create experiment expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var expResp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &expResp)
	expID := int(expResp["id"].(float64))

	jobPayload, _ := json.Marshal(map[string]int{"experiment_id": expID, "seed": 99})
	req2 := httptest.NewRequest(http.MethodPost, "/api/jobs/schedule", bytes.NewReader(jobPayload))
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusCreated {
		t.Fatalf("schedule job expected 201, got %d: %s", rec2.Code, rec2.Body.String())
	}

	// Nonexistent experiment returns 404
	missPayload, _ := json.Marshal(map[string]int{"experiment_id": 999999, "seed": 1})
	reqMiss := httptest.NewRequest(http.MethodPost, "/api/jobs/schedule", bytes.NewReader(missPayload))
	recMiss := httptest.NewRecorder()
	handler.ServeHTTP(recMiss, reqMiss)
	if reqMiss != nil && recMiss.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing experiment, got %d", recMiss.Code)
	}

	req3 := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK || !strings.Contains(rec3.Body.String(), "simulationgrid_jobs_total") {
		t.Fatalf("metrics check failed: %d %s", rec3.Code, rec3.Body.String())
	}
}
