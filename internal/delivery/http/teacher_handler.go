package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
	"siakad-backend/pkg/validator"
)

type TeacherHandler struct {
	teacherUsecase domain.TeacherUsecase
}

func NewTeacherHandler(teacherUsecase domain.TeacherUsecase) *TeacherHandler {
	return &TeacherHandler{
		teacherUsecase: teacherUsecase,
	}
}

func (h *TeacherHandler) Create(c *fiber.Ctx) error {
	var req domain.CreateTeacherRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	teacher, err := h.teacherUsecase.Create(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to create teacher", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Teacher created successfully", teacher))
}

func (h *TeacherHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid teacher ID", err.Error()))
	}

	teacher, err := h.teacherUsecase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Teacher not found", err.Error()))
	}

	return c.JSON(response.Success("Teacher retrieved successfully", teacher))
}

func (h *TeacherHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid teacher ID", err.Error()))
	}

	var req domain.UpdateTeacherRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	teacher, err := h.teacherUsecase.Update(uint(id), &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to update teacher", err.Error()))
	}

	return c.JSON(response.Success("Teacher updated successfully", teacher))
}

func (h *TeacherHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid teacher ID", err.Error()))
	}

	if err := h.teacherUsecase.Delete(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete teacher", err.Error()))
	}

	return c.JSON(response.Success("Teacher deleted successfully", nil))
}

func (h *TeacherHandler) GetAll(c *fiber.Ctx) error {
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
	if userID := c.Query("user_id"); userID != "" {
		if id, err := strconv.ParseUint(userID, 10, 32); err == nil {
			filters["user_id"] = uint(id)
		}
	}
	if gender := c.Query("gender"); gender != "" {
		filters["gender"] = gender
	}
	if employmentStatus := c.Query("employment_status"); employmentStatus != "" {
		filters["employment_status"] = employmentStatus
	}
	if isActive := c.Query("is_active"); isActive != "" {
		if active, err := strconv.ParseBool(isActive); err == nil {
			filters["is_active"] = active
		}
	}
	if religion := c.Query("religion"); religion != "" {
		filters["religion"] = religion
	}
	if search := c.Query("search"); search != "" {
		filters["search"] = search
	}

	teachers, total, err := h.teacherUsecase.GetAll(page, perPage, filters)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get teachers", err.Error()))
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

	return c.JSON(response.SuccessWithPagination("Teachers retrieved successfully", teachers, meta))
}
