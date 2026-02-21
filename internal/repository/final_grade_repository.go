package repository

import (
	"siakad-backend/internal/domain"

	"gorm.io/gorm"
)

type finalGradeRepository struct {
	db *gorm.DB
}

func NewFinalGradeRepository(db *gorm.DB) domain.FinalGradeRepository {
	return &finalGradeRepository{db: db}
}

func (r *finalGradeRepository) Create(grade *domain.FinalGrade) error {
	return r.db.Create(grade).Error
}

func (r *finalGradeRepository) FindAll(classID uint, academicYear, semester string) ([]domain.FinalGrade, error) {
	var grades []domain.FinalGrade
	query := r.db.Preload("Student").Preload("Subject").Preload("Class")
	
	if classID > 0 {
		query = query.Where("class_id = ?", classID)
	}
	if academicYear != "" {
		query = query.Where("academic_year = ?", academicYear)
	}
	if semester != "" {
		query = query.Where("semester = ?", semester)
	}
	
	if err := query.Order("student_id ASC, subject_id ASC").Find(&grades).Error; err != nil {
		return nil, err
	}
	return grades, nil
}

func (r *finalGradeRepository) FindByStudent(studentID uint, academicYear, semester string) ([]domain.FinalGrade, error) {
	var grades []domain.FinalGrade
	query := r.db.Preload("Subject").Where("student_id = ?", studentID)
	
	if academicYear != "" {
		query = query.Where("academic_year = ?", academicYear)
	}
	if semester != "" {
		query = query.Where("semester = ?", semester)
	}
	
	if err := query.Order("subject_id ASC").Find(&grades).Error; err != nil {
		return nil, err
	}
	return grades, nil
}

func (r *finalGradeRepository) FindByID(id uint) (*domain.FinalGrade, error) {
	var grade domain.FinalGrade
	if err := r.db.Preload("Student").Preload("Subject").Preload("Class").First(&grade, id).Error; err != nil {
		return nil, err
	}
	return &grade, nil
}

func (r *finalGradeRepository) Update(grade *domain.FinalGrade) error {
	return r.db.Save(grade).Error
}

func (r *finalGradeRepository) Delete(id uint) error {
	return r.db.Delete(&domain.FinalGrade{}, id).Error
}

func (r *finalGradeRepository) DeleteByStudentSubject(studentID, subjectID uint, academicYear, semester string) error {
	return r.db.Where("student_id = ? AND subject_id = ? AND academic_year = ? AND semester = ?", 
		studentID, subjectID, academicYear, semester).Delete(&domain.FinalGrade{}).Error
}
