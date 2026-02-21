package usecase

import (
	"errors"
	"siakad-backend/internal/domain"
)

type studentGradeUsecase struct {
	repo domain.StudentGradeRepository
}

func NewStudentGradeUsecase(repo domain.StudentGradeRepository) domain.StudentGradeUsecase {
	return &studentGradeUsecase{repo: repo}
}

func (u *studentGradeUsecase) Create(grade *domain.StudentGrade) error {
	// Validate score range
	if grade.Score < 0 || grade.Score > 100 {
		return errors.New("score must be between 0 and 100")
	}
	return u.repo.Create(grade)
}

func (u *studentGradeUsecase) BulkCreate(input *domain.BulkGradeInput, createdBy uint) error {
	if len(input.Grades) == 0 {
		return errors.New("no grades to insert")
	}

	var grades []domain.StudentGrade
	for _, row := range input.Grades {
		// Validate score
		if row.Score < 0 || row.Score > 100 {
			return errors.New("all scores must be between 0 and 100")
		}

		grades = append(grades, domain.StudentGrade{
			StudentID:    row.StudentID,
			ClassID:      input.ClassID,
			SubjectID:    input.SubjectID,
			ComponentID:  input.ComponentID,
			Score:        row.Score,
			AcademicYear: input.AcademicYear,
			Semester:     input.Semester,
			CreatedBy:    createdBy,
		})
	}

	return u.repo.BulkCreate(grades)
}

func (u *studentGradeUsecase) GetAll(classID, subjectID uint, academicYear, semester string) ([]domain.StudentGrade, error) {
	return u.repo.FindAll(classID, subjectID, academicYear, semester)
}

func (u *studentGradeUsecase) GetByStudent(studentID uint, academicYear, semester string) ([]domain.StudentGrade, error) {
	return u.repo.FindByStudent(studentID, academicYear, semester)
}

func (u *studentGradeUsecase) GetByID(id uint) (*domain.StudentGrade, error) {
	return u.repo.FindByID(id)
}

func (u *studentGradeUsecase) Update(id uint, grade *domain.StudentGrade) error {
	// Validate score range
	if grade.Score < 0 || grade.Score > 100 {
		return errors.New("score must be between 0 and 100")
	}

	existing, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}

	existing.Score = grade.Score
	existing.Notes = grade.Notes

	return u.repo.Update(existing)
}

func (u *studentGradeUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}
