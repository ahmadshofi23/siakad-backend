package repository

import (
	"siakad-backend/internal/domain"

	"gorm.io/gorm"
)

type teacherRepository struct {
	db *gorm.DB
}

func NewTeacherRepository(db *gorm.DB) domain.TeacherRepository {
	return &teacherRepository{db: db}
}

func (r *teacherRepository) Create(teacher *domain.Teacher) error {
	return r.db.Create(teacher).Error
}

func (r *teacherRepository) FindByID(id uint) (*domain.Teacher, error) {
	var teacher domain.Teacher
	if err := r.db.Preload("User").First(&teacher, id).Error; err != nil {
		return nil, err
	}
	return &teacher, nil
}

func (r *teacherRepository) FindByNIP(nip string) (*domain.Teacher, error) {
	var teacher domain.Teacher
	if err := r.db.Preload("User").Where("nip = ?", nip).First(&teacher).Error; err != nil {
		return nil, err
	}
	return &teacher, nil
}

func (r *teacherRepository) FindByUserID(userID uint) (*domain.Teacher, error) {
	var teacher domain.Teacher
	if err := r.db.Where("user_id = ?", userID).First(&teacher).Error; err != nil {
		return nil, err
	}
	return &teacher, nil
}

func (r *teacherRepository) Update(teacher *domain.Teacher) error {
	return r.db.Save(teacher).Error
}

func (r *teacherRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Teacher{}, id).Error
}

func (r *teacherRepository) GetAll(page, perPage int, filters map[string]interface{}) ([]domain.Teacher, int64, error) {
	var teachers []domain.Teacher
	var total int64

	// Build query with filters
	query := r.db.Model(&domain.Teacher{})

	// Apply filters
	if employmentStatus, ok := filters["employment_status"]; ok && employmentStatus != "" {
		query = query.Where("employment_status = ?", employmentStatus)
	}
	if isActive, ok := filters["is_active"]; ok {
		query = query.Where("is_active = ?", isActive)
	}
	if gender, ok := filters["gender"]; ok && gender != "" {
		query = query.Where("gender = ?", gender)
	}
	if search, ok := filters["search"]; ok && search != "" {
		query = query.Where("full_name LIKE ? OR nip LIKE ? OR nuptk LIKE ? OR nik LIKE ?", 
			"%"+search.(string)+"%", "%"+search.(string)+"%", "%"+search.(string)+"%", "%"+search.(string)+"%")
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get data with pagination and preload relations
	offset := (page - 1) * perPage
	if err := query.Preload("User").
		Offset(offset).Limit(perPage).
		Order("created_at DESC").
		Find(&teachers).Error; err != nil {
		return nil, 0, err
	}

	return teachers, total, nil
}
