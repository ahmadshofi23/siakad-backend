package usecase

import (
	"errors"
	"siakad-backend/internal/domain"
	"time"

	"gorm.io/gorm"
)

type scheduleUsecase struct {
	scheduleRepo domain.ScheduleRepository
	classRepo    domain.ClassRepository
	subjectRepo  domain.SubjectRepository
	teacherRepo  domain.TeacherRepository
}

func NewScheduleUsecase(
	scheduleRepo domain.ScheduleRepository,
	classRepo domain.ClassRepository,
	subjectRepo domain.SubjectRepository,
	teacherRepo domain.TeacherRepository,
) domain.ScheduleUsecase {
	return &scheduleUsecase{
		scheduleRepo: scheduleRepo,
		classRepo:    classRepo,
		subjectRepo:  subjectRepo,
		teacherRepo:  teacherRepo,
	}
}

func (u *scheduleUsecase) CreateSchedule(req *domain.CreateScheduleRequest) (*domain.Schedule, error) {
	// Validate class exists
	_, err := u.classRepo.FindByID(uint(req.ClassID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("class not found")
		}
		return nil, err
	}

	// Validate subject exists
	_, err = u.subjectRepo.FindByID(uint(req.SubjectID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("subject not found")
		}
		return nil, err
	}

	// Validate teacher exists
	_, err = u.teacherRepo.FindByID(uint(req.TeacherID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("teacher not found")
		}
		return nil, err
	}

	// Parse time strings
	startTime, err := time.Parse("15:04", req.StartTime)
	if err != nil {
		return nil, errors.New("invalid start_time format, use HH:MM")
	}

	endTime, err := time.Parse("15:04", req.EndTime)
	if err != nil {
		return nil, errors.New("invalid end_time format, use HH:MM")
	}

	// Validate time range
	if !endTime.After(startTime) {
		return nil, errors.New("end_time must be after start_time")
	}

	schedule := &domain.Schedule{
		ClassID:      req.ClassID,
		SubjectID:    req.SubjectID,
		TeacherID:    req.TeacherID,
		DayOfWeek:    req.DayOfWeek,
		StartTime:    req.StartTime,
		EndTime:      req.EndTime,
		Room:         req.Room,
		Semester:     req.Semester,
		AcademicYear: req.AcademicYear,
	}

	// Check for conflicts
	conflict, err := u.scheduleRepo.CheckConflict(schedule)
	if err != nil {
		return nil, err
	}
	if conflict != nil {
		return nil, errors.New(conflict.Message)
	}

	if err := u.scheduleRepo.Create(schedule); err != nil {
		return nil, err
	}

	return u.scheduleRepo.FindByID(schedule.ID)
}

func (u *scheduleUsecase) GetAllSchedules() ([]domain.Schedule, error) {
	return u.scheduleRepo.FindAll()
}

func (u *scheduleUsecase) GetScheduleByID(id int) (*domain.Schedule, error) {
	return u.scheduleRepo.FindByID(id)
}

func (u *scheduleUsecase) GetSchedulesByClass(classID int) ([]domain.Schedule, error) {
	return u.scheduleRepo.FindByClass(classID)
}

func (u *scheduleUsecase) GetSchedulesByTeacher(teacherID int) ([]domain.Schedule, error) {
	return u.scheduleRepo.FindByTeacher(teacherID)
}

func (u *scheduleUsecase) UpdateSchedule(id int, req *domain.UpdateScheduleRequest) (*domain.Schedule, error) {
	schedule, err := u.scheduleRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("schedule not found")
		}
		return nil, err
	}

	// Update fields if provided
	if req.SubjectID != 0 {
		_, err = u.subjectRepo.FindByID(uint(req.SubjectID))
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("subject not found")
			}
			return nil, err
		}
		schedule.SubjectID = req.SubjectID
	}

	if req.TeacherID != 0 {
		_, err = u.teacherRepo.FindByID(uint(req.TeacherID))
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("teacher not found")
			}
			return nil, err
		}
		schedule.TeacherID = req.TeacherID
	}

	if req.DayOfWeek != "" {
		schedule.DayOfWeek = req.DayOfWeek
	}
	if req.StartTime != "" {
		schedule.StartTime = req.StartTime
	}
	if req.EndTime != "" {
		schedule.EndTime = req.EndTime
	}
	if req.Room != "" {
		schedule.Room = req.Room
	}

	// Check for conflicts
	conflict, err := u.scheduleRepo.CheckConflict(schedule)
	if err != nil {
		return nil, err
	}
	if conflict != nil {
		return nil, errors.New(conflict.Message)
	}

	if err := u.scheduleRepo.Update(schedule); err != nil {
		return nil, err
	}

	return u.scheduleRepo.FindByID(id)
}

func (u *scheduleUsecase) DeleteSchedule(id int) error {
	_, err := u.scheduleRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("schedule not found")
		}
		return err
	}
	return u.scheduleRepo.Delete(id)
}

func (u *scheduleUsecase) ValidateSchedule(schedule *domain.Schedule) (*domain.ScheduleConflict, error) {
	return u.scheduleRepo.CheckConflict(schedule)
}
