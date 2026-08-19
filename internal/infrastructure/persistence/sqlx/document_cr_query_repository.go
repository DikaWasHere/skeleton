package sqlx

import (
	"context"
	"fmt"
	"strings"
	"time"

	domaindoc "github.com/enterprise/fiber-ddd-skeleton/internal/domain/documentcr"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"
	"github.com/jmoiron/sqlx"
)

// documentCRRow adalah struct yang niruin kolom hasil query join
// antara trs_document_cr, trs_pic, trs_approval, dan trs_review.
type documentCRRow struct {
	// Document CR fields
	ID            int64     `db:"id"`
	DocNumber     string    `db:"doc_number"`
	Subject       string    `db:"subject"`
	RequesterName string    `db:"requester_name"`
	RequesterNik  string    `db:"requester_nik"`
	DocStatus     string    `db:"doc_status"`
	CreatedAt     time.Time `db:"created_at"`

	// PIC fields (nullable karena LEFT JOIN)
	PicID         *int64     `db:"pic_id"`
	PicName       *string    `db:"pic_name"`
	PicNik        *string    `db:"pic_nik"`
	PicDepartment *string    `db:"pic_department"`
	PicStatus     *string    `db:"pic_status"`
	PicCreatedAt  *time.Time `db:"pic_created_at"`

	// Approval fields (nullable karena LEFT JOIN)
	ApprovalID         *int64     `db:"approval_id"`
	ApprovalName       *string    `db:"approval_name"`
	ApprovalNik        *string    `db:"approval_nik"`
	ApprovalDepartment *string    `db:"approval_department"`
	ApprovalStatus     *string    `db:"approval_status"`
	ApprovalCreatedAt  *time.Time `db:"approval_created_at"`

	// Review fields (nullable karena LEFT JOIN)
	ReviewID         *int64     `db:"review_id"`
	ReviewName       *string    `db:"review_name"`
	ReviewNik        *string    `db:"review_nik"`
	ReviewDepartment *string    `db:"review_department"`
	ReviewStatus     *string    `db:"review_status"`
	ReviewCreatedAt  *time.Time `db:"review_created_at"`
}

type documentCrQueryRepository struct {
	db *sqlx.DB
}

// NewDocumentCRQueryRepository ini implementasi asli dari
// domaindoc.QueryRepository, pake SQLX buat ngobrol ke reporting
// (read) database PostgreSQL.
func NewDocumentCRQueryRepository(db *sqlx.DB) domaindoc.QueryRepository {
	return &documentCrQueryRepository{db: db}
}

