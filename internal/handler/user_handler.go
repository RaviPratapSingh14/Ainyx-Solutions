package handler

import (
	"errors"
	"strconv"

	"ravi-backend/internal/models"
	"ravi-backend/internal/repository"
	"ravi-backend/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type UserHandler struct {
	service  service.UserService
	validate *validator.Validate
	logger   *zap.Logger
}

func NewUserHandler(service service.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		service:  service,
		validate: validator.New(),
		logger:   logger,
	}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.UserRequest
	if err := c.BodyParser(&req); err != nil {
		return h.badRequest(c, "invalid request body", err)
	}
	if err := h.validate.Struct(req); err != nil {
		return h.badRequest(c, "name and dob are required; dob must use YYYY-MM-DD", err)
	}

	user, err := h.service.Create(c.Context(), req)
	if err != nil {
		return h.handleError(c, err)
	}

	h.logger.Info("user created", zap.Int32("user_id", user.ID))
	return c.Status(fiber.StatusCreated).JSON(user)
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return h.badRequest(c, "invalid user id", err)
	}

	user, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(user)
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	page, err := parseQueryInt(c, "page", 1)
	if err != nil || page < 1 {
		return h.badRequest(c, "page must be a positive integer", err)
	}
	limit, err := parseQueryInt(c, "limit", 10)
	if err != nil || limit < 1 {
		return h.badRequest(c, "limit must be a positive integer", err)
	}

	users, err := h.service.List(c.Context(), int32(page), int32(limit))
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(users)
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return h.badRequest(c, "invalid user id", err)
	}

	var req models.UserRequest
	if err := c.BodyParser(&req); err != nil {
		return h.badRequest(c, "invalid request body", err)
	}
	if err := h.validate.Struct(req); err != nil {
		return h.badRequest(c, "name and dob are required; dob must use YYYY-MM-DD", err)
	}

	user, err := h.service.Update(c.Context(), id, req)
	if err != nil {
		return h.handleError(c, err)
	}

	h.logger.Info("user updated", zap.Int32("user_id", user.ID))
	return c.JSON(user)
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return h.badRequest(c, "invalid user id", err)
	}

	if err := h.service.Delete(c.Context(), id); err != nil {
		return h.handleError(c, err)
	}

	h.logger.Info("user deleted", zap.Int32("user_id", id))
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) badRequest(c *fiber.Ctx, message string, err error) error {
	h.logger.Warn("request failed", zap.String("reason", message), zap.Error(err))
	return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: message})
}

func (h *UserHandler) handleError(c *fiber.Ctx, err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		h.logger.Warn("request failed", zap.Error(err))
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{Error: "user not found"})
	}

	h.logger.Error("request failed", zap.Error(err))
	return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: "internal server error"})
}

func parseID(c *fiber.Ctx) (int32, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 32)
	if err != nil || id < 1 {
		return 0, strconv.ErrSyntax
	}
	return int32(id), nil
}

func parseQueryInt(c *fiber.Ctx, key string, fallback int) (int, error) {
	raw := c.Query(key)
	if raw == "" {
		return fallback, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}
	return value, nil
}
