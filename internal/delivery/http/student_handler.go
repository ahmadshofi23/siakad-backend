package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
	"siakad-backend/pkg/validator"
)

type StudentHandler struct {
	studentUsecase domain.StudentUsecase
}

func NewStudentHandler(studentUsecase domain.StudentUsecase) *StudentHandler {
	return &StudentHandler{
		studentUsecase: studentUsecase,
	}
}

func (h *StudentHandler) Create(c *fiber.Ctx) error {
	var req domain.CreateStudentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	student, err := h.studentUsecase.Create(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to create student", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Student created successfully", student))
}

func (h *StudentHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid student ID", err.Error()))
	}

	student, err := h.studentUsecase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Student not found", err.Error()))
	}

	return c.JSON(response.Success("Student retrieved successfully", student))
}

func (h *StudentHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid student ID", err.Error()))
	}

	var req domain.UpdateStudentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	student, err := h.studentUsecase.Update(uint(id), &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to update student", err.Error()))
	}

	return c.JSON(response.Success("Student updated successfully", student))
}

func (h *StudentHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid student ID", err.Error()))
	}

	if err := h.studentUsecase.Delete(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete student", err.Error()))
	}

	return c.JSON(response.Success("Student deleted successfully", nil))
}

func (h *StudentHandler) GetAll(c *fiber.Ctx) error {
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
	if classID := c.Query("class_id"); classID != "" {
		if id, err := strconv.ParseUint(classID, 10, 32); err == nil {
			filters["class_id"] = uint(id)
		}
	}
	if gender := c.Query("gender"); gender != "" {
		filters["gender"] = gender
	}
	if status := c.Query("status"); status != "" {
		filters["status"] = status
	}
	if religion := c.Query("religion"); religion != "" {
		filters["religion"] = religion
	}
	if search := c.Query("search"); search != "" {
		filters["search"] = search
	}

	students, total, err := h.studentUsecase.GetAll(page, perPage, filters)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get students", err.Error()))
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

	return c.JSON(response.SuccessWithPagination("Students retrieved successfully", students, meta))
}
