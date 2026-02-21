package repository

import (
	"siakad-backend/internal/domain"

	"gorm.io/gorm"
)

type subjectRepository struct {
	db *gorm.DB
}

func NewSubjectRepository(db *gorm.DB) domain.SubjectRepository {
	return &subjectRepository{db: db}
}

func (r *subjectRepository) Create(subject *domain.Subject) error {
	return r.db.Create(subject).Error
}

func (r *subjectRepository) FindByID(id uint) (*domain.Subject, error) {
	var subject domain.Subject
	if err := r.db.First(&subject, id).Error; err != nil {
		return nil, err
	}
	return &subject, nil
}

func (r *subjectRepository) FindByCode(code string) (*domain.Subject, error) {
	var subject domain.Subject
	if err := r.db.Where("code = ?", code).First(&subject).Error; err != nil {
		return nil, err
	}
	return &subject, nil
}

func (r *subjectRepository) Update(subject *domain.Subject) error {
	return r.db.Save(subject).Error
}

func (r *subjectRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Subject{}, id).Error
}

func (r *subjectRepository) GetAll(page, perPage int, filters map[string]interface{}) ([]domain.Subject, int64, error) {
	var subjects []domain.Subject
	var total int64

	// Build query with filters
	query := r.db.Model(&domain.Subject{})

	// Apply filters
	if category, ok := filters["category"]; ok && category != "" {
		query = query.Where("category = ?", category)
	}
	if curriculum, ok := filters["curriculum"]; ok && curriculum != "" {
		query = query.Where("curriculum = ?", curriculum)
	}
	if isActive, ok := filters["is_active"]; ok {
		query = query.Where("is_active = ?", isActive)
	}
	if search, ok := filters["search"]; ok && search != "" {
		query = query.Where("name LIKE ? OR code LIKE ?", "%"+search.(string)+"%", "%"+search.(string)+"%")
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get data with pagination
	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).
		Order("category ASC, name ASC").
		Find(&subjects).Error; err != nil {
		return nil, 0, err
	}

	return subjects, total, nil
}
