package domain

import "time"

type Extracurricular struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	Name            string    `json:"name" gorm:"not null"`
	Category        string    `json:"category"`
	Description     string    `json:"description"`
	TeacherID       *uint     `json:"teacher_id"`
	Teacher         *Teacher  `json:"teacher,omitempty" gorm:"foreignKey:TeacherID"`
	Schedule        string    `json:"schedule"`
	MaxParticipants *int      `json:"max_participants"`
	IsActive        bool      `json:"is_active" gorm:"not null;default:true"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type ExtracurricularUsecase interface {
	Create(extracurricular *Extracurricular) error
	GetAll() ([]Extracurricular, error)
	GetActive() ([]Extracurricular, error)
	GetByID(id uint) (*Extracurricular, error)
	Update(id uint, extracurricular *Extracurricular) error
	Delete(id uint) error
}

type ExtracurricularRepository interface {
	Create(extracurricular *Extracurricular) error
	FindAll() ([]Extracurricular, error)
	FindActive() ([]Extracurricular, error)
	FindByID(id uint) (*Extracurricular, error)
	Update(extracurricular *Extracurricular) error
	Delete(id uint) error
}
