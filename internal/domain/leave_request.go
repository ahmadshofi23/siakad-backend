package domain

import "time"

type LeaveRequest struct {
	ID              int        `json:"id" gorm:"primaryKey"`
	TeacherID       int        `json:"teacher_id" gorm:"not null"`
	LeaveType       string     `json:"leave_type" gorm:"type:enum('cuti','sakit','izin');not null"`
	StartDate       time.Time  `json:"start_date" gorm:"type:date;not null"`
	EndDate         time.Time  `json:"end_date" gorm:"type:date;not null"`
	Reason          string     `json:"reason" gorm:"type:text;not null"`
	Status          string     `json:"status" gorm:"type:enum('pending','approved','rejected');default:'pending'"`
	ApprovedBy      *int       `json:"approved_by"`
	ApprovedAt      *time.Time `json:"approved_at" gorm:"type:datetime"`
	RejectionReason string     `json:"rejection_reason" gorm:"type:text"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	// Relations
	Teacher  *Teacher `json:"teacher,omitempty" gorm:"foreignKey:TeacherID"`
	Approver *User    `json:"approver,omitempty" gorm:"foreignKey:ApprovedBy"`
}

type CreateLeaveRequestRequest struct {
	TeacherID int    `json:"teacher_id" binding:"required"`
	LeaveType string `json:"leave_type" binding:"required,oneof=cuti sakit izin"`
	StartDate string `json:"start_date" binding:"required"` // Format: YYYY-MM-DD
	EndDate   string `json:"end_date" binding:"required"`   // Format: YYYY-MM-DD
	Reason    string `json:"reason" binding:"required,min=10"`
}

type UpdateLeaveRequestRequest struct {
	LeaveType string  `json:"leave_type" binding:"omitempty,oneof=cuti sakit izin"`
	StartDate *string `json:"start_date"` // Format: YYYY-MM-DD
	EndDate   *string `json:"end_date"`   // Format: YYYY-MM-DD
	Reason    string  `json:"reason"`
}

type ApproveLeaveRequest struct {
	ApprovedBy int `json:"approved_by" binding:"required"`
}

type RejectLeaveRequest struct {
	ApprovedBy      int    `json:"approved_by" binding:"required"`
	RejectionReason string `json:"rejection_reason" binding:"required,min=10"`
}

// Repository interface
type LeaveRequestRepository interface {
	Create(leave *LeaveRequest) error
	FindAll() ([]LeaveRequest, error)
	FindByID(id int) (*LeaveRequest, error)
	FindByTeacher(teacherID int) ([]LeaveRequest, error)
	FindByStatus(status string) ([]LeaveRequest, error)
	FindByTeacherAndStatus(teacherID int, status string) ([]LeaveRequest, error)
	FindPending() ([]LeaveRequest, error)
	Update(leave *LeaveRequest) error
	Delete(id int) error
}

// Usecase interface
type LeaveRequestUsecase interface {
	CreateLeaveRequest(req *CreateLeaveRequestRequest) (*LeaveRequest, error)
	GetAllLeaveRequests() ([]LeaveRequest, error)
	GetLeaveRequestByID(id int) (*LeaveRequest, error)
	GetLeaveRequestsByTeacher(teacherID int) ([]LeaveRequest, error)
	GetLeaveRequestsByStatus(status string) ([]LeaveRequest, error)
	GetPendingLeaveRequests() ([]LeaveRequest, error)
	UpdateLeaveRequest(id int, req *UpdateLeaveRequestRequest) (*LeaveRequest, error)
	ApproveLeaveRequest(id int, req *ApproveLeaveRequest) (*LeaveRequest, error)
	ApproveLeaveRequestByUser(id int, approverID int, notes string) (*LeaveRequest, error)
	RejectLeaveRequest(id int, req *RejectLeaveRequest) (*LeaveRequest, error)
	RejectLeaveRequestByUser(id int, approverID int, notes string) (*LeaveRequest, error)
	DeleteLeaveRequest(id int) error
}
