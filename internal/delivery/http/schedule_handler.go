package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
	"siakad-backend/pkg/validator"
)

type ScheduleHandler struct {
	scheduleUsecase domain.ScheduleUsecase
}

func NewScheduleHandler(scheduleUsecase domain.ScheduleUsecase) *ScheduleHandler {
	return &ScheduleHandler{
		scheduleUsecase: scheduleUsecase,
	}
}

func (h *ScheduleHandler) Create(c *fiber.Ctx) error {
	var req domain.CreateScheduleRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	schedule, err := h.scheduleUsecase.CreateSchedule(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to create schedule", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Schedule created successfully", schedule))
}

func (h *ScheduleHandler) GetAll(c *fiber.Ctx) error {
	schedules, err := h.scheduleUsecase.GetAllSchedules()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to retrieve schedules", err.Error()))
	}

	return c.JSON(response.Success("Schedules retrieved successfully", schedules))
}

func (h *ScheduleHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid schedule ID", err.Error()))
	}

	schedule, err := h.scheduleUsecase.GetScheduleByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Schedule not found", err.Error()))
	}

	return c.JSON(response.Success("Schedule retrieved successfully", schedule))
}

func (h *ScheduleHandler) GetByClass(c *fiber.Ctx) error {
	classID, err := strconv.Atoi(c.Params("classId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid class ID", err.Error()))
	}

	schedules, err := h.scheduleUsecase.GetSchedulesByClass(classID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to retrieve schedules", err.Error()))
	}

	return c.JSON(response.Success("Schedules retrieved successfully", schedules))
}

func (h *ScheduleHandler) GetByTeacher(c *fiber.Ctx) error {
	teacherID, err := strconv.Atoi(c.Params("teacherId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid teacher ID", err.Error()))
	}

	schedules, err := h.scheduleUsecase.GetSchedulesByTeacher(teacherID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to retrieve schedules", err.Error()))
	}

	return c.JSON(response.Success("Schedules retrieved successfully", schedules))
}

func (h *ScheduleHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid schedule ID", err.Error()))
	}

	var req domain.UpdateScheduleRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	schedule, err := h.scheduleUsecase.UpdateSchedule(id, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to update schedule", err.Error()))
	}

	return c.JSON(response.Success("Schedule updated successfully", schedule))
}

func (h *ScheduleHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid schedule ID", err.Error()))
	}

	if err := h.scheduleUsecase.DeleteSchedule(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete schedule", err.Error()))
	}

	return c.JSON(response.Success("Schedule deleted successfully", nil))
}
