package domain

import "time"

type Class struct {
	ID                 uint      `json:"id" gorm:"primaryKey"`
	Name               string    `json:"name" gorm:"not null"`
	Level              int       `json:"level" gorm:"not null;check:level >= 1 AND level <= 6"`
	AcademicYear       string    `json:"academic_year" gorm:"not null"`
	Semester           string    `json:"semester" gorm:"type:enum('1','2');not null"`
	HomeroomTeacherID  *uint     `json:"homeroom_teacher_id"`
	HomeroomTeacher    *Teacher  `json:"homeroom_teacher,omitempty" gorm:"foreignKey:HomeroomTeacherID"`
	Capacity           int       `json:"capacity" gorm:"default:30"`
	Room               string    `json:"room"`
	IsActive           bool      `json:"is_active" gorm:"default:true"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type CreateClassRequest struct {
	Name              string `json:"name" validate:"required,min=1,max=50"`
	Level             int    `json:"level" validate:"required,min=1,max=6"`
	AcademicYear      string `json:"academic_year" validate:"required"`
	Semester          string `json:"semester" validate:"required,oneof=1 2"`
	HomeroomTeacherID *uint  `json:"homeroom_teacher_id"`
	Capacity          int    `json:"capacity" validate:"omitempty,min=1,max=50"`
	Room              string `json:"room"`
}

type UpdateClassRequest struct {
	Name              string `json:"name" validate:"required,min=1,max=50"`
	HomeroomTeacherID *uint  `json:"homeroom_teacher_id"`
	Capacity          int    `json:"capacity" validate:"omitempty,min=1,max=50"`
	Room              string `json:"room"`
	IsActive          bool   `json:"is_active"`
}

type ClassRepository interface {
	Create(class *Class) error
	FindByID(id uint) (*Class, error)
	Update(class *Class) error
	Delete(id uint) error
	GetAll(page, perPage int, filters map[string]interface{}) ([]Class, int64, error)
}

type ClassUsecase interface {
	Create(req *CreateClassRequest) (*Class, error)
	GetByID(id uint) (*Class, error)
	Update(id uint, req *UpdateClassRequest) (*Class, error)
	Delete(id uint) error
	GetAll(page, perPage int, filters map[string]interface{}) ([]Class, int64, error)
}
