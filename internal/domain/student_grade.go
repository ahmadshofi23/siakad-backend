package domain

import "time"

type StudentGrade struct {
	ID           uint            `json:"id" gorm:"primaryKey"`
	StudentID    uint            `json:"student_id" gorm:"not null"`
	Student      *Student        `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	ClassID      uint            `json:"class_id" gorm:"not null"`
	Class        *Class          `json:"class,omitempty" gorm:"foreignKey:ClassID"`
	SubjectID    uint            `json:"subject_id" gorm:"not null"`
	Subject      *Subject        `json:"subject,omitempty" gorm:"foreignKey:SubjectID"`
	ComponentID  uint            `json:"component_id" gorm:"not null"`
	Component    *GradeComponent `json:"component,omitempty" gorm:"foreignKey:ComponentID"`
	Score        float64         `json:"score" gorm:"type:decimal(5,2);not null;default:0.00"`
	AcademicYear string          `json:"academic_year" gorm:"not null;default:'2024/2025'"`
	Semester     string          `json:"semester" gorm:"type:enum('ganjil','genap');not null;default:'ganjil'"`
	Notes        string          `json:"notes"`
	CreatedBy    uint            `json:"created_by" gorm:"not null"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type BulkGradeInput struct {
	ClassID      uint              `json:"class_id" binding:"required"`
	SubjectID    uint              `json:"subject_id" binding:"required"`
	ComponentID  uint              `json:"component_id" binding:"required"`
	AcademicYear string            `json:"academic_year" binding:"required"`
	Semester     string            `json:"semester" binding:"required"`
	Grades       []StudentGradeRow `json:"grades" binding:"required"`
}

type StudentGradeRow struct {
	StudentID uint    `json:"student_id" binding:"required"`
	Score     float64 `json:"score" binding:"required,min=0,max=100"`
}

type StudentGradeUsecase interface {
	Create(grade *StudentGrade) error
	BulkCreate(input *BulkGradeInput, createdBy uint) error
	GetAll(classID, subjectID uint, academicYear, semester string) ([]StudentGrade, error)
	GetByStudent(studentID uint, academicYear, semester string) ([]StudentGrade, error)
	GetByID(id uint) (*StudentGrade, error)
	Update(id uint, grade *StudentGrade) error
	Delete(id uint) error
}

type StudentGradeRepository interface {
	Create(grade *StudentGrade) error
	BulkCreate(grades []StudentGrade) error
	FindAll(classID, subjectID uint, academicYear, semester string) ([]StudentGrade, error)
	FindByStudent(studentID uint, academicYear, semester string) ([]StudentGrade, error)
	FindByID(id uint) (*StudentGrade, error)
	Update(grade *StudentGrade) error
	Delete(id uint) error
}
