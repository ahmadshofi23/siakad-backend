package repository

import (
	"siakad-backend/internal/domain"

	"gorm.io/gorm"
)

type studentExtracurricularRepository struct {
	db *gorm.DB
}

func NewStudentExtracurricularRepository(db *gorm.DB) domain.StudentExtracurricularRepository {
	return &studentExtracurricularRepository{db: db}
}

func (r *studentExtracurricularRepository) Create(assignment *domain.StudentExtracurricular) error {
	return r.db.Create(assignment).Error
}

func (r *studentExtracurricularRepository) FindAll(extracurricularID uint, academicYear, semester string) ([]domain.StudentExtracurricular, error) {
	var assignments []domain.StudentExtracurricular
	query := r.db.Preload("Student").Preload("Extracurricular")
	
	if extracurricularID > 0 {
		query = query.Where("extracurricular_id = ?", extracurricularID)
	}
	if academicYear != "" {
		query = query.Where("academic_year = ?", academicYear)
	}
	if semester != "" {
		query = query.Where("semester = ?", semester)
	}
	
	if err := query.Order("student_id ASC").Find(&assignments).Error; err != nil {
		return nil, err
	}
	return assignments, nil
}

func (r *studentExtracurricularRepository) FindByStudent(studentID uint, academicYear, semester string) ([]domain.StudentExtracurricular, error) {
	var assignments []domain.StudentExtracurricular
	query := r.db.Preload("Extracurricular").Where("student_id = ?", studentID)
	
	if academicYear != "" {
		query = query.Where("academic_year = ?", academicYear)
	}
	if semester != "" {
		query = query.Where("semester = ?", semester)
	}
	
	if err := query.Order("extracurricular_id ASC").Find(&assignments).Error; err != nil {
		return nil, err
	}
	return assignments, nil
}

func (r *studentExtracurricularRepository) FindByID(id uint) (*domain.StudentExtracurricular, error) {
	var assignment domain.StudentExtracurricular
	if err := r.db.Preload("Student").Preload("Extracurricular").First(&assignment, id).Error; err != nil {
		return nil, err
	}
	return &assignment, nil
}

func (r *studentExtracurricularRepository) Update(assignment *domain.StudentExtracurricular) error {
	return r.db.Save(assignment).Error
}

func (r *studentExtracurricularRepository) Delete(id uint) error {
	return r.db.Delete(&domain.StudentExtracurricular{}, id).Error
}
