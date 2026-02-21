package domain

import "time"

type StudentAttendance struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	StudentID int       `json:"student_id" gorm:"not null"`
	ClassID   int       `json:"class_id" gorm:"not null"`
	Date      time.Time `json:"date" gorm:"type:date;not null"`
	Status    string    `json:"status" gorm:"type:enum('hadir','sakit','izin','alpa');default:'hadir'"`
	TimeIn    *string   `json:"time_in" gorm:"type:time"`
	IsLate    bool      `json:"is_late" gorm:"default:false"`
	Notes     string    `json:"notes" gorm:"type:text"`
	CreatedBy int       `json:"created_by" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relations
	Student *Student `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	Class   *Class   `json:"class,omitempty" gorm:"foreignKey:ClassID"`
	Creator *User    `json:"creator,omitempty" gorm:"foreignKey:CreatedBy"`
}

type CreateStudentAttendanceRequest struct {
	StudentID int    `json:"student_id" binding:"required"`
	ClassID   int    `json:"class_id"` // Optional - will use student's class if not provided
	Date      string `json:"date" binding:"required"` // Format: YYYY-MM-DD
	Status    string `json:"status" binding:"required,oneof=hadir sakit izin alpa"`
	TimeIn    string `json:"time_in"`                   // Format: HH:MM:SS
	IsLate    bool   `json:"is_late"`
	Notes     string `json:"notes"`
}

type BulkStudentAttendanceRequest struct {
	ClassID   int                               `json:"class_id" binding:"required"`
	Date      string                            `json:"date" binding:"required"`
	Attendances []StudentAttendanceItem         `json:"attendances" binding:"required,dive"`
}

type StudentAttendanceItem struct {
	StudentID int    `json:"student_id" binding:"required"`
	Status    string `json:"status" binding:"required,oneof=hadir sakit izin alpa"`
	TimeIn    string `json:"time_in"`
	IsLate    bool   `json:"is_late"`
	Notes     string `json:"notes"`
}

type UpdateStudentAttendanceRequest struct {
	Status string  `json:"status" binding:"omitempty,oneof=hadir sakit izin alpa"`
	TimeIn *string `json:"time_in"`
	IsLate *bool   `json:"is_late"`
	Notes  string  `json:"notes"`
}

type StudentAttendanceRecap struct {
	StudentID       int     `json:"student_id"`
	StudentName     string  `json:"student_name"`
	TotalHadir      int     `json:"total_hadir"`
	TotalSakit      int     `json:"total_sakit"`
	TotalIzin       int     `json:"total_izin"`
	TotalAlpa       int     `json:"total_alpa"`
	TotalDays       int     `json:"total_days"`
	AttendanceRate  float64 `json:"attendance_rate"` // Percentage
}

// Repository interface
type StudentAttendanceRepository interface {
	Create(attendance *StudentAttendance) error
	BulkCreate(attendances []StudentAttendance) error
	FindAll() ([]StudentAttendance, error)
	FindByID(id int) (*StudentAttendance, error)
	FindByStudent(studentID int) ([]StudentAttendance, error)
	FindByClass(classID int, date time.Time) ([]StudentAttendance, error)
	FindByDateRange(studentID int, startDate, endDate time.Time) ([]StudentAttendance, error)
	Update(attendance *StudentAttendance) error
	Delete(id int) error
	GetRecap(studentID int, startDate, endDate time.Time) (*StudentAttendanceRecap, error)
	GetClassRecap(classID int, startDate, endDate time.Time) ([]StudentAttendanceRecap, error)
}

// Usecase interface
type StudentAttendanceUsecase interface {
	CreateAttendance(userID int, req *CreateStudentAttendanceRequest) (*StudentAttendance, error)
	BulkCreateAttendance(userID int, req *BulkStudentAttendanceRequest) ([]StudentAttendance, error)
	GetAllAttendances() ([]StudentAttendance, error)
	GetAttendanceByID(id int) (*StudentAttendance, error)
	GetAttendancesByStudent(studentID int) ([]StudentAttendance, error)
	GetAttendancesByClass(classID int, date string) ([]StudentAttendance, error)
	UpdateAttendance(id int, req *UpdateStudentAttendanceRequest) (*StudentAttendance, error)
	DeleteAttendance(id int) error
	GetStudentRecap(studentID int, startDate, endDate string) (*StudentAttendanceRecap, error)
	GetClassRecap(classID int, startDate, endDate string) ([]StudentAttendanceRecap, error)
}
