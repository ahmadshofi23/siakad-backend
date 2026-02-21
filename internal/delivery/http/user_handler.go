package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
	"siakad-backend/pkg/validator"
)

type UserHandler struct {
	userUsecase domain.UserUsecase
}

func NewUserHandler(userUsecase domain.UserUsecase) *UserHandler {
	return &UserHandler{
		userUsecase: userUsecase,
	}
}

func (h *UserHandler) Register(c *fiber.Ctx) error {
	var req domain.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	user, err := h.userUsecase.Register(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to register user", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("User registered successfully", user))
}

func (h *UserHandler) Login(c *fiber.Ctx) error {
	var req domain.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	result, err := h.userUsecase.Login(&req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Login failed", err.Error()))
	}

	return c.JSON(response.Success("Login successful", result))
}

func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid user ID", err.Error()))
	}

	user, err := h.userUsecase.GetProfile(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("User not found", err.Error()))
	}

	return c.JSON(response.Success("User profile retrieved successfully", user))
}

func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid user ID", err.Error()))
	}

	var req domain.UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	user, err := h.userUsecase.UpdateProfile(uint(id), &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to update profile", err.Error()))
	}

	return c.JSON(response.Success("Profile updated successfully", user))
}

func (h *UserHandler) ChangePassword(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid user ID", err.Error()))
	}

	var req domain.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	if err := h.userUsecase.ChangePassword(uint(id), &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to change password", err.Error()))
	}

	return c.JSON(response.Success("Password changed successfully", nil))
}

func (h *UserHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "10"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	users, total, err := h.userUsecase.GetAllUsers(page, perPage)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get users", err.Error()))
	}

	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	meta := response.PaginationMeta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	}

	return c.JSON(response.SuccessWithPagination("Users retrieved successfully", users, meta))
}

func (h *UserHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid user ID", err.Error()))
	}

	if err := h.userUsecase.DeleteUser(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete user", err.Error()))
	}

	return c.JSON(response.Success("User deleted successfully", nil))
}
