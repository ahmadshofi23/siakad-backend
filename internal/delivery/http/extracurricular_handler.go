package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
)

type ExtracurricularHandler struct {
	usecase domain.ExtracurricularUsecase
}

func NewExtracurricularHandler(usecase domain.ExtracurricularUsecase) *ExtracurricularHandler {
	return &ExtracurricularHandler{usecase: usecase}
}

func (h *ExtracurricularHandler) Create(c *fiber.Ctx) error {
	var extracurricular domain.Extracurricular
	if err := c.BodyParser(&extracurricular); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := h.usecase.Create(&extracurricular); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to create extracurricular", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Extracurricular created successfully", extracurricular))
}

func (h *ExtracurricularHandler) GetAll(c *fiber.Ctx) error {
	activeOnly := c.Query("active_only", "false")
	
	var extracurriculars []domain.Extracurricular
	var err error
	
	if activeOnly == "true" {
		extracurriculars, err = h.usecase.GetActive()
	} else {
		extracurriculars, err = h.usecase.GetAll()
	}
	
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get extracurriculars", err.Error()))
	}

	return c.JSON(response.Success("Extracurriculars retrieved successfully", extracurriculars))
}

func (h *ExtracurricularHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	extracurricular, err := h.usecase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Extracurricular not found", err.Error()))
	}

	return c.JSON(response.Success("Extracurricular retrieved successfully", extracurricular))
}

func (h *ExtracurricularHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	var extracurricular domain.Extracurricular
	if err := c.BodyParser(&extracurricular); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := h.usecase.Update(uint(id), &extracurricular); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to update extracurricular", err.Error()))
	}

	return c.JSON(response.Success("Extracurricular updated successfully", extracurricular))
}

func (h *ExtracurricularHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	if err := h.usecase.Delete(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete extracurricular", err.Error()))
	}

	return c.JSON(response.Success("Extracurricular deleted successfully", nil))
}
