package domain

import "time"

type StudentExtracurricular struct {
	ID                uint             `json:"id" gorm:"primaryKey"`
	StudentID         uint             `json:"student_id" gorm:"not null"`
	Student           *Student         `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	ExtracurricularID uint             `json:"extracurricular_id" gorm:"not null"`
	Extracurricular   *Extracurricular `json:"extracurricular,omitempty" gorm:"foreignKey:ExtracurricularID"`
	AcademicYear      string           `json:"academic_year" gorm:"not null;default:'2024/2025'"`
	Semester          string           `json:"semester" gorm:"type:enum('ganjil','genap');not null;default:'ganjil'"`
	Grade             string           `json:"grade"`
	Description       string           `json:"description"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`
}

type StudentExtracurricularUsecase interface {
	Assign(assignment *StudentExtracurricular) error
	GetAll(extracurricularID uint, academicYear, semester string) ([]StudentExtracurricular, error)
	GetByStudent(studentID uint, academicYear, semester string) ([]StudentExtracurricular, error)
	GetByID(id uint) (*StudentExtracurricular, error)
	Update(id uint, assignment *StudentExtracurricular) error
	Delete(id uint) error
}

type StudentExtracurricularRepository interface {
	Create(assignment *StudentExtracurricular) error
	FindAll(extracurricularID uint, academicYear, semester string) ([]StudentExtracurricular, error)
	FindByStudent(studentID uint, academicYear, semester string) ([]StudentExtracurricular, error)
	FindByID(id uint) (*StudentExtracurricular, error)
	Update(assignment *StudentExtracurricular) error
	Delete(id uint) error
}
