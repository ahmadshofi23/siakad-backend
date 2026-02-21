package http

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
	"siakad-backend/pkg/validator"
)

type TeacherAttendanceHandler struct {
	attendanceUsecase domain.TeacherAttendanceUsecase
}

func NewTeacherAttendanceHandler(attendanceUsecase domain.TeacherAttendanceUsecase) *TeacherAttendanceHandler {
	return &TeacherAttendanceHandler{
		attendanceUsecase: attendanceUsecase,
	}
}

func (h *TeacherAttendanceHandler) Create(c *fiber.Ctx) error {
	var req domain.CreateTeacherAttendanceRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	// If teacher_id not provided, try to get from user context (for teachers logging in)
	if req.TeacherID == 0 {
		userID := c.Locals("user_id")
		if userID != nil {
			// Get teacher_id from user_id lookup (user_id is uint from JWT)
			teacher, err := h.attendanceUsecase.GetTeacherByUserID(userID.(uint))
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(response.Error("teacher_id required", "user is not associated with a teacher account"))
			}
			req.TeacherID = int(teacher.ID)
		}
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	attendance, err := h.attendanceUsecase.CreateAttendance(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to create attendance", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Attendance created successfully", attendance))
}

func (h *TeacherAttendanceHandler) CheckIn(c *fiber.Ctx) error {
	var req domain.CheckInRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	attendance, err := h.attendanceUsecase.CheckIn(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to check in", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Check in successful", attendance))
}

func (h *TeacherAttendanceHandler) CheckOut(c *fiber.Ctx) error {
	// Get attendance ID from URL parameter
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid attendance ID", err.Error()))
	}

	var req domain.CheckOutRequest
	if err := c.BodyParser(&req); err != nil {
		// If body is empty, just use empty notes
		req.Notes = ""
	}

	// Call usecase with attendance ID
	attendance, err := h.attendanceUsecase.CheckOutByID(id, req.Notes)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to check out", err.Error()))
	}

	return c.JSON(response.Success("Check out successful", attendance))
}

func (h *TeacherAttendanceHandler) GetAll(c *fiber.Ctx) error {
	attendances, err := h.attendanceUsecase.GetAllAttendances()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to retrieve attendances", err.Error()))
	}

	return c.JSON(response.Success("Attendances retrieved successfully", attendances))
}

func (h *TeacherAttendanceHandler) GetByID(c *fiber.Ctx) error {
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

func (h *TeacherAttendanceHandler) GetByTeacher(c *fiber.Ctx) error {
	teacherID, err := strconv.Atoi(c.Params("teacherId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid teacher ID", err.Error()))
	}

	attendances, err := h.attendanceUsecase.GetAttendancesByTeacher(teacherID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to retrieve attendances", err.Error()))
	}

	return c.JSON(response.Success("Attendances retrieved successfully", attendances))
}

func (h *TeacherAttendanceHandler) GetByDate(c *fiber.Ctx) error {
	// Check if this is the "today" endpoint
	if c.Path() == "/api/v1/teacher-attendances/today" {
		// Get current date
		today := time.Now().Format("2006-01-02")
		attendances, err := h.attendanceUsecase.GetAttendancesByDate(today)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to retrieve today's attendance", err.Error()))
		}
		return c.JSON(response.Success("Today's attendance retrieved successfully", attendances))
	}
	
	// Otherwise get by date query parameter
	date := c.Query("date")
	if date == "" {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Date parameter required", "date query parameter is required"))
	}

	attendances, err := h.attendanceUsecase.GetAttendancesByDate(date)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to retrieve attendances", err.Error()))
	}

	return c.JSON(response.Success("Attendances retrieved successfully", attendances))
}

func (h *TeacherAttendanceHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid attendance ID", err.Error()))
	}

	var req domain.UpdateTeacherAttendanceRequest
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

func (h *TeacherAttendanceHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid attendance ID", err.Error()))
	}

	if err := h.attendanceUsecase.DeleteAttendance(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete attendance", err.Error()))
	}

	return c.JSON(response.Success("Attendance deleted successfully", nil))
}

func (h *TeacherAttendanceHandler) GetTeacherRecap(c *fiber.Ctx) error {
	teacherID, err := strconv.Atoi(c.Params("teacherId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid teacher ID", err.Error()))
	}

	startDate := c.Query("start_date", "")
	endDate := c.Query("end_date", "")

	recap, err := h.attendanceUsecase.GetTeacherRecap(teacherID, startDate, endDate)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to get recap", err.Error()))
	}

	return c.JSON(response.Success("Recap retrieved successfully", recap))
}
