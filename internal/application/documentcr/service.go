package documentcr

import (
	"context"

	domaindoc "github.com/enterprise/fiber-ddd-skeleton/internal/domain/documentcr"
)

// Service ini "gerbang" use-case yang dipanggil sama layer HTTP. Sengaja
// dibikin interface, biar handler cuma perlu tau abstraksinya aja — pas
// nulis test, tinggal pasang fake/mock, gak perlu nyentuh infrastructure
// asli (database beneran) sama sekali.
type Service interface {
	List(ctx context.Context, in ListDocumentCRInput) ([]DocumentCROutput, error)
}

type service struct {
	queryRepo domaindoc.QueryRepository
}

// NewService nyambungin repository buat baca data (SQLX, reporting DB)
// jadi satu service.
func NewService(queryRepo domaindoc.QueryRepository) Service {
	return &service{queryRepo: queryRepo}
}

// List ngambil semua DocumentCR berdasarkan filter yang dikasih, terus
// deduplicate (satu document CR cuma muncul sekali) dan grouping
// PIC/Approval/Review berdasarkan department.
func (s *service) List(ctx context.Context, in ListDocumentCRInput) ([]DocumentCROutput, error) {
	params := domaindoc.QueryParams{
		StartDate:    in.StartDate,
		EndDate:      in.EndDate,
		RequesterNIK: in.RequesterNIK,
		ApprovalNIK:  in.ApprovalNIK,
		DocStatus:    in.DocStatus,
	}

	docs, err := s.queryRepo.FindAll(ctx, params)
	if err != nil {
		return nil, err
	}

	return s.buildResponse(docs), nil
}

// buildResponse deduplicate DocumentCR (satu ID cuma sekali) dan
// grouping PIC, Approval, Review berdasarkan department.
func (s *service) buildResponse(docs []domaindoc.DocumentCR) []DocumentCROutput {
	type docKey struct {
		id int64
	}

	seen := make(map[docKey]*DocumentCROutput)

	for _, d := range docs {
		key := docKey{id: d.ID}

		out, exists := seen[key]
		if !exists {
			out = &DocumentCROutput{
				ID:            d.ID,
				DocNumber:     d.DocNumber,
				Subject:       d.Subject,
				RequesterName: d.RequesterName,
				RequesterNik:  d.RequesterNik,
				DocStatus:     d.DocStatus,
				CreatedAt:     d.CreatedAt,
				PICs:          make([]GroupedPIC, 0),
				Approvals:     make([]GroupedApproval, 0),
				Reviews:       make([]GroupedReview, 0),
			}
			seen[key] = out
		}

		// Group PICs by department
		for _, pic := range d.PICs {
			out.PICs = appendOrGroupPIC(out.PICs, pic)
		}

		// Group Approvals by department
		for _, app := range d.Approvals {
			out.Approvals = appendOrGroupApproval(out.Approvals, app)
		}

		// Group Reviews by department
		for _, rev := range d.Reviews {
			out.Reviews = appendOrGroupReview(out.Reviews, rev)
		}
	}

	result := make([]DocumentCROutput, 0, len(seen))
	for _, out := range seen {
		result = append(result, *out)
	}
	return result
}

func appendOrGroupPIC(groups []GroupedPIC, pic domaindoc.Pic) []GroupedPIC {
	for i := range groups {
		if groups[i].Department == pic.Department {
			groups[i].Items = append(groups[i].Items, PICItem{
				ID:   pic.ID,
				Name: pic.PicName,
				NIK:  pic.PicNik,
			})
			return groups
		}
	}
	// Department belum ada, bikin baru
	return append(groups, GroupedPIC{
		Department: pic.Department,
		Items: []PICItem{{
			ID:   pic.ID,
			Name: pic.PicName,
			NIK:  pic.PicNik,
		}},
	})
}

func appendOrGroupApproval(groups []GroupedApproval, app domaindoc.Approval) []GroupedApproval {
	for i := range groups {
		if groups[i].Department == app.Department {
			groups[i].Items = append(groups[i].Items, ApprovalItem{
				ID:   app.ID,
				Name: app.ApprovalName,
				NIK:  app.ApprovalNik,
			})
			return groups
		}
	}
	return append(groups, GroupedApproval{
		Department: app.Department,
		Items: []ApprovalItem{{
			ID:   app.ID,
			Name: app.ApprovalName,
			NIK:  app.ApprovalNik,
		}},
	})
}

func appendOrGroupReview(groups []GroupedReview, rev domaindoc.Review) []GroupedReview {
	for i := range groups {
		if groups[i].Department == rev.Department {
			groups[i].Items = append(groups[i].Items, ReviewItem{
				ID:   rev.ID,
				Name: rev.ReviewName,
				NIK:  rev.ReviewNik,
			})
			return groups
		}
	}
	return append(groups, GroupedReview{
		Department: rev.Department,
		Items: []ReviewItem{{
			ID:   rev.ID,
			Name: rev.ReviewName,
			NIK:  rev.ReviewNik,
		}},
	})
}
