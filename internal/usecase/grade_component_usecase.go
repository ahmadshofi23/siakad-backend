package usecase

import (
	"siakad-backend/internal/domain"
)

type gradeComponentUsecase struct {
	repo domain.GradeComponentRepository
}

func NewGradeComponentUsecase(repo domain.GradeComponentRepository) domain.GradeComponentUsecase {
	return &gradeComponentUsecase{repo: repo}
}

func (u *gradeComponentUsecase) Create(component *domain.GradeComponent) error {
	return u.repo.Create(component)
}

func (u *gradeComponentUsecase) GetAll(academicYear, semester string) ([]domain.GradeComponent, error) {
	return u.repo.FindAll(academicYear, semester)
}

func (u *gradeComponentUsecase) GetByID(id uint) (*domain.GradeComponent, error) {
	return u.repo.FindByID(id)
}

func (u *gradeComponentUsecase) Update(id uint, component *domain.GradeComponent) error {
	existing, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}

	existing.Name = component.Name
	existing.Code = component.Code
	existing.Weight = component.Weight
	existing.Description = component.Description
	existing.IsActive = component.IsActive

	return u.repo.Update(existing)
}

func (u *gradeComponentUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}
