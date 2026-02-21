package usecase

import (
	"errors"
	"siakad-backend/internal/domain"
	"time"

	"gorm.io/gorm"
)

type teacherAttendanceUsecase struct {
	attendanceRepo domain.TeacherAttendanceRepository
	teacherRepo    domain.TeacherRepository
}

func NewTeacherAttendanceUsecase(
	attendanceRepo domain.TeacherAttendanceRepository,
	teacherRepo domain.TeacherRepository,
) domain.TeacherAttendanceUsecase {
	return &teacherAttendanceUsecase{
		attendanceRepo: attendanceRepo,
		teacherRepo:    teacherRepo,
	}
}

func (u *teacherAttendanceUsecase) CreateAttendance(req *domain.CreateTeacherAttendanceRequest) (*domain.TeacherAttendance, error) {
	// Validate teacher exists
	_, err := u.teacherRepo.FindByID(uint(req.TeacherID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("teacher not found")
		}
		return nil, err
	}

	// Parse date
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, errors.New("invalid date format, use YYYY-MM-DD")
	}

	// Check if attendance already exists
	existing, _ := u.attendanceRepo.FindByTeacherAndDate(req.TeacherID, date)
	if existing != nil {
		return nil, errors.New("attendance already exists for this date")
	}

	attendance := &domain.TeacherAttendance{
		TeacherID: req.TeacherID,
		Date:      date,
		Status:    req.Status,
		Location:  req.Location,
		Notes:     req.Notes,
	}

	if err := u.attendanceRepo.Create(attendance); err != nil {
		return nil, err
	}

	return u.attendanceRepo.FindByID(attendance.ID)
}

func (u *teacherAttendanceUsecase) CheckIn(req *domain.CheckInRequest) (*domain.TeacherAttendance, error) {
	// Validate teacher exists
	_, err := u.teacherRepo.FindByID(uint(req.TeacherID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("teacher not found")
		}
		return nil, err
	}

	today := time.Now()
	checkInTime := time.Now()

	// Check if already checked in today
	existing, _ := u.attendanceRepo.FindByTeacherAndDate(req.TeacherID, today)
	if existing != nil {
		return nil, errors.New("already checked in today")
	}

	// Determine if late (after 07:30)
	lateThreshold := time.Date(today.Year(), today.Month(), today.Day(), 7, 30, 0, 0, today.Location())
	isLate := checkInTime.After(lateThreshold)

	attendance := &domain.TeacherAttendance{
		TeacherID:   req.TeacherID,
		Date:        today,
		CheckInTime: &checkInTime,
		Status:      "hadir",
		Location:    req.Location,
		IsLate:      isLate,
	}

	if err := u.attendanceRepo.Create(attendance); err != nil {
		return nil, err
	}

	return u.attendanceRepo.FindByID(attendance.ID)
}

func (u *teacherAttendanceUsecase) CheckOut(req *domain.CheckOutRequest) (*domain.TeacherAttendance, error) {
	// Validate teacher exists
	_, err := u.teacherRepo.FindByID(uint(req.TeacherID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("teacher not found")
		}
		return nil, err
	}

	today := time.Now()

	// Find today's attendance
	attendance, err := u.attendanceRepo.FindByTeacherAndDate(req.TeacherID, today)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("no check-in record found for today")
		}
		return nil, err
	}

	// Check if already checked out
	if attendance.CheckOutTime != nil {
		return nil, errors.New("already checked out today")
	}

	checkOutTime := time.Now()
	attendance.CheckOutTime = &checkOutTime
	if req.Notes != "" {
		attendance.Notes = req.Notes
	}

	if err := u.attendanceRepo.Update(attendance); err != nil {
		return nil, err
	}

	return u.attendanceRepo.FindByID(attendance.ID)
}

func (u *teacherAttendanceUsecase) CheckOutByID(attendanceID int, notes string) (*domain.TeacherAttendance, error) {
	// Find attendance by ID
	attendance, err := u.attendanceRepo.FindByID(attendanceID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("attendance record not found")
		}
		return nil, err
	}

	// Check if already checked out
	if attendance.CheckOutTime != nil {
		return nil, errors.New("already checked out")
	}

	// Set checkout time
	checkOutTime := time.Now()
	attendance.CheckOutTime = &checkOutTime
	if notes != "" {
		attendance.Notes = notes
	}

	if err := u.attendanceRepo.Update(attendance); err != nil {
		return nil, err
	}

	return u.attendanceRepo.FindByID(attendance.ID)
}

func (u *teacherAttendanceUsecase) GetAllAttendances() ([]domain.TeacherAttendance, error) {
	return u.attendanceRepo.FindAll()
}

func (u *teacherAttendanceUsecase) GetAttendanceByID(id int) (*domain.TeacherAttendance, error) {
	return u.attendanceRepo.FindByID(id)
}

func (u *teacherAttendanceUsecase) GetAttendancesByTeacher(teacherID int) ([]domain.TeacherAttendance, error) {
	return u.attendanceRepo.FindByTeacher(teacherID)
}

func (u *teacherAttendanceUsecase) GetAttendancesByDate(date string) ([]domain.TeacherAttendance, error) {
	parsedDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, errors.New("invalid date format, use YYYY-MM-DD")
	}
	return u.attendanceRepo.FindByDate(parsedDate)
}

func (u *teacherAttendanceUsecase) UpdateAttendance(id int, req *domain.UpdateTeacherAttendanceRequest) (*domain.TeacherAttendance, error) {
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
	if req.CheckInTime != nil && *req.CheckInTime != "" {
		parsed, err := time.Parse("2006-01-02 15:04:05", *req.CheckInTime)
		if err != nil {
			return nil, errors.New("invalid check_in_time format, use YYYY-MM-DD HH:MM:SS")
		}
		attendance.CheckInTime = &parsed
	}
	if req.CheckOutTime != nil && *req.CheckOutTime != "" {
		parsed, err := time.Parse("2006-01-02 15:04:05", *req.CheckOutTime)
		if err != nil {
			return nil, errors.New("invalid check_out_time format, use YYYY-MM-DD HH:MM:SS")
		}
		attendance.CheckOutTime = &parsed
	}
	if req.Location != "" {
		attendance.Location = req.Location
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

func (u *teacherAttendanceUsecase) DeleteAttendance(id int) error {
	_, err := u.attendanceRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("attendance not found")
		}
		return err
	}
	return u.attendanceRepo.Delete(id)
}

func (u *teacherAttendanceUsecase) GetTeacherRecap(teacherID int, startDate, endDate string) (*domain.TeacherAttendanceRecap, error) {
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

	return u.attendanceRepo.GetRecap(teacherID, start, end)
}

// GetTeacherByUserID gets teacher by user_id
func (u *teacherAttendanceUsecase) GetTeacherByUserID(userID uint) (*domain.Teacher, error) {
	return u.teacherRepo.FindByUserID(userID)
}
