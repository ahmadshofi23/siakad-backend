package usecase

import (
	"siakad-backend/internal/domain"
)

type attitudeGradeUsecase struct {
	repo domain.AttitudeGradeRepository
}

func NewAttitudeGradeUsecase(repo domain.AttitudeGradeRepository) domain.AttitudeGradeUsecase {
	return &attitudeGradeUsecase{repo: repo}
}

func (u *attitudeGradeUsecase) Create(grade *domain.AttitudeGrade) error {
	return u.repo.Create(grade)
}

func (u *attitudeGradeUsecase) GetAll(classID uint, academicYear, semester string) ([]domain.AttitudeGrade, error) {
	return u.repo.FindAll(classID, academicYear, semester)
}

func (u *attitudeGradeUsecase) GetByStudent(studentID uint, academicYear, semester string) ([]domain.AttitudeGrade, error) {
	return u.repo.FindByStudent(studentID, academicYear, semester)
}

func (u *attitudeGradeUsecase) GetByID(id uint) (*domain.AttitudeGrade, error) {
	return u.repo.FindByID(id)
}

func (u *attitudeGradeUsecase) Update(id uint, grade *domain.AttitudeGrade) error {
	existing, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}

	existing.AspectName = grade.AspectName
	existing.Grade = grade.Grade
	existing.Description = grade.Description

	return u.repo.Update(existing)
}

func (u *attitudeGradeUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}
