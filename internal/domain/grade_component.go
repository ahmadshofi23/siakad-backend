package domain

import "time"

type GradeComponent struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Name         string    `json:"name" gorm:"not null"`
	Code         string    `json:"code" gorm:"not null"`
	Weight       float64   `json:"weight" gorm:"type:decimal(5,2);not null;default:0.00"`
	Description  string    `json:"description"`
	AcademicYear string    `json:"academic_year" gorm:"not null;default:'2024/2025'"`
	Semester     string    `json:"semester" gorm:"type:enum('ganjil','genap');not null;default:'ganjil'"`
	IsActive     bool      `json:"is_active" gorm:"not null;default:true"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type GradeComponentUsecase interface {
	Create(component *GradeComponent) error
	GetAll(academicYear, semester string) ([]GradeComponent, error)
	GetByID(id uint) (*GradeComponent, error)
	Update(id uint, component *GradeComponent) error
	Delete(id uint) error
}

type GradeComponentRepository interface {
	Create(component *GradeComponent) error
	FindAll(academicYear, semester string) ([]GradeComponent, error)
	FindByID(id uint) (*GradeComponent, error)
	Update(component *GradeComponent) error
	Delete(id uint) error
}
