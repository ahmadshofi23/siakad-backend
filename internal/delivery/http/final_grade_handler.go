package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
)

type FinalGradeHandler struct {
	usecase domain.FinalGradeUsecase
}

func NewFinalGradeHandler(usecase domain.FinalGradeUsecase) *FinalGradeHandler {
	return &FinalGradeHandler{usecase: usecase}
}

func (h *FinalGradeHandler) Calculate(c *fiber.Ctx) error {
	studentID, err := strconv.ParseUint(c.Params("studentId"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid student ID", err.Error()))
	}

	classID, err := strconv.ParseUint(c.Query("class_id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("class_id is required", err.Error()))
	}

	academicYear := c.Query("academic_year", "2024/2025")
	semester := c.Query("semester", "ganjil")

	if err := h.usecase.Calculate(uint(studentID), uint(classID), academicYear, semester); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to calculate final grade", err.Error()))
	}

	return c.JSON(response.Success("Final grade calculated successfully", nil))
}

func (h *FinalGradeHandler) CalculateByClass(c *fiber.Ctx) error {
	classID, err := strconv.ParseUint(c.Params("classId"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid class ID", err.Error()))
	}

	academicYear := c.Query("academic_year", "2024/2025")
	semester := c.Query("semester", "ganjil")

	if err := h.usecase.CalculateByClass(uint(classID), academicYear, semester); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to calculate final grades", err.Error()))
	}

	return c.JSON(response.Success("Final grades calculated successfully", nil))
}

func (h *FinalGradeHandler) GetAll(c *fiber.Ctx) error {
	classID, _ := strconv.ParseUint(c.Query("class_id", "0"), 10, 32)
	academicYear := c.Query("academic_year", "")
	semester := c.Query("semester", "")

	grades, err := h.usecase.GetAll(uint(classID), academicYear, semester)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get final grades", err.Error()))
	}

	return c.JSON(response.Success("Final grades retrieved successfully", grades))
}

func (h *FinalGradeHandler) GetByStudent(c *fiber.Ctx) error {
	studentID, err := strconv.ParseUint(c.Params("studentId"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid student ID", err.Error()))
	}

	academicYear := c.Query("academic_year", "")
	semester := c.Query("semester", "")

	grades, err := h.usecase.GetByStudent(uint(studentID), academicYear, semester)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get final grades", err.Error()))
	}

	return c.JSON(response.Success("Final grades retrieved successfully", grades))
}

func (h *FinalGradeHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	grade, err := h.usecase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Final grade not found", err.Error()))
	}

	return c.JSON(response.Success("Final grade retrieved successfully", grade))
}

func (h *FinalGradeHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	var grade domain.FinalGrade
	if err := c.BodyParser(&grade); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := h.usecase.Update(uint(id), &grade); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to update final grade", err.Error()))
	}

	return c.JSON(response.Success("Final grade updated successfully", grade))
}

func (h *FinalGradeHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	if err := h.usecase.Delete(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete final grade", err.Error()))
	}

	return c.JSON(response.Success("Final grade deleted successfully", nil))
}
