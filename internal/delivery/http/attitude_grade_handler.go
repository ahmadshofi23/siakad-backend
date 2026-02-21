package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
)

type AttitudeGradeHandler struct {
	usecase domain.AttitudeGradeUsecase
}

func NewAttitudeGradeHandler(usecase domain.AttitudeGradeUsecase) *AttitudeGradeHandler {
	return &AttitudeGradeHandler{usecase: usecase}
}

func (h *AttitudeGradeHandler) Create(c *fiber.Ctx) error {
	var grade domain.AttitudeGrade
	if err := c.BodyParser(&grade); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	// Get user ID from context
	userID, ok := c.Locals("user_id").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Unauthorized: invalid user context", nil))
	}
	grade.CreatedBy = userID

	if err := h.usecase.Create(&grade); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to create attitude grade", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Attitude grade created successfully", grade))
}

func (h *AttitudeGradeHandler) GetAll(c *fiber.Ctx) error {
	classID, _ := strconv.ParseUint(c.Query("class_id", "0"), 10, 32)
	academicYear := c.Query("academic_year", "")
	semester := c.Query("semester", "")

	grades, err := h.usecase.GetAll(uint(classID), academicYear, semester)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get attitude grades", err.Error()))
	}

	return c.JSON(response.Success("Attitude grades retrieved successfully", grades))
}

func (h *AttitudeGradeHandler) GetByStudent(c *fiber.Ctx) error {
	studentID, err := strconv.ParseUint(c.Params("studentId"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid student ID", err.Error()))
	}

	academicYear := c.Query("academic_year", "")
	semester := c.Query("semester", "")

	grades, err := h.usecase.GetByStudent(uint(studentID), academicYear, semester)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get attitude grades", err.Error()))
	}

	return c.JSON(response.Success("Attitude grades retrieved successfully", grades))
}

func (h *AttitudeGradeHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	grade, err := h.usecase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Attitude grade not found", err.Error()))
	}

	return c.JSON(response.Success("Attitude grade retrieved successfully", grade))
}

func (h *AttitudeGradeHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	var grade domain.AttitudeGrade
	if err := c.BodyParser(&grade); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := h.usecase.Update(uint(id), &grade); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to update attitude grade", err.Error()))
	}

	return c.JSON(response.Success("Attitude grade updated successfully", grade))
}

func (h *AttitudeGradeHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	if err := h.usecase.Delete(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete attitude grade", err.Error()))
	}

	return c.JSON(response.Success("Attitude grade deleted successfully", nil))
}
