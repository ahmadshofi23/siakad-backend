package repository

import (
	"siakad-backend/internal/domain"

	"gorm.io/gorm"
)

type studentRepository struct {
	db *gorm.DB
}

func NewStudentRepository(db *gorm.DB) domain.StudentRepository {
	return &studentRepository{db: db}
}

func (r *studentRepository) Create(student *domain.Student) error {
	return r.db.Create(student).Error
}

func (r *studentRepository) FindByID(id uint) (*domain.Student, error) {
	var student domain.Student
	if err := r.db.Preload("Class").Preload("Class.HomeroomTeacher").First(&student, id).Error; err != nil {
		return nil, err
	}
	return &student, nil
}

func (r *studentRepository) FindByNISN(nisn string) (*domain.Student, error) {
	var student domain.Student
	if err := r.db.Preload("Class").Preload("Class.HomeroomTeacher").Where("nisn = ?", nisn).First(&student).Error; err != nil {
		return nil, err
	}
	return &student, nil
}

func (r *studentRepository) Update(student *domain.Student) error {
	return r.db.Save(student).Error
}

func (r *studentRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Student{}, id).Error
}

func (r *studentRepository) GetAll(page, perPage int, filters map[string]interface{}) ([]domain.Student, int64, error) {
	var students []domain.Student
	var total int64

	// Build query with filters
	query := r.db.Model(&domain.Student{})

	// Apply filters
	if classID, ok := filters["class_id"]; ok && classID != nil {
		query = query.Where("class_id = ?", classID)
	}
	if status, ok := filters["status"]; ok && status != "" {
		query = query.Where("status = ?", status)
	}
	if gender, ok := filters["gender"]; ok && gender != "" {
		query = query.Where("gender = ?", gender)
	}
	if search, ok := filters["search"]; ok && search != "" {
		query = query.Where("full_name LIKE ? OR nisn LIKE ? OR nik LIKE ?", "%"+search.(string)+"%", "%"+search.(string)+"%", "%"+search.(string)+"%")
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get data with pagination and preload relations
	offset := (page - 1) * perPage
	if err := query.Preload("Class").Preload("Class.HomeroomTeacher").
		Offset(offset).Limit(perPage).
		Order("created_at DESC").
		Find(&students).Error; err != nil {
		return nil, 0, err
	}

	return students, total, nil
}
