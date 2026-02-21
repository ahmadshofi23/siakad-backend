package repository

import (
	"siakad-backend/internal/domain"

	"gorm.io/gorm"
)

type attitudeGradeRepository struct {
	db *gorm.DB
}

func NewAttitudeGradeRepository(db *gorm.DB) domain.AttitudeGradeRepository {
	return &attitudeGradeRepository{db: db}
}

func (r *attitudeGradeRepository) Create(grade *domain.AttitudeGrade) error {
	return r.db.Create(grade).Error
}

func (r *attitudeGradeRepository) FindAll(classID uint, academicYear, semester string) ([]domain.AttitudeGrade, error) {
	var grades []domain.AttitudeGrade
	query := r.db.Preload("Student")
	
	if classID > 0 {
		query = query.Where("class_id = ?", classID)
	}
	if academicYear != "" {
		query = query.Where("academic_year = ?", academicYear)
	}
	if semester != "" {
		query = query.Where("semester = ?", semester)
	}
	
	if err := query.Order("student_id ASC, aspect_type ASC, aspect_name ASC").Find(&grades).Error; err != nil {
		return nil, err
	}
	return grades, nil
}

func (r *attitudeGradeRepository) FindByStudent(studentID uint, academicYear, semester string) ([]domain.AttitudeGrade, error) {
	var grades []domain.AttitudeGrade
	query := r.db.Where("student_id = ?", studentID)
	
	if academicYear != "" {
		query = query.Where("academic_year = ?", academicYear)
	}
	if semester != "" {
		query = query.Where("semester = ?", semester)
	}
	
	if err := query.Order("aspect_type ASC, aspect_name ASC").Find(&grades).Error; err != nil {
		return nil, err
	}
	return grades, nil
}

func (r *attitudeGradeRepository) FindByID(id uint) (*domain.AttitudeGrade, error) {
	var grade domain.AttitudeGrade
	if err := r.db.Preload("Student").First(&grade, id).Error; err != nil {
		return nil, err
	}
	return &grade, nil
}

func (r *attitudeGradeRepository) Update(grade *domain.AttitudeGrade) error {
	return r.db.Save(grade).Error
}

func (r *attitudeGradeRepository) Delete(id uint) error {
	return r.db.Delete(&domain.AttitudeGrade{}, id).Error
}
