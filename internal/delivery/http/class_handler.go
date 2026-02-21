package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
	"siakad-backend/pkg/validator"
)

type ClassHandler struct {
	classUsecase domain.ClassUsecase
}

func NewClassHandler(classUsecase domain.ClassUsecase) *ClassHandler {
	return &ClassHandler{
		classUsecase: classUsecase,
	}
}

func (h *ClassHandler) Create(c *fiber.Ctx) error {
	var req domain.CreateClassRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	class, err := h.classUsecase.Create(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to create class", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Class created successfully", class))
}

func (h *ClassHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid class ID", err.Error()))
	}

	class, err := h.classUsecase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Class not found", err.Error()))
	}

	return c.JSON(response.Success("Class retrieved successfully", class))
}

func (h *ClassHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid class ID", err.Error()))
	}

	var req domain.UpdateClassRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	class, err := h.classUsecase.Update(uint(id), &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to update class", err.Error()))
	}

	return c.JSON(response.Success("Class updated successfully", class))
}

func (h *ClassHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid class ID", err.Error()))
	}

	if err := h.classUsecase.Delete(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete class", err.Error()))
	}

	return c.JSON(response.Success("Class deleted successfully", nil))
}

func (h *ClassHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "10"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	// Build filters from query parameters
	filters := make(map[string]interface{})
	if level := c.Query("level"); level != "" {
		if lvl, err := strconv.Atoi(level); err == nil {
			filters["level"] = lvl
		}
	}
	if academicYear := c.Query("academic_year"); academicYear != "" {
		filters["academic_year"] = academicYear
	}
	if semester := c.Query("semester"); semester != "" {
		filters["semester"] = semester
	}
	if homeroomTeacherID := c.Query("homeroom_teacher_id"); homeroomTeacherID != "" {
		if id, err := strconv.ParseUint(homeroomTeacherID, 10, 32); err == nil {
			filters["homeroom_teacher_id"] = uint(id)
		}
	}
	if isActive := c.Query("is_active"); isActive != "" {
		if active, err := strconv.ParseBool(isActive); err == nil {
			filters["is_active"] = active
		}
	}
	if search := c.Query("search"); search != "" {
		filters["search"] = search
	}

	classes, total, err := h.classUsecase.GetAll(page, perPage, filters)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get classes", err.Error()))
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

	return c.JSON(response.SuccessWithPagination("Classes retrieved successfully", classes, meta))
}
