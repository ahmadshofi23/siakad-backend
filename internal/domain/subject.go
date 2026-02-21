package domain

import "time"

type Subject struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Code         string    `json:"code" gorm:"unique;not null"`
	Name         string    `json:"name" gorm:"not null"`
	Category     string    `json:"category" gorm:"type:enum('wajib','muatan_lokal','ekstrakurikuler');default:'wajib'"`
	KKM          float64   `json:"kkm" gorm:"type:decimal(5,2);default:70.00"`
	HoursPerWeek int       `json:"hours_per_week" gorm:"default:2"`
	Curriculum   string    `json:"curriculum" gorm:"type:enum('K13','Merdeka');default:'K13'"`
	Description  string    `json:"description"`
	IsActive     bool      `json:"is_active" gorm:"default:true"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateSubjectRequest struct {
	Code         string  `json:"code" validate:"required,min=2,max=20"`
	Name         string  `json:"name" validate:"required,min=3,max=100"`
	Category     string  `json:"category" validate:"omitempty,oneof=wajib muatan_lokal ekstrakurikuler"`
	KKM          float64 `json:"kkm" validate:"omitempty,min=0,max=100"`
	HoursPerWeek int     `json:"hours_per_week" validate:"omitempty,min=1,max=10"`
	Curriculum   string  `json:"curriculum" validate:"omitempty,oneof=K13 Merdeka"`
	Description  string  `json:"description"`
}

type UpdateSubjectRequest struct {
	Name         string  `json:"name" validate:"required,min=3,max=100"`
	Category     string  `json:"category" validate:"omitempty,oneof=wajib muatan_lokal ekstrakurikuler"`
	KKM          float64 `json:"kkm" validate:"omitempty,min=0,max=100"`
	HoursPerWeek int     `json:"hours_per_week" validate:"omitempty,min=1,max=10"`
	Curriculum   string  `json:"curriculum" validate:"omitempty,oneof=K13 Merdeka"`
	Description  string  `json:"description"`
	IsActive     bool    `json:"is_active"`
}

type SubjectRepository interface {
	Create(subject *Subject) error
	FindByID(id uint) (*Subject, error)
	FindByCode(code string) (*Subject, error)
	Update(subject *Subject) error
	Delete(id uint) error
	GetAll(page, perPage int, filters map[string]interface{}) ([]Subject, int64, error)
}

type SubjectUsecase interface {
	Create(req *CreateSubjectRequest) (*Subject, error)
	GetByID(id uint) (*Subject, error)
	Update(id uint, req *UpdateSubjectRequest) (*Subject, error)
	Delete(id uint) error
	GetAll(page, perPage int, filters map[string]interface{}) ([]Subject, int64, error)
}
