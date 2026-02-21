package usecase

import (
	"errors"
	"siakad-backend/internal/domain"
	"time"

	"gorm.io/gorm"
)

type leaveRequestUsecase struct {
	leaveRepo   domain.LeaveRequestRepository
	teacherRepo domain.TeacherRepository
	userRepo    domain.UserRepository
}

func NewLeaveRequestUsecase(
	leaveRepo domain.LeaveRequestRepository,
	teacherRepo domain.TeacherRepository,
	userRepo domain.UserRepository,
) domain.LeaveRequestUsecase {
	return &leaveRequestUsecase{
		leaveRepo:   leaveRepo,
		teacherRepo: teacherRepo,
		userRepo:    userRepo,
	}
}

func (u *leaveRequestUsecase) CreateLeaveRequest(req *domain.CreateLeaveRequestRequest) (*domain.LeaveRequest, error) {
	// Validate teacher exists
	_, err := u.teacherRepo.FindByID(uint(req.TeacherID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("teacher not found")
		}
		return nil, err
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, errors.New("invalid start_date format, use YYYY-MM-DD")
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, errors.New("invalid end_date format, use YYYY-MM-DD")
	}

	// Validate date range
	if endDate.Before(startDate) {
		return nil, errors.New("end_date must be after start_date")
	}

	// Check for overlapping leave requests (using repository helper if exists)
	// For now, we'll skip this check or implement a simple version
	// TODO: Implement overlap check if needed

	leave := &domain.LeaveRequest{
		TeacherID: req.TeacherID,
		LeaveType: req.LeaveType,
		StartDate: startDate,
		EndDate:   endDate,
		Reason:    req.Reason,
		Status:    "pending",
	}

	if err := u.leaveRepo.Create(leave); err != nil {
		return nil, err
	}

	return u.leaveRepo.FindByID(leave.ID)
}

func (u *leaveRequestUsecase) GetAllLeaveRequests() ([]domain.LeaveRequest, error) {
	return u.leaveRepo.FindAll()
}

func (u *leaveRequestUsecase) GetLeaveRequestByID(id int) (*domain.LeaveRequest, error) {
	return u.leaveRepo.FindByID(id)
}

func (u *leaveRequestUsecase) GetLeaveRequestsByTeacher(teacherID int) ([]domain.LeaveRequest, error) {
	return u.leaveRepo.FindByTeacher(teacherID)
}

func (u *leaveRequestUsecase) GetLeaveRequestsByStatus(status string) ([]domain.LeaveRequest, error) {
	return u.leaveRepo.FindByStatus(status)
}

func (u *leaveRequestUsecase) GetPendingLeaveRequests() ([]domain.LeaveRequest, error) {
	return u.leaveRepo.FindPending()
}

func (u *leaveRequestUsecase) UpdateLeaveRequest(id int, req *domain.UpdateLeaveRequestRequest) (*domain.LeaveRequest, error) {
	leave, err := u.leaveRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("leave request not found")
		}
		return nil, err
	}

	// Only allow updates for pending requests
	if leave.Status != "pending" {
		return nil, errors.New("can only update pending leave requests")
	}

	// Update fields if provided
	if req.LeaveType != "" {
		leave.LeaveType = req.LeaveType
	}
	if req.StartDate != nil && *req.StartDate != "" {
		parsed, err := time.Parse("2006-01-02", *req.StartDate)
		if err != nil {
			return nil, errors.New("invalid start_date format, use YYYY-MM-DD")
		}
		leave.StartDate = parsed
	}
	if req.EndDate != nil && *req.EndDate != "" {
		parsed, err := time.Parse("2006-01-02", *req.EndDate)
		if err != nil {
			return nil, errors.New("invalid end_date format, use YYYY-MM-DD")
		}
		leave.EndDate = parsed
	}
	if req.Reason != "" {
		leave.Reason = req.Reason
	}

	// Validate date range
	if leave.EndDate.Before(leave.StartDate) {
		return nil, errors.New("end_date must be after start_date")
	}

	if err := u.leaveRepo.Update(leave); err != nil {
		return nil, err
	}

	return u.leaveRepo.FindByID(id)
}

func (u *leaveRequestUsecase) ApproveLeaveRequest(id int, req *domain.ApproveLeaveRequest) (*domain.LeaveRequest, error) {
	leave, err := u.leaveRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("leave request not found")
		}
		return nil, err
	}

	// Only allow approval for pending requests
	if leave.Status != "pending" {
		return nil, errors.New("can only approve pending leave requests")
	}

	// Validate approver exists
	_, err = u.userRepo.FindByID(uint(req.ApprovedBy))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("approver not found")
		}
		return nil, err
	}

	now := time.Now()
	leave.Status = "approved"
	leave.ApprovedBy = &req.ApprovedBy
	leave.ApprovedAt = &now

	if err := u.leaveRepo.Update(leave); err != nil {
		return nil, err
	}

	return u.leaveRepo.FindByID(id)
}

func (u *leaveRequestUsecase) ApproveLeaveRequestByUser(id int, approverID int, notes string) (*domain.LeaveRequest, error) {
	leave, err := u.leaveRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("leave request not found")
		}
		return nil, err
	}

	// Only allow approval for pending requests
	if leave.Status != "pending" {
		return nil, errors.New("can only approve pending leave requests")
	}

	// Set approval
	now := time.Now()
	leave.Status = "approved"
	leave.ApprovedBy = &approverID
	leave.ApprovedAt = &now
	// Notes can be stored in rejection_reason field for now (or add new field later)

	if err := u.leaveRepo.Update(leave); err != nil {
		return nil, err
	}

	return u.leaveRepo.FindByID(id)
}

func (u *leaveRequestUsecase) RejectLeaveRequest(id int, req *domain.RejectLeaveRequest) (*domain.LeaveRequest, error) {
	leave, err := u.leaveRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("leave request not found")
		}
		return nil, err
	}

	// Only allow rejection for pending requests
	if leave.Status != "pending" {
		return nil, errors.New("can only reject pending leave requests")
	}

	// Validate approver exists
	_, err = u.userRepo.FindByID(uint(req.ApprovedBy))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("approver not found")
		}
		return nil, err
	}

	now := time.Now()
	leave.Status = "rejected"
	leave.ApprovedBy = &req.ApprovedBy
	leave.ApprovedAt = &now
	leave.RejectionReason = req.RejectionReason

	if err := u.leaveRepo.Update(leave); err != nil {
		return nil, err
	}

	return u.leaveRepo.FindByID(id)
}

func (u *leaveRequestUsecase) RejectLeaveRequestByUser(id int, approverID int, notes string) (*domain.LeaveRequest, error) {
	leave, err := u.leaveRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("leave request not found")
		}
		return nil, err
	}

	// Only allow rejection for pending requests
	if leave.Status != "pending" {
		return nil, errors.New("can only reject pending leave requests")
	}

	// Set rejection
	now := time.Now()
	leave.Status = "rejected"
	leave.ApprovedBy = &approverID
	leave.ApprovedAt = &now
	if notes != "" {
		leave.RejectionReason = notes
	}

	if err := u.leaveRepo.Update(leave); err != nil {
		return nil, err
	}

	return u.leaveRepo.FindByID(id)
}

func (u *leaveRequestUsecase) DeleteLeaveRequest(id int) error {
	leave, err := u.leaveRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("leave request not found")
		}
		return err
	}

	// Only allow deletion for pending requests
	if leave.Status != "pending" {
		return errors.New("can only delete pending leave requests")
	}

	return u.leaveRepo.Delete(id)
}
