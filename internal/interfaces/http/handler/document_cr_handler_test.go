package handler

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	appdoc "github.com/enterprise/fiber-ddd-skeleton/internal/application/documentcr"
	"github.com/gofiber/fiber/v2"
)

// mockDocumentCRService mengimplementasi appdoc.Service interface
// buat keperluan testing tanpa nyentuh database.
type mockDocumentCRService struct{}

func (m *mockDocumentCRService) List(_ context.Context, _ appdoc.ListDocumentCRInput) ([]appdoc.DocumentCROutput, error) {
	now := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)
	return []appdoc.DocumentCROutput{
		{
			ID:            1,
			DocNumber:     "DCR-001",
			Subject:       "Perubahan Spesifikasi",
			RequesterName: "Budi Santoso",
			RequesterNik:  "NIK001",
			DocStatus:     "draft",
			CreatedAt:     now,
			PICs: []appdoc.GroupedPIC{
				{
					Department: "Engineering",
					Items: []appdoc.PICItem{
						{ID: 1, Name: "Andi", NIK: "NIK010"},
					},
				},
			},
			Approvals: []appdoc.GroupedApproval{
				{
					Department: "Engineering",
					Items: []appdoc.ApprovalItem{
						{ID: 1, Name: "Manager Eng", NIK: "NIK020"},
					},
				},
			},
			Reviews: []appdoc.GroupedReview{
				{
					Department: "Quality",
					Items: []appdoc.ReviewItem{
						{ID: 1, Name: "Reviewer QA", NIK: "NIK030"},
					},
				},
			},
		},
	}, nil
}

// mockEmptyDocumentCRService return data kosong
type mockEmptyDocumentCRService struct{}

func (m *mockEmptyDocumentCRService) List(_ context.Context, _ appdoc.ListDocumentCRInput) ([]appdoc.DocumentCROutput, error) {
	return []appdoc.DocumentCROutput{}, nil
}

// --- Response envelope yang sesuai skeleton ---
type responseEnvelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
	Error   *responseError  `json:"error,omitempty"`
}

type responseError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// --- Data structures yang ada di dalam data ---
type docCRData struct {
	ID            int64             `json:"id"`
	DocNumber     string            `json:"doc_number"`
	Subject       string            `json:"subject"`
	RequesterName string            `json:"requester_name"`
	RequesterNik  string            `json:"requester_nik"`
	DocStatus     string            `json:"doc_status"`
	CreatedAt     string            `json:"created_at"`
	PICs          []groupedData     `json:"pics"`
	Approvals     []groupedData     `json:"approvals"`
	Reviews       []groupedData     `json:"reviews"`
}

type groupedData struct {
	Department string          `json:"department"`
	Items      json.RawMessage `json:"items"`
}

// TestDocumentCRResponseContract memverifikasi bahwa response format
// dari endpoint POST /api/v1/doc-cr cocok dengan yang diharapkan client.
func TestDocumentCRResponseContract(t *testing.T) {
	app := fiber.New()
	handler := NewDocumentCRHandler(&mockDocumentCRService{})
	app.Post("/api/v1/doc-cr", handler.GetAll)

	req := httptest.NewRequest("POST", "/api/v1/doc-cr", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to test request: %v", err)
	}

	// 1. Verifikasi HTTP status code
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	// 2. Parse response envelope
	var envelope responseEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// 3. Verifikasi envelope fields
	if !envelope.Success {
		t.Error("expected success=true")
	}
	if envelope.Message != "success" {
		t.Errorf("expected message='success', got '%s'", envelope.Message)
	}
	if envelope.Error != nil {
		t.Errorf("expected error=null, got %+v", envelope.Error)
	}

	// 4. Parse data array
	var dataArr []docCRData
	if err := json.Unmarshal(envelope.Data, &dataArr); err != nil {
		t.Fatalf("failed to decode data array: %v", err)
	}

	// 5. Verifikasi data tidak kosong
	if len(dataArr) == 0 {
		t.Fatal("expected at least 1 document CR in data")
	}

	doc := dataArr[0]

	// 6. Verifikasi field-field utama DocumentCR
	if doc.ID != 1 {
		t.Errorf("expected doc id=1, got %d", doc.ID)
	}
	if doc.DocNumber != "DCR-001" {
		t.Errorf("expected doc_number='DCR-001', got '%s'", doc.DocNumber)
	}
	if doc.Subject != "Perubahan Spesifikasi" {
		t.Errorf("expected subject='Perubahan Spesifikasi', got '%s'", doc.Subject)
	}
	if doc.RequesterName != "Budi Santoso" {
		t.Errorf("expected requester_name='Budi Santoso', got '%s'", doc.RequesterName)
	}
	if doc.RequesterNik != "NIK001" {
		t.Errorf("expected requester_nik='NIK001', got '%s'", doc.RequesterNik)
	}
	if doc.DocStatus != "draft" {
		t.Errorf("expected doc_status='draft', got '%s'", doc.DocStatus)
	}
	if doc.CreatedAt == "" {
		t.Error("expected created_at to be non-empty")
	}

	// 7. Verifikasi grouping PIC by department
	if len(doc.PICs) != 1 {
		t.Fatalf("expected 1 PIC group, got %d", len(doc.PICs))
	}
	if doc.PICs[0].Department != "Engineering" {
		t.Errorf("expected PIC department='Engineering', got '%s'", doc.PICs[0].Department)
	}
	var picItems []appdoc.PICItem
	if err := json.Unmarshal(doc.PICs[0].Items, &picItems); err != nil {
		t.Fatalf("failed to decode PIC items: %v", err)
	}
	if len(picItems) != 1 {
		t.Fatalf("expected 1 PIC item, got %d", len(picItems))
	}
	if picItems[0].Name != "Andi" {
		t.Errorf("expected PIC name='Andi', got '%s'", picItems[0].Name)
	}

	// 8. Verifikasi grouping Approval by department
	if len(doc.Approvals) != 1 {
		t.Fatalf("expected 1 Approval group, got %d", len(doc.Approvals))
	}
	if doc.Approvals[0].Department != "Engineering" {
		t.Errorf("expected Approval department='Engineering', got '%s'", doc.Approvals[0].Department)
	}

	// 9. Verifikasi grouping Review by department
	if len(doc.Reviews) != 1 {
		t.Fatalf("expected 1 Review group, got %d", len(doc.Reviews))
	}
	if doc.Reviews[0].Department != "Quality" {
		t.Errorf("expected Review department='Quality', got '%s'", doc.Reviews[0].Department)
	}

	t.Log("✅ Response contract verified successfully")
}

