package domain

import "time"

type TeacherAttendance struct {
	ID           int        `json:"id" gorm:"primaryKey"`
	TeacherID    int        `json:"teacher_id" gorm:"not null"`
	Date         time.Time  `json:"date" gorm:"type:date;not null"`
	CheckInTime  *time.Time `json:"check_in_time" gorm:"type:datetime"`
	CheckOutTime *time.Time `json:"check_out_time" gorm:"type:datetime"`
	Status       string     `json:"status" gorm:"type:enum('hadir','cuti','sakit','izin','alpa');default:'hadir'"`
	Location     string     `json:"location" gorm:"size:255"`
	IsLate       bool       `json:"is_late" gorm:"default:false"`
	Notes        string     `json:"notes" gorm:"type:text"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	// Relations
	Teacher *Teacher `json:"teacher,omitempty" gorm:"foreignKey:TeacherID"`
}

type CreateTeacherAttendanceRequest struct {
	TeacherID int    `json:"teacher_id" binding:"required"`
	Date      string `json:"date" binding:"required"` // Format: YYYY-MM-DD
	Status    string `json:"status" binding:"required,oneof=hadir cuti sakit izin alpa"`
	Location  string `json:"location"`
	Notes     string `json:"notes"`
}

type CheckInRequest struct {
	TeacherID int    `json:"teacher_id" binding:"required"`
	Location  string `json:"location"`
}

type CheckOutRequest struct {
	TeacherID int    `json:"teacher_id" binding:"required"`
	Notes     string `json:"notes"`
}

type UpdateTeacherAttendanceRequest struct {
	Status       string  `json:"status" binding:"omitempty,oneof=hadir cuti sakit izin alpa"`
	CheckInTime  *string `json:"check_in_time"`  // Format: YYYY-MM-DD HH:MM:SS
	CheckOutTime *string `json:"check_out_time"` // Format: YYYY-MM-DD HH:MM:SS
	Location     string  `json:"location"`
	IsLate       *bool   `json:"is_late"`
	Notes        string  `json:"notes"`
}

type TeacherAttendanceRecap struct {
	TeacherID      int     `json:"teacher_id"`
	TeacherName    string  `json:"teacher_name"`
	TotalHadir     int     `json:"total_hadir"`
	TotalCuti      int     `json:"total_cuti"`
	TotalSakit     int     `json:"total_sakit"`
	TotalIzin      int     `json:"total_izin"`
	TotalAlpa      int     `json:"total_alpa"`
	TotalLate      int     `json:"total_late"`
	TotalDays      int     `json:"total_days"`
	AttendanceRate float64 `json:"attendance_rate"` // Percentage
}

// Repository interface
type TeacherAttendanceRepository interface {
	Create(attendance *TeacherAttendance) error
	FindAll() ([]TeacherAttendance, error)
	FindByID(id int) (*TeacherAttendance, error)
	FindByTeacher(teacherID int) ([]TeacherAttendance, error)
	FindByDate(date time.Time) ([]TeacherAttendance, error)
	FindByTeacherAndDate(teacherID int, date time.Time) (*TeacherAttendance, error)
	FindByDateRange(teacherID int, startDate, endDate time.Time) ([]TeacherAttendance, error)
	Update(attendance *TeacherAttendance) error
	Delete(id int) error
	GetRecap(teacherID int, startDate, endDate time.Time) (*TeacherAttendanceRecap, error)
}

// Usecase interface
type TeacherAttendanceUsecase interface {
	CreateAttendance(req *CreateTeacherAttendanceRequest) (*TeacherAttendance, error)
	CheckIn(req *CheckInRequest) (*TeacherAttendance, error)
	CheckOut(req *CheckOutRequest) (*TeacherAttendance, error)
	CheckOutByID(attendanceID int, notes string) (*TeacherAttendance, error)
	GetAllAttendances() ([]TeacherAttendance, error)
	GetAttendanceByID(id int) (*TeacherAttendance, error)
	GetAttendancesByTeacher(teacherID int) ([]TeacherAttendance, error)
	GetAttendancesByDate(date string) ([]TeacherAttendance, error)
	UpdateAttendance(id int, req *UpdateTeacherAttendanceRequest) (*TeacherAttendance, error)
	DeleteAttendance(id int) error
	GetTeacherRecap(teacherID int, startDate, endDate string) (*TeacherAttendanceRecap, error)
	GetTeacherByUserID(userID uint) (*Teacher, error)
}
