package repository

import (
	"siakad-backend/internal/domain"

	"gorm.io/gorm"
)

type extracurricularRepository struct {
	db *gorm.DB
}

func NewExtracurricularRepository(db *gorm.DB) domain.ExtracurricularRepository {
	return &extracurricularRepository{db: db}
}

func (r *extracurricularRepository) Create(extracurricular *domain.Extracurricular) error {
	return r.db.Create(extracurricular).Error
}

func (r *extracurricularRepository) FindAll() ([]domain.Extracurricular, error) {
	var extracurriculars []domain.Extracurricular
	if err := r.db.Preload("Teacher").Order("name ASC").Find(&extracurriculars).Error; err != nil {
		return nil, err
	}
	return extracurriculars, nil
}

func (r *extracurricularRepository) FindActive() ([]domain.Extracurricular, error) {
	var extracurriculars []domain.Extracurricular
	if err := r.db.Preload("Teacher").Where("is_active = ?", true).Order("name ASC").Find(&extracurriculars).Error; err != nil {
		return nil, err
	}
	return extracurriculars, nil
}

func (r *extracurricularRepository) FindByID(id uint) (*domain.Extracurricular, error) {
	var extracurricular domain.Extracurricular
	if err := r.db.Preload("Teacher").First(&extracurricular, id).Error; err != nil {
		return nil, err
	}
	return &extracurricular, nil
}

func (r *extracurricularRepository) Update(extracurricular *domain.Extracurricular) error {
	return r.db.Save(extracurricular).Error
}

func (r *extracurricularRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Extracurricular{}, id).Error
}
