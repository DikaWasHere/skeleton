package handler

import (
	appdoc "github.com/enterprise/fiber-ddd-skeleton/internal/application/documentcr"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/response"
	"github.com/gofiber/fiber/v2"
)

type DocumentCRHandler struct {
	service appdoc.Service
}

func NewDocumentCRHandler(service appdoc.Service) *DocumentCRHandler {
	return &DocumentCRHandler{service: service}
}

// GetAll menangani POST /api/v1/doc-cr — ngambil semua document CR
// berdasarkan filter yang dikasih lewat query parameters.
func (h *DocumentCRHandler) GetAll(c *fiber.Ctx) error {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	requesterNIK := c.Query("requester_nik")
	approvalNIK := c.Query("approval_nik")
	docStatus := c.Query("doc_status")

	// Validasi format tanggal jika dikasih
	if startDate != "" {
		if err := validateDateFormat(startDate); err != nil {
			return response.Fail(c, err)
		}
	}
	if endDate != "" {
		if err := validateDateFormat(endDate); err != nil {
			return response.Fail(c, err)
		}
	}

	// Validasi: start_date harus <= end_date
	if startDate != "" && endDate != "" {
		if startDate > endDate {
			return response.Fail(c, apperror.BadRequest("start_date must not be after end_date"))
		}
	}

	results, err := h.service.List(c.Context(), appdoc.ListDocumentCRInput{
		StartDate:    toPtr(startDate),
		EndDate:      toPtr(endDate),
		RequesterNIK: requesterNIK,
		ApprovalNIK:  approvalNIK,
		DocStatus:    docStatus,
	})
	if err != nil {
		return response.Fail(c, apperror.As(err))
	}

	return response.OK(c, "success", results)
}

func validateDateFormat(s string) *apperror.AppError {
	if len(s) != 10 {
		return apperror.BadRequest("invalid date format, use YYYY-MM-DD")
	}
	// Cek format: harus ada '-' di posisi yang benar
	if s[4] != '-' || s[7] != '-' {
		return apperror.BadRequest("invalid date format, use YYYY-MM-DD")
	}
	return nil
}

func toPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}


