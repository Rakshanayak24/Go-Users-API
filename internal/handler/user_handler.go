package handler

import (
	"strconv"

	"github.com/example/go-users-api/internal/models"
	"github.com/example/go-users-api/internal/repository"
	"github.com/example/go-users-api/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// UserHandler handles HTTP requests for the /users resource.
type UserHandler struct {
	svc      service.UserService
	validate *validator.Validate
	logger   *zap.Logger
}

// New creates a new UserHandler.
func New(svc service.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		svc:      svc,
		validate: validator.New(),
		logger:   logger,
	}
}

// errorResponse is a helper to return a consistent error JSON body.
func errorResponse(c *fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(fiber.Map{"error": msg})
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.validate.Struct(req); err != nil {
		return errorResponse(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	resp, err := h.svc.CreateUser(c.Context(), req)
	if err != nil {
		h.logger.Error("CreateUser error", zap.Error(err))
		return errorResponse(c, fiber.StatusInternalServerError, "failed to create user")
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

// GetUserByID handles GET /users/:id
func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return errorResponse(c, fiber.StatusBadRequest, "invalid user id")
	}

	resp, err := h.svc.GetUserByID(c.Context(), id)
	if err != nil {
		if err == repository.ErrNotFound {
			return errorResponse(c, fiber.StatusNotFound, "user not found")
		}
		h.logger.Error("GetUserByID error", zap.Error(err))
		return errorResponse(c, fiber.StatusInternalServerError, "failed to fetch user")
	}
	return c.JSON(resp)
}

// UpdateUser handles PUT /users/:id
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return errorResponse(c, fiber.StatusBadRequest, "invalid user id")
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.validate.Struct(req); err != nil {
		return errorResponse(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	resp, err := h.svc.UpdateUser(c.Context(), id, req)
	if err != nil {
		if err == repository.ErrNotFound {
			return errorResponse(c, fiber.StatusNotFound, "user not found")
		}
		h.logger.Error("UpdateUser error", zap.Error(err))
		return errorResponse(c, fiber.StatusInternalServerError, "failed to update user")
	}
	return c.JSON(resp)
}

// DeleteUser handles DELETE /users/:id
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return errorResponse(c, fiber.StatusBadRequest, "invalid user id")
	}

	if err := h.svc.DeleteUser(c.Context(), id); err != nil {
		if err == repository.ErrNotFound {
			return errorResponse(c, fiber.StatusNotFound, "user not found")
		}
		h.logger.Error("DeleteUser error", zap.Error(err))
		return errorResponse(c, fiber.StatusInternalServerError, "failed to delete user")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ListUsers handles GET /users  (with optional ?page=&limit= pagination)
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	users, total, err := h.svc.ListUsers(c.Context(), page, limit)
	if err != nil {
		h.logger.Error("ListUsers error", zap.Error(err))
		return errorResponse(c, fiber.StatusInternalServerError, "failed to list users")
	}

	// Return an empty array instead of null when there are no users.
	if users == nil {
		users = []models.UserDetailResponse{}
	}

	return c.JSON(fiber.Map{
		"data":  users,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}
