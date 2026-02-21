package usecase

import (
	"errors"
	"siakad-backend/internal/domain"
	"time"

	"gorm.io/gorm"
)

type teacherUsecase struct {
	teacherRepo domain.TeacherRepository
	userRepo    domain.UserRepository
}

func NewTeacherUsecase(teacherRepo domain.TeacherRepository, userRepo domain.UserRepository) domain.TeacherUsecase {
	return &teacherUsecase{
		teacherRepo: teacherRepo,
		userRepo:    userRepo,
	}
}

func (u *teacherUsecase) Create(req *domain.CreateTeacherRequest) (*domain.Teacher, error) {
	// Check if NIP already exists (if provided)
	if req.NIP != "" {
		_, err := u.teacherRepo.FindByNIP(req.NIP)
		if err == nil {
			return nil, errors.New("NIP already exists")
		}
	}

	// Validate UserID if provided
	if req.UserID != nil {
		_, err := u.userRepo.FindByID(*req.UserID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("user not found")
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

	// Parse join date
	var joinDate *time.Time
	if req.JoinDate != "" {
		parsedDate, err := time.Parse("2006-01-02", req.JoinDate)
		if err != nil {
			return nil, errors.New("invalid join_date format, use YYYY-MM-DD")
		}
		joinDate = &parsedDate
	}

	// Only set religion if provided
	var religion *string
	if req.Religion != "" {
		religion = &req.Religion
	}

	teacher := &domain.Teacher{
		NIP:              req.NIP,
		NUPTK:            req.NUPTK,
		NIK:              req.NIK,
		UserID:           req.UserID,
		FullName:         req.FullName,
		Gender:           req.Gender,
		BirthPlace:       req.BirthPlace,
		BirthDate:        birthDate,
		Religion:         religion,
		Address:          req.Address,
		Phone:            req.Phone,
		Email:            req.Email,
		EducationLevel:   req.EducationLevel,
		Major:            req.Major,
		Certification:    req.Certification,
		EmploymentStatus: req.EmploymentStatus,
		JoinDate:         joinDate,
		IsActive:         true,
	}

	if err := u.teacherRepo.Create(teacher); err != nil {
		return nil, err
	}

	return teacher, nil
}

func (u *teacherUsecase) GetByID(id uint) (*domain.Teacher, error) {
	return u.teacherRepo.FindByID(id)
}

func (u *teacherUsecase) Update(id uint, req *domain.UpdateTeacherRequest) (*domain.Teacher, error) {
	teacher, err := u.teacherRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("teacher not found")
		}
		return nil, err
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

	// Only update fields that are provided
	if req.FullName != "" {
		teacher.FullName = req.FullName
	}
	if req.Gender != "" {
		teacher.Gender = req.Gender
	}
	if req.BirthPlace != "" {
		teacher.BirthPlace = req.BirthPlace
	}
	if birthDate != nil {
		teacher.BirthDate = birthDate
	}
	if req.Religion != "" {
		teacher.Religion = &req.Religion
	}
	if req.Address != "" {
		teacher.Address = req.Address
	}
	if req.Phone != "" {
		teacher.Phone = req.Phone
	}
	if req.Email != "" {
		teacher.Email = req.Email
	}
	if req.EducationLevel != "" {
		teacher.EducationLevel = req.EducationLevel
	}
	if req.Major != "" {
		teacher.Major = req.Major
	}
	if req.Certification != "" {
		teacher.Certification = req.Certification
	}
	if req.EmploymentStatus != "" {
		teacher.EmploymentStatus = req.EmploymentStatus
	}
	// IsActive is boolean, always update
	teacher.IsActive = req.IsActive

	if err := u.teacherRepo.Update(teacher); err != nil {
		return nil, err
	}

	return teacher, nil
}

func (u *teacherUsecase) Delete(id uint) error {
	_, err := u.teacherRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("teacher not found")
		}
		return err
	}

	return u.teacherRepo.Delete(id)
}

func (u *teacherUsecase) GetAll(page, perPage int, filters map[string]interface{}) ([]domain.Teacher, int64, error) {
	return u.teacherRepo.GetAll(page, perPage, filters)
}
