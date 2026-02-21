package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
	"siakad-backend/pkg/validator"
)

type StudentAttendanceHandler struct {
	attendanceUsecase domain.StudentAttendanceUsecase
}

func NewStudentAttendanceHandler(attendanceUsecase domain.StudentAttendanceUsecase) *StudentAttendanceHandler {
	return &StudentAttendanceHandler{
		attendanceUsecase: attendanceUsecase,
	}
}

func (h *StudentAttendanceHandler) Create(c *fiber.Ctx) error {
	// Get userID from context (set by auth middleware)
	userIDVal, ok := c.Locals("user_id").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Unauthorized: invalid user context", nil))
	}
	userID := int(userIDVal)

	var req domain.CreateStudentAttendanceRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	attendance, err := h.attendanceUsecase.CreateAttendance(userID, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to create attendance", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Attendance created successfully", attendance))
}

func (h *StudentAttendanceHandler) BulkCreate(c *fiber.Ctx) error {
	// Get userID from context (set by auth middleware)
	userIDVal, ok := c.Locals("user_id").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Unauthorized: invalid user context", nil))
	}
	userID := int(userIDVal)

	var req domain.BulkStudentAttendanceRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	attendances, err := h.attendanceUsecase.BulkCreateAttendance(userID, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to create bulk attendance", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Bulk attendance created successfully", attendances))
}

func (h *StudentAttendanceHandler) GetAll(c *fiber.Ctx) error {
	attendances, err := h.attendanceUsecase.GetAllAttendances()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to retrieve attendances", err.Error()))
	}

	return c.JSON(response.Success("Attendances retrieved successfully", attendances))
}

func (h *StudentAttendanceHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid attendance ID", err.Error()))
	}

	attendance, err := h.attendanceUsecase.GetAttendanceByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Attendance not found", err.Error()))
	}

	return c.JSON(response.Success("Attendance retrieved successfully", attendance))
}

func (h *StudentAttendanceHandler) GetByStudent(c *fiber.Ctx) error {
	studentID, err := strconv.Atoi(c.Params("studentId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid student ID", err.Error()))
	}

	attendances, err := h.attendanceUsecase.GetAttendancesByStudent(studentID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to retrieve attendances", err.Error()))
	}

	return c.JSON(response.Success("Attendances retrieved successfully", attendances))
}

func (h *StudentAttendanceHandler) GetByClass(c *fiber.Ctx) error {
	classID, err := strconv.Atoi(c.Params("classId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid class ID", err.Error()))
	}

	date := c.Query("date")
	if date == "" {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Date parameter required", "date query parameter is required"))
	}

	attendances, err := h.attendanceUsecase.GetAttendancesByClass(classID, date)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to retrieve attendances", err.Error()))
	}

	return c.JSON(response.Success("Attendances retrieved successfully", attendances))
}

func (h *StudentAttendanceHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid attendance ID", err.Error()))
	}

	var req domain.UpdateStudentAttendanceRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	attendance, err := h.attendanceUsecase.UpdateAttendance(id, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to update attendance", err.Error()))
	}

	return c.JSON(response.Success("Attendance updated successfully", attendance))
}

func (h *StudentAttendanceHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid attendance ID", err.Error()))
	}

	if err := h.attendanceUsecase.DeleteAttendance(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete attendance", err.Error()))
	}

	return c.JSON(response.Success("Attendance deleted successfully", nil))
}

func (h *StudentAttendanceHandler) GetStudentRecap(c *fiber.Ctx) error {
	studentID, err := strconv.Atoi(c.Params("studentId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid student ID", err.Error()))
	}

	startDate := c.Query("start_date", "")
	endDate := c.Query("end_date", "")

	recap, err := h.attendanceUsecase.GetStudentRecap(studentID, startDate, endDate)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to get recap", err.Error()))
	}

	return c.JSON(response.Success("Recap retrieved successfully", recap))
}

func (h *StudentAttendanceHandler) GetClassRecap(c *fiber.Ctx) error {
	classID, err := strconv.Atoi(c.Params("classId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid class ID", err.Error()))
	}

	startDate := c.Query("start_date", "")
	endDate := c.Query("end_date", "")

	recap, err := h.attendanceUsecase.GetClassRecap(classID, startDate, endDate)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to get recap", err.Error()))
	}

	return c.JSON(response.Success("Recap retrieved successfully", recap))
}
