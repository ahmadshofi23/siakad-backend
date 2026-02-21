package repository

import (
	"siakad-backend/internal/domain"

	"gorm.io/gorm"
)

type studentGradeRepository struct {
	db *gorm.DB
}

func NewStudentGradeRepository(db *gorm.DB) domain.StudentGradeRepository {
	return &studentGradeRepository{db: db}
}

func (r *studentGradeRepository) Create(grade *domain.StudentGrade) error {
	return r.db.Create(grade).Error
}

func (r *studentGradeRepository) BulkCreate(grades []domain.StudentGrade) error {
	// Use transaction to ensure atomicity
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, grade := range grades {
			// Try to find existing grade
			var existing domain.StudentGrade
			err := tx.Where(
				"student_id = ? AND subject_id = ? AND component_id = ? AND academic_year = ? AND semester = ?",
				grade.StudentID, grade.SubjectID, grade.ComponentID, grade.AcademicYear, grade.Semester,
			).First(&existing).Error

			if err == gorm.ErrRecordNotFound {
				// Record doesn't exist, create new
				if err := tx.Create(&grade).Error; err != nil {
					return err
				}
			} else if err != nil {
				// Other error
				return err
			} else {
				// Record exists, update
				if err := tx.Model(&existing).Updates(map[string]interface{}{
					"score":      grade.Score,
					"class_id":   grade.ClassID,
					"notes":      grade.Notes,
					"created_by": grade.CreatedBy,
				}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *studentGradeRepository) FindAll(classID, subjectID uint, academicYear, semester string) ([]domain.StudentGrade, error) {
	var grades []domain.StudentGrade
	query := r.db.Preload("Student").Preload("Subject").Preload("Component")
	
	if classID > 0 {
		query = query.Where("class_id = ?", classID)
	}
	if subjectID > 0 {
		query = query.Where("subject_id = ?", subjectID)
	}
	if academicYear != "" {
		query = query.Where("academic_year = ?", academicYear)
	}
	if semester != "" {
		query = query.Where("semester = ?", semester)
	}
	
	if err := query.Order("student_id ASC, component_id ASC").Find(&grades).Error; err != nil {
		return nil, err
	}
	return grades, nil
}

func (r *studentGradeRepository) FindByStudent(studentID uint, academicYear, semester string) ([]domain.StudentGrade, error) {
	var grades []domain.StudentGrade
	query := r.db.Preload("Subject").Preload("Component").Where("student_id = ?", studentID)
	
	if academicYear != "" {
		query = query.Where("academic_year = ?", academicYear)
	}
	if semester != "" {
		query = query.Where("semester = ?", semester)
	}
	
	if err := query.Order("subject_id ASC, component_id ASC").Find(&grades).Error; err != nil {
		return nil, err
	}
	return grades, nil
}

func (r *studentGradeRepository) FindByID(id uint) (*domain.StudentGrade, error) {
	var grade domain.StudentGrade
	if err := r.db.Preload("Student").Preload("Subject").Preload("Component").First(&grade, id).Error; err != nil {
		return nil, err
	}
	return &grade, nil
}

func (r *studentGradeRepository) Update(grade *domain.StudentGrade) error {
	return r.db.Save(grade).Error
}

func (r *studentGradeRepository) Delete(id uint) error {
	return r.db.Delete(&domain.StudentGrade{}, id).Error
}