// TestDocumentCRResponseEmptyData memverifikasi response saat tidak ada data.
func TestDocumentCRResponseEmptyData(t *testing.T) {
	app := fiber.New()
	handler := NewDocumentCRHandler(&mockEmptyDocumentCRService{})
	app.Post("/api/v1/doc-cr", handler.GetAll)

	req := httptest.NewRequest("POST", "/api/v1/doc-cr", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to test request: %v", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var envelope responseEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !envelope.Success {
		t.Error("expected success=true")
	}
	if envelope.Message != "success" {
		t.Errorf("expected message='success', got '%s'", envelope.Message)
	}

	// Data harus berupa array kosong, bukan null
	var dataArr []docCRData
	if err := json.Unmarshal(envelope.Data, &dataArr); err != nil {
		t.Fatalf("failed to decode data array: %v", err)
	}
	if len(dataArr) != 0 {
		t.Errorf("expected empty data array, got %d items", len(dataArr))
	}

	t.Log("✅ Empty data response contract verified")
}

// TestDocumentCRInvalidDateFormat memverifikasi error response untuk format tanggal invalid.
func TestDocumentCRInvalidDateFormat(t *testing.T) {
	app := fiber.New()
	handler := NewDocumentCRHandler(&mockDocumentCRService{})
	app.Post("/api/v1/doc-cr", handler.GetAll)

	req := httptest.NewRequest("POST", "/api/v1/doc-cr?start_date=2026/01/15", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to test request: %v", err)
	}

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("expected status 400, got %d", resp.StatusCode)
	}

	var envelope responseEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if envelope.Success {
		t.Error("expected success=false for invalid date")
	}
	if envelope.Error == nil {
		t.Fatal("expected error object in response")
	}
	if envelope.Error.Code != "BAD_REQUEST" {
		t.Errorf("expected error code='BAD_REQUEST', got '%s'", envelope.Error.Code)
	}

	t.Log("✅ Invalid date format error contract verified")
}

// TestDocumentCRStartDateAfterEndDate memverifikasi error start_date > end_date.
func TestDocumentCRStartDateAfterEndDate(t *testing.T) {
	app := fiber.New()
	handler := NewDocumentCRHandler(&mockDocumentCRService{})
	app.Post("/api/v1/doc-cr", handler.GetAll)

	req := httptest.NewRequest("POST", "/api/v1/doc-cr?start_date=2026-12-31&end_date=2026-01-01", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to test request: %v", err)
	}

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("expected status 400, got %d", resp.StatusCode)
	}

	var envelope responseEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if envelope.Success {
		t.Error("expected success=false")
	}
	if envelope.Error == nil {
		t.Fatal("expected error object in response")
	}
	if envelope.Error.Message != "start_date must not be after end_date" {
		t.Errorf("unexpected error message: '%s'", envelope.Error.Message)
	}

	t.Log("✅ start_date > end_date error contract verified")
}

// TestDocumentCRJSONStructure mencetak JSON response lengkap buat visual verification.
func TestDocumentCRJSONStructure(t *testing.T) {
	app := fiber.New()
	handler := NewDocumentCRHandler(&mockDocumentCRService{})
	app.Post("/api/v1/doc-cr", handler.GetAll)

	req := httptest.NewRequest("POST", "/api/v1/doc-cr", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to test request: %v", err)
	}

	var raw map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		t.Fatalf("failed to decode: %v", err)
	}

	pretty, _ := json.MarshalIndent(raw, "", "  ")
	t.Logf("Response JSON:\n%s", string(pretty))
}
