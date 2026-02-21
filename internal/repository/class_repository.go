package repository

import (
	"siakad-backend/internal/domain"

	"gorm.io/gorm"
)

type classRepository struct {
	db *gorm.DB
}

func NewClassRepository(db *gorm.DB) domain.ClassRepository {
	return &classRepository{db: db}
}

func (r *classRepository) Create(class *domain.Class) error {
	return r.db.Create(class).Error
}

func (r *classRepository) FindByID(id uint) (*domain.Class, error) {
	var class domain.Class
	if err := r.db.Preload("HomeroomTeacher").Preload("HomeroomTeacher.User").First(&class, id).Error; err != nil {
		return nil, err
	}
	return &class, nil
}

func (r *classRepository) Update(class *domain.Class) error {
	return r.db.Save(class).Error
}

func (r *classRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Class{}, id).Error
}

func (r *classRepository) GetAll(page, perPage int, filters map[string]interface{}) ([]domain.Class, int64, error) {
	var classes []domain.Class
	var total int64

	// Build query with filters
	query := r.db.Model(&domain.Class{})

	// Apply filters
	if level, ok := filters["level"]; ok && level != nil {
		query = query.Where("level = ?", level)
	}
	if academicYear, ok := filters["academic_year"]; ok && academicYear != "" {
		query = query.Where("academic_year = ?", academicYear)
	}
	if semester, ok := filters["semester"]; ok && semester != "" {
		query = query.Where("semester = ?", semester)
	}
	if isActive, ok := filters["is_active"]; ok {
		query = query.Where("is_active = ?", isActive)
	}
	if search, ok := filters["search"]; ok && search != "" {
		query = query.Where("name LIKE ? OR room LIKE ?", "%"+search.(string)+"%", "%"+search.(string)+"%")
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get data with pagination and preload relations
	offset := (page - 1) * perPage
	if err := query.Preload("HomeroomTeacher").Preload("HomeroomTeacher.User").
		Offset(offset).Limit(perPage).
		Order("level ASC, name ASC").
		Find(&classes).Error; err != nil {
		return nil, 0, err
	}

	return classes, total, nil
}
