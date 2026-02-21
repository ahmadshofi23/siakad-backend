package repository

import (
	"siakad-backend/internal/domain"

	"gorm.io/gorm"
)

type gradeComponentRepository struct {
	db *gorm.DB
}

func NewGradeComponentRepository(db *gorm.DB) domain.GradeComponentRepository {
	return &gradeComponentRepository{db: db}
}

func (r *gradeComponentRepository) Create(component *domain.GradeComponent) error {
	return r.db.Create(component).Error
}

func (r *gradeComponentRepository) FindAll(academicYear, semester string) ([]domain.GradeComponent, error) {
	var components []domain.GradeComponent
	query := r.db.Where("is_active = ?", true)
	
	if academicYear != "" {
		query = query.Where("academic_year = ?", academicYear)
	}
	if semester != "" {
		query = query.Where("semester = ?", semester)
	}
	
	if err := query.Order("code ASC").Find(&components).Error; err != nil {
		return nil, err
	}
	return components, nil
}

func (r *gradeComponentRepository) FindByID(id uint) (*domain.GradeComponent, error) {
	var component domain.GradeComponent
	if err := r.db.First(&component, id).Error; err != nil {
		return nil, err
	}
	return &component, nil
}

func (r *gradeComponentRepository) Update(component *domain.GradeComponent) error {
	return r.db.Save(component).Error
}

func (r *gradeComponentRepository) Delete(id uint) error {
	return r.db.Delete(&domain.GradeComponent{}, id).Error
}
