package usecase

import (
	"siakad-backend/internal/domain"
)

type studentExtracurricularUsecase struct {
	repo domain.StudentExtracurricularRepository
}

func NewStudentExtracurricularUsecase(repo domain.StudentExtracurricularRepository) domain.StudentExtracurricularUsecase {
	return &studentExtracurricularUsecase{repo: repo}
}

func (u *studentExtracurricularUsecase) Assign(assignment *domain.StudentExtracurricular) error {
	return u.repo.Create(assignment)
}

func (u *studentExtracurricularUsecase) GetAll(extracurricularID uint, academicYear, semester string) ([]domain.StudentExtracurricular, error) {
	return u.repo.FindAll(extracurricularID, academicYear, semester)
}

func (u *studentExtracurricularUsecase) GetByStudent(studentID uint, academicYear, semester string) ([]domain.StudentExtracurricular, error) {
	return u.repo.FindByStudent(studentID, academicYear, semester)
}

func (u *studentExtracurricularUsecase) GetByID(id uint) (*domain.StudentExtracurricular, error) {
	return u.repo.FindByID(id)
}

func (u *studentExtracurricularUsecase) Update(id uint, assignment *domain.StudentExtracurricular) error {
	existing, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}

	existing.Grade = assignment.Grade
	existing.Description = assignment.Description

	return u.repo.Update(existing)
}

func (u *studentExtracurricularUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}
