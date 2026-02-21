package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
	"siakad-backend/pkg/validator"
)

type SubjectHandler struct {
	subjectUsecase domain.SubjectUsecase
}

func NewSubjectHandler(subjectUsecase domain.SubjectUsecase) *SubjectHandler {
	return &SubjectHandler{
		subjectUsecase: subjectUsecase,
	}
}

func (h *SubjectHandler) Create(c *fiber.Ctx) error {
	var req domain.CreateSubjectRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	subject, err := h.subjectUsecase.Create(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to create subject", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Subject created successfully", subject))
}

func (h *SubjectHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid subject ID", err.Error()))
	}

	subject, err := h.subjectUsecase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Subject not found", err.Error()))
	}

	return c.JSON(response.Success("Subject retrieved successfully", subject))
}

func (h *SubjectHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid subject ID", err.Error()))
	}

	var req domain.UpdateSubjectRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	subject, err := h.subjectUsecase.Update(uint(id), &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to update subject", err.Error()))
	}

	return c.JSON(response.Success("Subject updated successfully", subject))
}

func (h *SubjectHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid subject ID", err.Error()))
	}

	if err := h.subjectUsecase.Delete(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete subject", err.Error()))
	}

	return c.JSON(response.Success("Subject deleted successfully", nil))
}

func (h *SubjectHandler) GetAll(c *fiber.Ctx) error {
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
	if category := c.Query("category"); category != "" {
		filters["category"] = category
	}
	if curriculum := c.Query("curriculum"); curriculum != "" {
		filters["curriculum"] = curriculum
	}
	if isActive := c.Query("is_active"); isActive != "" {
		if active, err := strconv.ParseBool(isActive); err == nil {
			filters["is_active"] = active
		}
	}
	if search := c.Query("search"); search != "" {
		filters["search"] = search
	}

	subjects, total, err := h.subjectUsecase.GetAll(page, perPage, filters)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get subjects", err.Error()))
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

	return c.JSON(response.SuccessWithPagination("Subjects retrieved successfully", subjects, meta))
}
