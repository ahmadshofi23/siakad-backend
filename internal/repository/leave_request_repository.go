package repository

import (
	"siakad-backend/internal/domain"
	"time"

	"gorm.io/gorm"
)

type leaveRequestRepository struct {
	db *gorm.DB
}

func NewLeaveRequestRepository(db *gorm.DB) domain.LeaveRequestRepository {
	return &leaveRequestRepository{db: db}
}

func (r *leaveRequestRepository) Create(leave *domain.LeaveRequest) error {
	return r.db.Create(leave).Error
}

func (r *leaveRequestRepository) FindAll() ([]domain.LeaveRequest, error) {
	var leaves []domain.LeaveRequest
	err := r.db.Preload("Teacher").Preload("Approver").Order("created_at DESC").Find(&leaves).Error
	return leaves, err
}

func (r *leaveRequestRepository) FindByID(id int) (*domain.LeaveRequest, error) {
	var leave domain.LeaveRequest
	err := r.db.Preload("Teacher").Preload("Approver").First(&leave, id).Error
	if err != nil {
		return nil, err
	}
	return &leave, nil
}

func (r *leaveRequestRepository) FindByTeacher(teacherID int) ([]domain.LeaveRequest, error) {
	var leaves []domain.LeaveRequest
	err := r.db.Where("teacher_id = ?", teacherID).
		Preload("Teacher").Preload("Approver").
		Order("created_at DESC").Find(&leaves).Error
	return leaves, err
}

func (r *leaveRequestRepository) FindByStatus(status string) ([]domain.LeaveRequest, error) {
	var leaves []domain.LeaveRequest
	err := r.db.Where("status = ?", status).
		Preload("Teacher").Preload("Approver").
		Order("created_at DESC").Find(&leaves).Error
	return leaves, err
}

func (r *leaveRequestRepository) FindByTeacherAndStatus(teacherID int, status string) ([]domain.LeaveRequest, error) {
	var leaves []domain.LeaveRequest
	err := r.db.Where("teacher_id = ? AND status = ?", teacherID, status).
		Preload("Teacher").Preload("Approver").
		Order("created_at DESC").Find(&leaves).Error
	return leaves, err
}

func (r *leaveRequestRepository) FindPending() ([]domain.LeaveRequest, error) {
	return r.FindByStatus("pending")
}

func (r *leaveRequestRepository) Update(leave *domain.LeaveRequest) error {
	return r.db.Save(leave).Error
}

func (r *leaveRequestRepository) Delete(id int) error {
	return r.db.Delete(&domain.LeaveRequest{}, id).Error
}

// Helper method to check date overlap (used by usecase)
func (r *leaveRequestRepository) CheckOverlap(teacherID int, startDate, endDate time.Time, excludeID int) (bool, error) {
	var count int64
	query := r.db.Model(&domain.LeaveRequest{}).
		Where("teacher_id = ?", teacherID).
		Where("status IN (?)", []string{"pending", "approved"}).
		Where("((start_date <= ? AND end_date >= ?) OR (start_date <= ? AND end_date >= ?) OR (start_date >= ? AND end_date <= ?))",
			startDate, startDate,
			endDate, endDate,
			startDate, endDate)
	
	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}
	
	err := query.Count(&count).Error
	return count > 0, err
}
