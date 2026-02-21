package usecase

import (
	"errors"
	"siakad-backend/internal/domain"
	"time"

	"gorm.io/gorm"
)

type studentAttendanceUsecase struct {
	attendanceRepo domain.StudentAttendanceRepository
	studentRepo    domain.StudentRepository
	classRepo      domain.ClassRepository
}

func NewStudentAttendanceUsecase(
	attendanceRepo domain.StudentAttendanceRepository,
	studentRepo domain.StudentRepository,
	classRepo domain.ClassRepository,
) domain.StudentAttendanceUsecase {
	return &studentAttendanceUsecase{
		attendanceRepo: attendanceRepo,
		studentRepo:    studentRepo,
		classRepo:      classRepo,
	}
}

func (u *studentAttendanceUsecase) CreateAttendance(userID int, req *domain.CreateStudentAttendanceRequest) (*domain.StudentAttendance, error) {
	// Validate student exists and get student data
	student, err := u.studentRepo.FindByID(uint(req.StudentID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("student not found")
		}
		return nil, err
	}

	// Use class_id from student if not provided in request
	classID := req.ClassID
	if classID == 0 && student.ClassID != nil {
		classID = int(*student.ClassID)
	}
	
	// Validate class exists (only if class_id is provided and different from student's class)
	if req.ClassID != 0 && student.ClassID != nil && req.ClassID != int(*student.ClassID) {
		_, err = u.classRepo.FindByID(uint(req.ClassID))
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("class not found")
			}
			return nil, err
		}
	}

	// Parse date
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, errors.New("invalid date format, use YYYY-MM-DD")
	}

	// Parse time_in if provided
	var timeIn *string
	if req.TimeIn != "" {
		_, err := time.Parse("15:04", req.TimeIn)
		if err != nil {
			return nil, errors.New("invalid time_in format, use HH:MM")
		}
		timeIn = &req.TimeIn
	}

	attendance := &domain.StudentAttendance{
		StudentID: req.StudentID,
		ClassID:   classID, // Use class_id from student or request
		Date:      date,
		Status:    req.Status,
		TimeIn:    timeIn,
		IsLate:    req.IsLate,
		Notes:     req.Notes,
		CreatedBy: userID,
	}

	if err := u.attendanceRepo.Create(attendance); err != nil {
		return nil, err
	}

	return u.attendanceRepo.FindByID(attendance.ID)
}

func (u *studentAttendanceUsecase) BulkCreateAttendance(userID int, req *domain.BulkStudentAttendanceRequest) ([]domain.StudentAttendance, error) {
	// Validate class exists
	_, err := u.classRepo.FindByID(uint(req.ClassID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("class not found")
		}
		return nil, err
	}

	// Parse date
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, errors.New("invalid date format, use YYYY-MM-DD")
	}

	var attendances []domain.StudentAttendance
	for _, item := range req.Attendances {
		// Validate student exists
		_, err := u.studentRepo.FindByID(uint(item.StudentID))
		if err != nil {
			continue // Skip invalid students
		}

		attendance := domain.StudentAttendance{
			StudentID: item.StudentID,
			ClassID:   req.ClassID,
			Date:      date,
			Status:    item.Status,
			IsLate:    item.IsLate,
			Notes:     item.Notes,
			CreatedBy: userID,
		}
		attendances = append(attendances, attendance)
	}

	if len(attendances) == 0 {
		return nil, errors.New("no valid students found")
	}

	if err := u.attendanceRepo.BulkCreate(attendances); err != nil {
		return nil, err
	}

	return u.attendanceRepo.FindByClass(req.ClassID, date)
}

func (u *studentAttendanceUsecase) GetAllAttendances() ([]domain.StudentAttendance, error) {
	return u.attendanceRepo.FindAll()
}

func (u *studentAttendanceUsecase) GetAttendanceByID(id int) (*domain.StudentAttendance, error) {
	return u.attendanceRepo.FindByID(id)
}

func (u *studentAttendanceUsecase) GetAttendancesByStudent(studentID int) ([]domain.StudentAttendance, error) {
	return u.attendanceRepo.FindByStudent(studentID)
}

func (u *studentAttendanceUsecase) GetAttendancesByClass(classID int, date string) ([]domain.StudentAttendance, error) {
	parsedDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, errors.New("invalid date format, use YYYY-MM-DD")
	}
	return u.attendanceRepo.FindByClass(classID, parsedDate)
}

func (u *studentAttendanceUsecase) UpdateAttendance(id int, req *domain.UpdateStudentAttendanceRequest) (*domain.StudentAttendance, error) {
	attendance, err := u.attendanceRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("attendance not found")
		}
		return nil, err
	}

	// Update fields if provided
	if req.Status != "" {
		attendance.Status = req.Status
	}
	if req.TimeIn != nil && *req.TimeIn != "" {
		_, err := time.Parse("15:04", *req.TimeIn)
		if err != nil {
			return nil, errors.New("invalid time_in format, use HH:MM")
		}
		attendance.TimeIn = req.TimeIn
	}
	if req.IsLate != nil {
		attendance.IsLate = *req.IsLate
	}
	if req.Notes != "" {
		attendance.Notes = req.Notes
	}

	if err := u.attendanceRepo.Update(attendance); err != nil {
		return nil, err
	}

	return u.attendanceRepo.FindByID(id)
}

func (u *studentAttendanceUsecase) DeleteAttendance(id int) error {
	_, err := u.attendanceRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("attendance not found")
		}
		return err
	}
	return u.attendanceRepo.Delete(id)
}

func (u *studentAttendanceUsecase) GetStudentRecap(studentID int, startDate, endDate string) (*domain.StudentAttendanceRecap, error) {
	var start, end time.Time
	var err error

	if startDate != "" {
		start, err = time.Parse("2006-01-02", startDate)
		if err != nil {
			return nil, errors.New("invalid start_date format, use YYYY-MM-DD")
		}
	}

	if endDate != "" {
		end, err = time.Parse("2006-01-02", endDate)
		if err != nil {
			return nil, errors.New("invalid end_date format, use YYYY-MM-DD")
		}
	}

	return u.attendanceRepo.GetRecap(studentID, start, end)
}

func (u *studentAttendanceUsecase) GetClassRecap(classID int, startDate, endDate string) ([]domain.StudentAttendanceRecap, error) {
	var start, end time.Time
	var err error

	if startDate != "" {
		start, err = time.Parse("2006-01-02", startDate)
		if err != nil {
			return nil, errors.New("invalid start_date format, use YYYY-MM-DD")
		}
	}

	if endDate != "" {
		end, err = time.Parse("2006-01-02", endDate)
		if err != nil {
			return nil, errors.New("invalid end_date format, use YYYY-MM-DD")
		}
	}

	return u.attendanceRepo.GetClassRecap(classID, start, end)
}
