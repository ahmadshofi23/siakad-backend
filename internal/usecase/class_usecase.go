package usecase

import (
	"errors"
	"siakad-backend/internal/domain"

	"gorm.io/gorm"
)

type classUsecase struct {
	classRepo   domain.ClassRepository
	teacherRepo domain.TeacherRepository
}

func NewClassUsecase(classRepo domain.ClassRepository, teacherRepo domain.TeacherRepository) domain.ClassUsecase {
	return &classUsecase{
		classRepo:   classRepo,
		teacherRepo: teacherRepo,
	}
}

func (u *classUsecase) Create(req *domain.CreateClassRequest) (*domain.Class, error) {
	// Validate HomeroomTeacherID if provided
	if req.HomeroomTeacherID != nil {
		teacher, err := u.teacherRepo.FindByID(*req.HomeroomTeacherID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("homeroom teacher not found")
			}
			return nil, err
		}

		// Check if teacher is active
		if !teacher.IsActive {
			return nil, errors.New("homeroom teacher is not active")
		}
	}

	// Set default capacity if not provided
	capacity := req.Capacity
	if capacity == 0 {
		capacity = 30
	}

	class := &domain.Class{
		Name:              req.Name,
		Level:             req.Level,
		AcademicYear:      req.AcademicYear,
		Semester:          req.Semester,
		HomeroomTeacherID: req.HomeroomTeacherID,
		Capacity:          capacity,
		Room:              req.Room,
		IsActive:          true,
	}

	if err := u.classRepo.Create(class); err != nil {
		return nil, err
	}

	return class, nil
}

func (u *classUsecase) GetByID(id uint) (*domain.Class, error) {
	return u.classRepo.FindByID(id)
}

func (u *classUsecase) Update(id uint, req *domain.UpdateClassRequest) (*domain.Class, error) {
	class, err := u.classRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("class not found")
		}
		return nil, err
	}

	// Validate HomeroomTeacherID if provided
	if req.HomeroomTeacherID != nil {
		teacher, err := u.teacherRepo.FindByID(*req.HomeroomTeacherID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("homeroom teacher not found")
			}
			return nil, err
		}

		// Check if teacher is active
		if !teacher.IsActive {
			return nil, errors.New("homeroom teacher is not active")
		}
	}

	class.Name = req.Name
	class.HomeroomTeacherID = req.HomeroomTeacherID
	if req.Capacity > 0 {
		class.Capacity = req.Capacity
	}
	class.Room = req.Room
	class.IsActive = req.IsActive

	if err := u.classRepo.Update(class); err != nil {
		return nil, err
	}

	return class, nil
}

func (u *classUsecase) Delete(id uint) error {
	_, err := u.classRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("class not found")
		}
		return err
	}

	return u.classRepo.Delete(id)
}

func (u *classUsecase) GetAll(page, perPage int, filters map[string]interface{}) ([]domain.Class, int64, error) {
	return u.classRepo.GetAll(page, perPage, filters)
}
