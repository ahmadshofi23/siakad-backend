package domain

import "time"

type Schedule struct {
	ID           int       `json:"id" gorm:"primaryKey"`
	ClassID      int       `json:"class_id" gorm:"not null"`
	SubjectID    int       `json:"subject_id" gorm:"not null"`
	TeacherID    int       `json:"teacher_id" gorm:"not null"`
	DayOfWeek    string    `json:"day_of_week" gorm:"type:enum('senin','selasa','rabu','kamis','jumat','sabtu');not null"`
	StartTime    string    `json:"start_time" gorm:"type:time;not null"`
	EndTime      string    `json:"end_time" gorm:"type:time;not null"`
	Room         string    `json:"room" gorm:"size:50"`
	Semester     string    `json:"semester" gorm:"type:enum('ganjil','genap');default:'ganjil'"`
	AcademicYear string    `json:"academic_year" gorm:"size:9;default:'2024/2025'"`
	IsActive     bool      `json:"is_active" gorm:"default:true"`
	Notes        string    `json:"notes" gorm:"type:text"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// Relations
	Class   *Class   `json:"class,omitempty" gorm:"foreignKey:ClassID"`
	Subject *Subject `json:"subject,omitempty" gorm:"foreignKey:SubjectID"`
	Teacher *Teacher `json:"teacher,omitempty" gorm:"foreignKey:TeacherID"`
}

type CreateScheduleRequest struct {
	ClassID      int    `json:"class_id" binding:"required"`
	SubjectID    int    `json:"subject_id" binding:"required"`
	TeacherID    int    `json:"teacher_id" binding:"required"`
	DayOfWeek    string `json:"day_of_week" binding:"required,oneof=senin selasa rabu kamis jumat sabtu"`
	StartTime    string `json:"start_time" binding:"required"`
	EndTime      string `json:"end_time" binding:"required"`
	Room         string `json:"room"`
	Semester     string `json:"semester" binding:"omitempty,oneof=ganjil genap"`
	AcademicYear string `json:"academic_year"`
	Notes        string `json:"notes"`
}

type UpdateScheduleRequest struct {
	ClassID      int    `json:"class_id"`
	SubjectID    int    `json:"subject_id"`
	TeacherID    int    `json:"teacher_id"`
	DayOfWeek    string `json:"day_of_week" binding:"omitempty,oneof=senin selasa rabu kamis jumat sabtu"`
	StartTime    string `json:"start_time"`
	EndTime      string `json:"end_time"`
	Room         string `json:"room"`
	Semester     string `json:"semester" binding:"omitempty,oneof=ganjil genap"`
	AcademicYear string `json:"academic_year"`
	IsActive     *bool  `json:"is_active"`
	Notes        string `json:"notes"`
}

type ScheduleConflict struct {
	Type    string    `json:"type"` // "teacher" or "room"
	Message string    `json:"message"`
	Existing *Schedule `json:"existing_schedule"`
}

// Repository interface
type ScheduleRepository interface {
	Create(schedule *Schedule) error
	FindAll() ([]Schedule, error)
	FindByID(id int) (*Schedule, error)
	FindByClass(classID int) ([]Schedule, error)
	FindByTeacher(teacherID int) ([]Schedule, error)
	FindByClassAndDay(classID int, day string) ([]Schedule, error)
	Update(schedule *Schedule) error
	Delete(id int) error
	CheckConflict(schedule *Schedule) (*ScheduleConflict, error)
}

// Usecase interface
type ScheduleUsecase interface {
	CreateSchedule(req *CreateScheduleRequest) (*Schedule, error)
	GetAllSchedules() ([]Schedule, error)
	GetScheduleByID(id int) (*Schedule, error)
	GetSchedulesByClass(classID int) ([]Schedule, error)
	GetSchedulesByTeacher(teacherID int) ([]Schedule, error)
	UpdateSchedule(id int, req *UpdateScheduleRequest) (*Schedule, error)
	DeleteSchedule(id int) error
	ValidateSchedule(schedule *Schedule) (*ScheduleConflict, error)
}
