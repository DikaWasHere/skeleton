package handler

import (
	"math"

	appuser "github.com/enterprise/fiber-ddd-skeleton/internal/application/user"
	"github.com/enterprise/fiber-ddd-skeleton/internal/interfaces/http/dto"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/response"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/validator"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserHandler struct {
	service appuser.Service
}

func NewUserHandler(service appuser.Service) *UserHandler {
	return &UserHandler{service: service}
}

// Me balikin profil user yang lagi login sekarang, diidentifikasi dari
// claim JWT yang udah "dititip" ke context sama middleware auth.
func (h *UserHandler) Me(c *fiber.Ctx) error {
	userID, err := currentUserID(c)
	if err != nil {
		return response.Fail(c, err)
	}

	u, svcErr := h.service.GetByID(c.Context(), userID)
	if svcErr != nil {
		return response.Fail(c, apperror.As(svcErr))
	}

	return response.OK(c, "profile retrieved", u)
}

func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperror.BadRequest("invalid user id"))
	}

	u, svcErr := h.service.GetByID(c.Context(), id)
	if svcErr != nil {
		return response.Fail(c, apperror.As(svcErr))
	}

	return response.OK(c, "user retrieved", u)
}

func (h *UserHandler) List(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	search := c.Query("search")

	users, total, err := h.service.List(c.Context(), appuser.ListUsersInput{
		Page:     page,
		PageSize: pageSize,
		Search:   search,
	})
	if err != nil {
		return response.Fail(c, apperror.As(err))
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	return response.Paginated(c, "users retrieved", users, &response.Meta{
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
		TotalPages: totalPages,
	})
}

func (h *UserHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperror.BadRequest("invalid user id"))
	}

	var req dto.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Fail(c, apperror.BadRequest("invalid request body"))
	}
	if err := validator.Struct(req); err != nil {
		return response.Fail(c, err)
	}

	u, svcErr := h.service.Update(c.Context(), id, appuser.UpdateUserInput{Name: req.Name})
	if svcErr != nil {
		return response.Fail(c, apperror.As(svcErr))
	}

	return response.OK(c, "user updated", u)
}

func (h *UserHandler) Deactivate(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperror.BadRequest("invalid user id"))
	}

	if svcErr := h.service.Deactivate(c.Context(), id); svcErr != nil {
		return response.Fail(c, apperror.As(svcErr))
	}

	return response.NoContent(c)
}
