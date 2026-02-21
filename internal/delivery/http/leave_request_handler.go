package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/response"
	"siakad-backend/pkg/validator"
)

type LeaveRequestHandler struct {
	leaveUsecase domain.LeaveRequestUsecase
}

func NewLeaveRequestHandler(leaveUsecase domain.LeaveRequestUsecase) *LeaveRequestHandler {
	return &LeaveRequestHandler{
		leaveUsecase: leaveUsecase,
	}
}

func (h *LeaveRequestHandler) Create(c *fiber.Ctx) error {
	var req domain.CreateLeaveRequestRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	leave, err := h.leaveUsecase.CreateLeaveRequest(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to create leave request", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Leave request created successfully", leave))
}

func (h *LeaveRequestHandler) GetAll(c *fiber.Ctx) error {
	leaves, err := h.leaveUsecase.GetAllLeaveRequests()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to retrieve leave requests", err.Error()))
	}

	return c.JSON(response.Success("Leave requests retrieved successfully", leaves))
}

func (h *LeaveRequestHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid leave request ID", err.Error()))
	}

	leave, err := h.leaveUsecase.GetLeaveRequestByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Leave request not found", err.Error()))
	}

	return c.JSON(response.Success("Leave request retrieved successfully", leave))
}

func (h *LeaveRequestHandler) GetByTeacher(c *fiber.Ctx) error {
	teacherID, err := strconv.Atoi(c.Params("teacherId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid teacher ID", err.Error()))
	}

	leaves, err := h.leaveUsecase.GetLeaveRequestsByTeacher(teacherID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to retrieve leave requests", err.Error()))
	}

	return c.JSON(response.Success("Leave requests retrieved successfully", leaves))
}

func (h *LeaveRequestHandler) GetByStatus(c *fiber.Ctx) error {
	status := c.Query("status")
	if status == "" {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Status parameter required", "status query parameter is required"))
	}

	leaves, err := h.leaveUsecase.GetLeaveRequestsByStatus(status)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to retrieve leave requests", err.Error()))
	}

	return c.JSON(response.Success("Leave requests retrieved successfully", leaves))
}

func (h *LeaveRequestHandler) GetPending(c *fiber.Ctx) error {
	leaves, err := h.leaveUsecase.GetPendingLeaveRequests()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to retrieve pending leave requests", err.Error()))
	}

	return c.JSON(response.Success("Pending leave requests retrieved successfully", leaves))
}

func (h *LeaveRequestHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid leave request ID", err.Error()))
	}

	var req domain.UpdateLeaveRequestRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validation failed", validator.FormatValidationError(err)))
	}

	leave, err := h.leaveUsecase.UpdateLeaveRequest(id, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to update leave request", err.Error()))
	}

	return c.JSON(response.Success("Leave request updated successfully", leave))
}

func (h *LeaveRequestHandler) Approve(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid leave request ID", err.Error()))
	}

	// Get approver user_id from JWT context
	userID := c.Locals("user_id")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Unauthorized", "user_id not found in context"))
	}
	
	approverID, ok := userID.(uint)
	if !ok {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Invalid user ID", ""))
	}

	var req domain.ApproveLeaveRequest
	if err := c.BodyParser(&req); err != nil {
		// If body is empty, just use empty approval notes
		req.ApprovedBy = 0 // Will use approverID instead
	}

	// Pass approverID to usecase (notes not used for now)
	leave, err := h.leaveUsecase.ApproveLeaveRequestByUser(id, int(approverID), "")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to approve leave request", err.Error()))
	}

	return c.JSON(response.Success("Leave request approved successfully", leave))
}

func (h *LeaveRequestHandler) Reject(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid leave request ID", err.Error()))
	}

	// Get approver user_id from JWT context
	userID := c.Locals("user_id")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Unauthorized", "user_id not found in context"))
	}
	
	approverID, ok := userID.(uint)
	if !ok {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Invalid user ID", ""))
	}

	var req domain.RejectLeaveRequest
	if err := c.BodyParser(&req); err != nil {
		// If body is empty, just use empty rejection notes
		req.RejectionReason = ""
	}

	// Pass approverID to usecase
	leave, err := h.leaveUsecase.RejectLeaveRequestByUser(id, int(approverID), req.RejectionReason)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Failed to reject leave request", err.Error()))
	}

	return c.JSON(response.Success("Leave request rejected successfully", leave))
}

func (h *LeaveRequestHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid leave request ID", err.Error()))
	}

	if err := h.leaveUsecase.DeleteLeaveRequest(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete leave request", err.Error()))
	}

	return c.JSON(response.Success("Leave request deleted successfully", nil))
}
