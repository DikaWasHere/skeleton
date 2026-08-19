// Package handler ini yang "nerjemahin" request HTTP jadi panggilan
// use-case di layer application, terus hasilnya dibungkus lagi jadi
// response envelope standar. Handler sengaja dibikin tipis/simple —
// gak ada logic bisnis di sini, cuma parsing & manggil service doang.
package handler

import (
	appauth "github.com/enterprise/fiber-ddd-skeleton/internal/application/auth"
	"github.com/enterprise/fiber-ddd-skeleton/internal/interfaces/http/dto"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/response"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	service appauth.Service
}

func NewAuthHandler(service appauth.Service) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Fail(c, apperror.BadRequest("invalid request body"))
	}
	if err := validator.Struct(req); err != nil {
		return response.Fail(c, err)
	}

	tokens, err := h.service.Register(c.Context(), appauth.RegisterInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return response.Fail(c, apperror.As(err))
	}

	return response.Created(c, "registration successful", tokens)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Fail(c, apperror.BadRequest("invalid request body"))
	}
	if err := validator.Struct(req); err != nil {
		return response.Fail(c, err)
	}

	tokens, err := h.service.Login(c.Context(), appauth.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return response.Fail(c, apperror.As(err))
	}

	return response.OK(c, "login successful", tokens)
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req dto.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Fail(c, apperror.BadRequest("invalid request body"))
	}
	if err := validator.Struct(req); err != nil {
		return response.Fail(c, err)
	}

	tokens, err := h.service.Refresh(c.Context(), appauth.RefreshInput{RefreshToken: req.RefreshToken})
	if err != nil {
		return response.Fail(c, apperror.As(err))
	}

	return response.OK(c, "token refreshed", tokens)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var req dto.LogoutRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Fail(c, apperror.BadRequest("invalid request body"))
	}
	if err := validator.Struct(req); err != nil {
		return response.Fail(c, err)
	}

	if err := h.service.Logout(c.Context(), req.RefreshToken); err != nil {
		return response.Fail(c, apperror.As(err))
	}

	return response.NoContent(c)
}
