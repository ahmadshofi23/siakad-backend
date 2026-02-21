package usecase

import (
	"siakad-backend/internal/domain"
)

type extracurricularUsecase struct {
	repo domain.ExtracurricularRepository
}

func NewExtracurricularUsecase(repo domain.ExtracurricularRepository) domain.ExtracurricularUsecase {
	return &extracurricularUsecase{repo: repo}
}

func (u *extracurricularUsecase) Create(extracurricular *domain.Extracurricular) error {
	return u.repo.Create(extracurricular)
}

func (u *extracurricularUsecase) GetAll() ([]domain.Extracurricular, error) {
	return u.repo.FindAll()
}

func (u *extracurricularUsecase) GetActive() ([]domain.Extracurricular, error) {
	return u.repo.FindActive()
}

func (u *extracurricularUsecase) GetByID(id uint) (*domain.Extracurricular, error) {
	return u.repo.FindByID(id)
}

func (u *extracurricularUsecase) Update(id uint, extracurricular *domain.Extracurricular) error {
	existing, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}

	existing.Name = extracurricular.Name
	existing.Category = extracurricular.Category
	existing.Description = extracurricular.Description
	existing.TeacherID = extracurricular.TeacherID
	existing.Schedule = extracurricular.Schedule
	existing.MaxParticipants = extracurricular.MaxParticipants
	existing.IsActive = extracurricular.IsActive

	return u.repo.Update(existing)
}

func (u *extracurricularUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}
