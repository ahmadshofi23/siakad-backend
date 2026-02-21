package domain

import "time"

type ReportCard struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	StudentID      uint      `json:"student_id" gorm:"not null"`
	Student        *Student  `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	ClassID        uint      `json:"class_id" gorm:"not null"`
	Class          *Class    `json:"class,omitempty" gorm:"foreignKey:ClassID"`
	AcademicYear   string    `json:"academic_year" gorm:"not null;default:'2024/2025'"`
	Semester       string    `json:"semester" gorm:"type:enum('ganjil','genap');not null;default:'ganjil'"`
	AverageScore   *float64  `json:"average_score" gorm:"type:decimal(5,2)"`
	ClassRank      *int      `json:"class_rank"`
	ParallelRank   *int      `json:"parallel_rank"`
	TotalAbsences  string    `json:"total_absences" gorm:"type:json"`
	HomeroomNotes  string    `json:"homeroom_notes"`
	PrincipalNotes string    `json:"principal_notes"`
	Status         string    `json:"status" gorm:"type:enum('draft','published','printed');not null;default:'draft'"`
	PublishedAt    *time.Time `json:"published_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ReportCardDetail struct {
	ReportCard     *ReportCard      `json:"report_card"`
	FinalGrades    []FinalGrade     `json:"final_grades"`
	AttitudeGrades []AttitudeGrade  `json:"attitude_grades"`
	Extracurriculars []StudentExtracurricular `json:"extracurriculars"`
}

type ReportCardUsecase interface {
	Generate(studentID uint, academicYear, semester string) error
	GenerateByClass(classID uint, academicYear, semester string) error
	GetAll(classID uint, academicYear, semester string) ([]ReportCard, error)
	GetByStudent(studentID uint, academicYear, semester string) (*ReportCardDetail, error)
	GetByID(id uint) (*ReportCardDetail, error)
	Update(id uint, card *ReportCard) error
	Publish(id uint) error
	Delete(id uint) error
}

type ReportCardRepository interface {
	Create(card *ReportCard) error
	FindAll(classID uint, academicYear, semester string) ([]ReportCard, error)
	FindByStudent(studentID uint, academicYear, semester string) (*ReportCard, error)
	FindByID(id uint) (*ReportCard, error)
	Update(card *ReportCard) error
	Delete(id uint) error
}
