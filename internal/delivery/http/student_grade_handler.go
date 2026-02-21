package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
)

type StudentGradeHandler struct {
	usecase domain.StudentGradeUsecase
}

func NewStudentGradeHandler(usecase domain.StudentGradeUsecase) *StudentGradeHandler {
	return &StudentGradeHandler{usecase: usecase}
}

func (h *StudentGradeHandler) Create(c *fiber.Ctx) error {
	var grade domain.StudentGrade
	if err := c.BodyParser(&grade); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	// Get user ID from context (set by auth middleware)
	userID, ok := c.Locals("user_id").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Unauthorized: invalid user context", nil))
	}
	grade.CreatedBy = userID

	if err := h.usecase.Create(&grade); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to create grade", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Grade created successfully", grade))
}

func (h *StudentGradeHandler) BulkCreate(c *fiber.Ctx) error {
	var input domain.BulkGradeInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	// Get user ID from context
	userID, ok := c.Locals("user_id").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Unauthorized: invalid user context", nil))
	}

	if err := h.usecase.BulkCreate(&input, userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to create grades", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Grades created successfully", nil))
}

func (h *StudentGradeHandler) GetAll(c *fiber.Ctx) error {
	classID, _ := strconv.ParseUint(c.Query("class_id", "0"), 10, 32)
	subjectID, _ := strconv.ParseUint(c.Query("subject_id", "0"), 10, 32)
	academicYear := c.Query("academic_year", "")
	semester := c.Query("semester", "")

	grades, err := h.usecase.GetAll(uint(classID), uint(subjectID), academicYear, semester)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get grades", err.Error()))
	}

	return c.JSON(response.Success("Grades retrieved successfully", grades))
}

func (h *StudentGradeHandler) GetByStudent(c *fiber.Ctx) error {
	studentID, err := strconv.ParseUint(c.Params("studentId"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid student ID", err.Error()))
	}

	academicYear := c.Query("academic_year", "")
	semester := c.Query("semester", "")

	grades, err := h.usecase.GetByStudent(uint(studentID), academicYear, semester)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get grades", err.Error()))
	}

	return c.JSON(response.Success("Grades retrieved successfully", grades))
}

func (h *StudentGradeHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	grade, err := h.usecase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Grade not found", err.Error()))
	}

	return c.JSON(response.Success("Grade retrieved successfully", grade))
}

func (h *StudentGradeHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	var grade domain.StudentGrade
	if err := c.BodyParser(&grade); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := h.usecase.Update(uint(id), &grade); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to update grade", err.Error()))
	}

	return c.JSON(response.Success("Grade updated successfully", grade))
}

func (h *StudentGradeHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	if err := h.usecase.Delete(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete grade", err.Error()))
	}

	return c.JSON(response.Success("Grade deleted successfully", nil))
}
