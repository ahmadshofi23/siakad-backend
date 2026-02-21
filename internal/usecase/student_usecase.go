package usecase

import (
	"errors"
	"siakad-backend/internal/domain"
	"time"

	"gorm.io/gorm"
)

type studentUsecase struct {
	studentRepo domain.StudentRepository
	classRepo   domain.ClassRepository
}

func NewStudentUsecase(studentRepo domain.StudentRepository, classRepo domain.ClassRepository) domain.StudentUsecase {
	return &studentUsecase{
		studentRepo: studentRepo,
		classRepo:   classRepo,
	}
}

func (u *studentUsecase) Create(req *domain.CreateStudentRequest) (*domain.Student, error) {
	// Check if NISN already exists
	_, err := u.studentRepo.FindByNISN(req.NISN)
	if err == nil {
		return nil, errors.New("NISN already exists")
	}

	// Validate ClassID if provided
	if req.ClassID != nil {
		_, err := u.classRepo.FindByID(*req.ClassID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("class not found")
			}
			return nil, err
		}
	}

	// Parse birth date
	var birthDate *time.Time
	if req.BirthDate != "" {
		parsedDate, err := time.Parse("2006-01-02", req.BirthDate)
		if err != nil {
			return nil, errors.New("invalid birth_date format, use YYYY-MM-DD")
		}
		birthDate = &parsedDate
	}

	// Parse admission date
	var admissionDate *time.Time
	if req.AdmissionDate != "" {
		parsedDate, err := time.Parse("2006-01-02", req.AdmissionDate)
		if err != nil {
			return nil, errors.New("invalid admission_date format, use YYYY-MM-DD")
		}
		admissionDate = &parsedDate
	}

	// Set default status if not provided
	status := req.Status
	if status == "" {
		status = "aktif"
	}

	// Only set religion if provided
	var religion *string
	if req.Religion != "" {
		religion = &req.Religion
	}

	student := &domain.Student{
		NISN:            req.NISN,
		NIK:             req.NIK,
		FullName:        req.FullName,
		Nickname:        req.Nickname,
		Gender:          req.Gender,
		BirthPlace:      req.BirthPlace,
		BirthDate:       birthDate,
		Religion:        religion,
		Address:         req.Address,
		Phone:           req.Phone,
		Email:           req.Email,
		ClassID:         req.ClassID,
		Status:          status,
		AdmissionDate:   admissionDate,
		ParentName:      req.ParentName,
		ParentPhone:     req.ParentPhone,
		ParentJob:       req.ParentJob,
		ParentEducation: req.ParentEducation,
	}

	if err := u.studentRepo.Create(student); err != nil {
		return nil, err
	}

	return student, nil
}

func (u *studentUsecase) GetByID(id uint) (*domain.Student, error) {
	return u.studentRepo.FindByID(id)
}

func (u *studentUsecase) Update(id uint, req *domain.UpdateStudentRequest) (*domain.Student, error) {
	student, err := u.studentRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("student not found")
		}
		return nil, err
	}

	// Validate ClassID if provided
	if req.ClassID != nil {
		_, err := u.classRepo.FindByID(*req.ClassID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("class not found")
			}
			return nil, err
		}
	}

	// Parse birth date
	var birthDate *time.Time
	if req.BirthDate != "" {
		parsedDate, err := time.Parse("2006-01-02", req.BirthDate)
		if err != nil {
			return nil, errors.New("invalid birth_date format, use YYYY-MM-DD")
		}
		birthDate = &parsedDate
	}

	student.FullName = req.FullName
	student.Nickname = req.Nickname
	student.Gender = req.Gender
	student.BirthPlace = req.BirthPlace
	student.BirthDate = birthDate
	if req.Religion != "" {
		student.Religion = &req.Religion
	}
	student.Address = req.Address
	student.Phone = req.Phone
	student.Email = req.Email
	student.ClassID = req.ClassID
	if req.Status != "" {
		student.Status = req.Status
	}
	student.ParentName = req.ParentName
	student.ParentPhone = req.ParentPhone
	student.ParentJob = req.ParentJob
	student.ParentEducation = req.ParentEducation

	if err := u.studentRepo.Update(student); err != nil {
		return nil, err
	}

	return student, nil
}

func (u *studentUsecase) Delete(id uint) error {
	_, err := u.studentRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("student not found")
		}
		return err
	}

	return u.studentRepo.Delete(id)
}

func (u *studentUsecase) GetAll(page, perPage int, filters map[string]interface{}) ([]domain.Student, int64, error) {
	return u.studentRepo.GetAll(page, perPage, filters)
}
