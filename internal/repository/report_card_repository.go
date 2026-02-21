package repository

import (
	"siakad-backend/internal/domain"

	"gorm.io/gorm"
)

type reportCardRepository struct {
	db *gorm.DB
}

func NewReportCardRepository(db *gorm.DB) domain.ReportCardRepository {
	return &reportCardRepository{db: db}
}

func (r *reportCardRepository) Create(card *domain.ReportCard) error {
	return r.db.Create(card).Error
}

func (r *reportCardRepository) FindAll(classID uint, academicYear, semester string) ([]domain.ReportCard, error) {
	var cards []domain.ReportCard
	query := r.db.Preload("Student").Preload("Class")
	
	if classID > 0 {
		query = query.Where("class_id = ?", classID)
	}
	if academicYear != "" {
		query = query.Where("academic_year = ?", academicYear)
	}
	if semester != "" {
		query = query.Where("semester = ?", semester)
	}
	
	if err := query.Order("class_rank ASC").Find(&cards).Error; err != nil {
		return nil, err
	}
	return cards, nil
}

func (r *reportCardRepository) FindByStudent(studentID uint, academicYear, semester string) (*domain.ReportCard, error) {
	var card domain.ReportCard
	query := r.db.Preload("Student").Preload("Class").Where("student_id = ?", studentID)
	
	if academicYear != "" {
		query = query.Where("academic_year = ?", academicYear)
	}
	if semester != "" {
		query = query.Where("semester = ?", semester)
	}
	
	if err := query.First(&card).Error; err != nil {
		return nil, err
	}
	return &card, nil
}

func (r *reportCardRepository) FindByID(id uint) (*domain.ReportCard, error) {
	var card domain.ReportCard
	if err := r.db.Preload("Student").Preload("Class").First(&card, id).Error; err != nil {
		return nil, err
	}
	return &card, nil
}

func (r *reportCardRepository) Update(card *domain.ReportCard) error {
	return r.db.Save(card).Error
}

func (r *reportCardRepository) Delete(id uint) error {
	return r.db.Delete(&domain.ReportCard{}, id).Error
}
