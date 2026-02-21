package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
)

type StudentExtracurricularHandler struct {
	usecase domain.StudentExtracurricularUsecase
}

func NewStudentExtracurricularHandler(usecase domain.StudentExtracurricularUsecase) *StudentExtracurricularHandler {
	return &StudentExtracurricularHandler{usecase: usecase}
}

func (h *StudentExtracurricularHandler) Assign(c *fiber.Ctx) error {
	var assignment domain.StudentExtracurricular
	if err := c.BodyParser(&assignment); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := h.usecase.Assign(&assignment); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to assign student to extracurricular", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Student assigned successfully", assignment))
}

func (h *StudentExtracurricularHandler) GetAll(c *fiber.Ctx) error {
	extracurricularID, _ := strconv.ParseUint(c.Query("extracurricular_id", "0"), 10, 32)
	academicYear := c.Query("academic_year", "")
	semester := c.Query("semester", "")

	assignments, err := h.usecase.GetAll(uint(extracurricularID), academicYear, semester)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get assignments", err.Error()))
	}

	return c.JSON(response.Success("Assignments retrieved successfully", assignments))
}

func (h *StudentExtracurricularHandler) GetByStudent(c *fiber.Ctx) error {
	studentID, err := strconv.ParseUint(c.Params("studentId"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid student ID", err.Error()))
	}

	academicYear := c.Query("academic_year", "")
	semester := c.Query("semester", "")

	assignments, err := h.usecase.GetByStudent(uint(studentID), academicYear, semester)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get assignments", err.Error()))
	}

	return c.JSON(response.Success("Assignments retrieved successfully", assignments))
}

func (h *StudentExtracurricularHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	assignment, err := h.usecase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Assignment not found", err.Error()))
	}

	return c.JSON(response.Success("Assignment retrieved successfully", assignment))
}

func (h *StudentExtracurricularHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	var assignment domain.StudentExtracurricular
	if err := c.BodyParser(&assignment); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := h.usecase.Update(uint(id), &assignment); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to update assignment", err.Error()))
	}

	return c.JSON(response.Success("Assignment updated successfully", assignment))
}

func (h *StudentExtracurricularHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	if err := h.usecase.Delete(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete assignment", err.Error()))
	}

	return c.JSON(response.Success("Assignment deleted successfully", nil))
}
