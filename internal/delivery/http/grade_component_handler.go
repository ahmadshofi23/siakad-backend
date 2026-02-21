package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
)

type GradeComponentHandler struct {
	usecase domain.GradeComponentUsecase
}

func NewGradeComponentHandler(usecase domain.GradeComponentUsecase) *GradeComponentHandler {
	return &GradeComponentHandler{usecase: usecase}
}

func (h *GradeComponentHandler) Create(c *fiber.Ctx) error {
	var component domain.GradeComponent
	if err := c.BodyParser(&component); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := h.usecase.Create(&component); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to create grade component", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Grade component created successfully", component))
}

func (h *GradeComponentHandler) GetAll(c *fiber.Ctx) error {
	academicYear := c.Query("academic_year", "")
	semester := c.Query("semester", "")

	components, err := h.usecase.GetAll(academicYear, semester)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get grade components", err.Error()))
	}

	return c.JSON(response.Success("Grade components retrieved successfully", components))
}

func (h *GradeComponentHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	component, err := h.usecase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Grade component not found", err.Error()))
	}

	return c.JSON(response.Success("Grade component retrieved successfully", component))
}

func (h *GradeComponentHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	var component domain.GradeComponent
	if err := c.BodyParser(&component); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := h.usecase.Update(uint(id), &component); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to update grade component", err.Error()))
	}

	return c.JSON(response.Success("Grade component updated successfully", component))
}

func (h *GradeComponentHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	if err := h.usecase.Delete(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete grade component", err.Error()))
	}

	return c.JSON(response.Success("Grade component deleted successfully", nil))
}
