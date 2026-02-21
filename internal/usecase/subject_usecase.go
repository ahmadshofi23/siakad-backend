package usecase

import (
	"errors"
	"siakad-backend/internal/domain"

	"gorm.io/gorm"
)

type subjectUsecase struct {
	subjectRepo domain.SubjectRepository
}

func NewSubjectUsecase(subjectRepo domain.SubjectRepository) domain.SubjectUsecase {
	return &subjectUsecase{subjectRepo: subjectRepo}
}

func (u *subjectUsecase) Create(req *domain.CreateSubjectRequest) (*domain.Subject, error) {
	// Check if code already exists
	_, err := u.subjectRepo.FindByCode(req.Code)
	if err == nil {
		return nil, errors.New("subject code already exists")
	}

	// Set default values
	category := req.Category
	if category == "" {
		category = "wajib"
	}

	kkm := req.KKM
	if kkm == 0 {
		kkm = 70.00
	}

	hoursPerWeek := req.HoursPerWeek
	if hoursPerWeek == 0 {
		hoursPerWeek = 2
	}

	curriculum := req.Curriculum
	if curriculum == "" {
		curriculum = "K13"
	}

	subject := &domain.Subject{
		Code:         req.Code,
		Name:         req.Name,
		Category:     category,
		KKM:          kkm,
		HoursPerWeek: hoursPerWeek,
		Curriculum:   curriculum,
		Description:  req.Description,
		IsActive:     true,
	}

	if err := u.subjectRepo.Create(subject); err != nil {
		return nil, err
	}

	return subject, nil
}

func (u *subjectUsecase) GetByID(id uint) (*domain.Subject, error) {
	return u.subjectRepo.FindByID(id)
}

func (u *subjectUsecase) Update(id uint, req *domain.UpdateSubjectRequest) (*domain.Subject, error) {
	subject, err := u.subjectRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("subject not found")
		}
		return nil, err
	}

	subject.Name = req.Name
	if req.Category != "" {
		subject.Category = req.Category
	}
	if req.KKM > 0 {
		subject.KKM = req.KKM
	}
	if req.HoursPerWeek > 0 {
		subject.HoursPerWeek = req.HoursPerWeek
	}
	if req.Curriculum != "" {
		subject.Curriculum = req.Curriculum
	}
	subject.Description = req.Description
	subject.IsActive = req.IsActive

	if err := u.subjectRepo.Update(subject); err != nil {
		return nil, err
	}

	return subject, nil
}

func (u *subjectUsecase) Delete(id uint) error {
	_, err := u.subjectRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("subject not found")
		}
		return err
	}

	return u.subjectRepo.Delete(id)
}

func (u *subjectUsecase) GetAll(page, perPage int, filters map[string]interface{}) ([]domain.Subject, int64, error) {
	return u.subjectRepo.GetAll(page, perPage, filters)
}