// FindAll ngambil semua document CR beserta PIC, Approval, dan Review
// dalam SATU query — gak ada N+1. Deduplication dan grouping
// dilakukan di layer application/service.
func (r *documentCrQueryRepository) FindAll(ctx context.Context, params domaindoc.QueryParams) ([]domaindoc.DocumentCR, error) {
	var conditions []string
	var args []interface{}
	argIdx := 1

	// Filter tanggal menggunakan created_at
	if params.StartDate != nil && *params.StartDate != "" {
		startDate, err := time.Parse("2006-01-02", *params.StartDate)
		if err != nil {
			return nil, apperror.BadRequest("invalid start_date format, use YYYY-MM-DD")
		}
		conditions = append(conditions, fmt.Sprintf("tdc.created_at >= $%d", argIdx))
		args = append(args, startDate)
		argIdx++
	}

	if params.EndDate != nil && *params.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", *params.EndDate)
		if err != nil {
			return nil, apperror.BadRequest("invalid end_date format, use YYYY-MM-DD")
		}
		// Tambah 1 hari biar inclusive (semua record di hari end_date ikut)
		endDate = endDate.AddDate(0, 0, 1)
		conditions = append(conditions, fmt.Sprintf("tdc.created_at < $%d", argIdx))
		args = append(args, endDate)
		argIdx++
	}

	// Filter requester mencari tdc.requester_nik ATAU trs_pic.pic_nik
	// Pakai EXISTS biar gak kena masalah NULL dari LEFT JOIN
	if params.RequesterNIK != "" {
		conditions = append(conditions, fmt.Sprintf(
			`(tdc.requester_nik = $%[1]d OR EXISTS (
				SELECT 1 FROM trs_pic pic_f
				WHERE pic_f.doc_cr_id = tdc.id AND pic_f.pic_nik = $%[1]d
			))`, argIdx))
		args = append(args, params.RequesterNIK)
		argIdx++
	}

	// Filter approval mencari trs_approval.approval_nik
	// Pakai EXISTS biar konsisten dan aman dari NULL
	if params.ApprovalNIK != "" {
		conditions = append(conditions, fmt.Sprintf(
			`EXISTS (
				SELECT 1 FROM trs_approval app_f
				WHERE app_f.doc_cr_id = tdc.id AND app_f.approval_nik = $%[1]d
			)`, argIdx))
		args = append(args, params.ApprovalNIK)
		argIdx++
	}

	// Filter status menggunakan IN (ANY untuk PostgreSQL)
	if params.DocStatus != "" {
		statuses := strings.Split(params.DocStatus, ",")
		for i := range statuses {
			statuses[i] = strings.TrimSpace(statuses[i])
		}
		conditions = append(conditions, fmt.Sprintf("tdc.doc_status = ANY($%d)", argIdx))
		args = append(args, statuses)
		argIdx++
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT
			tdc.id,
			tdc.doc_number,
			tdc.subject,
			tdc.requester_name,
			tdc.requester_nik,
			tdc.doc_status,
			tdc.created_at,

			pic.id        AS pic_id,
			pic.pic_name  AS pic_name,
			pic.pic_nik   AS pic_nik,
			pic.department AS pic_department,
			pic.status    AS pic_status,
			pic.created_at AS pic_created_at,

			app.id              AS approval_id,
			app.approval_name   AS approval_name,
			app.approval_nik    AS approval_nik,
			app.department      AS approval_department,
			app.status          AS approval_status,
			app.created_at      AS approval_created_at,

			rev.id              AS review_id,
			rev.review_name     AS review_name,
			rev.review_nik      AS review_nik,
			rev.department      AS review_department,
			rev.status          AS review_status,
			rev.created_at      AS review_created_at
		FROM trs_document_cr tdc
		LEFT JOIN trs_pic pic ON pic.doc_cr_id = tdc.id
		LEFT JOIN trs_approval app ON app.doc_cr_id = tdc.id
		LEFT JOIN trs_review rev ON rev.doc_cr_id = tdc.id
		%s
		ORDER BY tdc.created_at DESC
	`, where)

	var rows []documentCRRow
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(query), args...); err != nil {
		return nil, apperror.Internal("failed to query document CR", err)
	}

	return toDomainList(rows), nil
}

// toDomainList mengubah rows hasil query menjadi slice DocumentCR
// dengan deduplication: satu DocumentCR ID cuma muncul sekali,
// tapi PIC/Approval/Review dikumpulkan semua.
func toDomainList(rows []documentCRRow) []domaindoc.DocumentCR {
	type docKey struct {
		id int64
	}
	docsMap := make(map[docKey]*domaindoc.DocumentCR)
	orderKeys := make([]docKey, 0)

	for _, row := range rows {
		key := docKey{id: row.ID}

		doc, exists := docsMap[key]
		if !exists {
			doc = &domaindoc.DocumentCR{
				ID:            row.ID,
				DocNumber:     row.DocNumber,
				Subject:       row.Subject,
				RequesterName: row.RequesterName,
				RequesterNik:  row.RequesterNik,
				DocStatus:     row.DocStatus,
				CreatedAt:     row.CreatedAt,
				PICs:          make([]domaindoc.Pic, 0),
				Approvals:     make([]domaindoc.Approval, 0),
				Reviews:       make([]domaindoc.Review, 0),
			}
			docsMap[key] = doc
			orderKeys = append(orderKeys, key)
		}

		// Append PIC jika ada (nullable karena LEFT JOIN)
		if row.PicID != nil {
			doc.PICs = append(doc.PICs, domaindoc.Pic{
				ID:         *row.PicID,
				DocCrID:    row.ID,
				PicName:    safeString(row.PicName),
				PicNik:     safeString(row.PicNik),
				Department: safeString(row.PicDepartment),
				Status:     safeString(row.PicStatus),
				CreatedAt:  safeTime(row.PicCreatedAt),
			})
		}

		// Append Approval jika ada
		if row.ApprovalID != nil {
			doc.Approvals = append(doc.Approvals, domaindoc.Approval{
				ID:           *row.ApprovalID,
				DocCrID:      row.ID,
				ApprovalName: safeString(row.ApprovalName),
				ApprovalNik:  safeString(row.ApprovalNik),
				Department:   safeString(row.ApprovalDepartment),
				Status:       safeString(row.ApprovalStatus),
				CreatedAt:    safeTime(row.ApprovalCreatedAt),
			})
		}

		// Append Review jika ada
		if row.ReviewID != nil {
			doc.Reviews = append(doc.Reviews, domaindoc.Review{
				ID:         *row.ReviewID,
				DocCrID:    row.ID,
				ReviewName: safeString(row.ReviewName),
				ReviewNik:  safeString(row.ReviewNik),
				Department: safeString(row.ReviewDepartment),
				Status:     safeString(row.ReviewStatus),
				CreatedAt:  safeTime(row.ReviewCreatedAt),
			})
		}
	}

	// Kembalikan dalam urutan asli (ORDER BY tdc.created_at DESC)
	result := make([]domaindoc.DocumentCR, 0, len(orderKeys))
	for _, key := range orderKeys {
		result = append(result, *docsMap[key])
	}
	return result
}

func safeString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func safeTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}
