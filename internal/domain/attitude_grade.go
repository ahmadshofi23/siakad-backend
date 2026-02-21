package domain

import "time"

type AttitudeGrade struct {
	ID           uint     `json:"id" gorm:"primaryKey"`
	StudentID    uint     `json:"student_id" gorm:"not null"`
	Student      *Student `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	ClassID      uint     `json:"class_id" gorm:"not null"`
	Class        *Class   `json:"class,omitempty" gorm:"foreignKey:ClassID"`
	AspectType   string   `json:"aspect_type" gorm:"type:enum('spiritual','social');not null"`
	AspectName   string   `json:"aspect_name" gorm:"not null"`
	Grade        string   `json:"grade" gorm:"type:enum('A','B','C','D');not null"`
	Description  string   `json:"description"`
	AcademicYear string   `json:"academic_year" gorm:"not null;default:'2024/2025'"`
	Semester     string   `json:"semester" gorm:"type:enum('ganjil','genap');not null;default:'ganjil'"`
	CreatedBy    uint     `json:"created_by" gorm:"not null"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AttitudeGradeUsecase interface {
	Create(grade *AttitudeGrade) error
	GetAll(classID uint, academicYear, semester string) ([]AttitudeGrade, error)
	GetByStudent(studentID uint, academicYear, semester string) ([]AttitudeGrade, error)
	GetByID(id uint) (*AttitudeGrade, error)
	Update(id uint, grade *AttitudeGrade) error
	Delete(id uint) error
}

type AttitudeGradeRepository interface {
	Create(grade *AttitudeGrade) error
	FindAll(classID uint, academicYear, semester string) ([]AttitudeGrade, error)
	FindByStudent(studentID uint, academicYear, semester string) ([]AttitudeGrade, error)
	FindByID(id uint) (*AttitudeGrade, error)
	Update(grade *AttitudeGrade) error
	Delete(id uint) error
}
